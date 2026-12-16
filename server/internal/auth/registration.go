package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const inviteLifetime = 15 * time.Minute

var (
	ErrPublicRegistrationDisabled = errors.New("public registration is disabled")
	ErrPasswordMismatch           = errors.New("password confirmation does not match")
	ErrRegistrationLength         = errors.New("username or password is too long")
	ErrInvalidInvite              = errors.New("invalid, expired, or used invite")
)

func (s *Service) RegistrationSettings() model.RegistrationSettings {
	return model.RegistrationSettings{PublicRegistrationEnabled: s.publicRegistrationEnabled}
}

func (s *Service) Register(ctx context.Context, req model.RegistrationRequest) (model.AuthResponse, error) {
	if !s.publicRegistrationEnabled {
		return model.AuthResponse{}, ErrPublicRegistrationDisabled
	}
	return s.register(ctx, req, "")
}

func (s *Service) RegisterWithInvite(ctx context.Context, req model.InviteRegistrationRequest) (model.AuthResponse, error) {
	code := strings.ToLower(strings.TrimSpace(req.InviteCode))
	if len(code) != 32 {
		return model.AuthResponse{}, ErrInvalidInvite
	}
	if _, err := hex.DecodeString(code); err != nil {
		return model.AuthResponse{}, ErrInvalidInvite
	}
	return s.register(ctx, req.RegistrationRequest, inviteDigest(code))
}

func (s *Service) IssueInvite(ctx context.Context, actor uint) (model.IssuedInvite, error) {
	var secret [16]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return model.IssuedInvite{}, err
	}
	code := hex.EncodeToString(secret[:])
	var result model.IssuedInvite
	err := s.withLockedOwner(ctx, func(tx *gorm.DB, owner model.SiteOwner) error {
		if owner.UserID == nil || *owner.UserID != actor {
			return ErrOwnerRequired
		}
		expiresAt := s.now().UTC().Add(inviteLifetime)
		invite := model.RegistrationInvite{Digest: inviteDigest(code), CreatedBy: actor, ExpiresAt: expiresAt}
		if err := tx.Create(&invite).Error; err != nil {
			return err
		}
		result = model.IssuedInvite{Code: code, ExpiresAt: expiresAt}
		return nil
	})
	if err != nil {
		return model.IssuedInvite{}, err
	}
	return result, nil
}

func inviteDigest(code string) string {
	digest := sha256.Sum256([]byte(code))
	return hex.EncodeToString(digest[:])
}

func availableInvite(db *gorm.DB, digest string, now time.Time) *gorm.DB {
	return db.Model(&model.RegistrationInvite{}).
		Where("digest = ? AND used_at IS NULL AND expires_at > ?", digest, now)
}

func (s *Service) register(ctx context.Context, req model.RegistrationRequest, digest string) (model.AuthResponse, error) {
	username := strings.TrimSpace(req.Username)
	if username == "" || req.Password == "" {
		return model.AuthResponse{}, ErrInvalidRequest
	}
	if req.Password != req.ConfirmPassword {
		return model.AuthResponse{}, ErrPasswordMismatch
	}
	if utf8.RuneCountInString(username) > 64 || len(req.Password) > 72 {
		return model.AuthResponse{}, ErrRegistrationLength
	}
	db := s.db.WithContext(ctx)
	if digest != "" {
		var invite model.RegistrationInvite
		err := availableInvite(db, digest, s.now().UTC()).Select("digest").Take(&invite).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.AuthResponse{}, ErrInvalidInvite
		}
		if err != nil {
			return model.AuthResponse{}, err
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return model.AuthResponse{}, fmt.Errorf("hash password: %w", err)
	}

	var response model.AuthResponse
	err = db.Transaction(func(tx *gorm.DB) error {
		user := model.User{Username: username, PasswordHash: string(hash)}
		if err := tx.Create(&user).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return ErrDuplicateUsername
			}
			return err
		}
		if digest != "" {
			if err := s.consumeInvite(tx, digest, user.ID); err != nil {
				return err
			}
		}
		var err error
		response, err = s.authResponse(user)
		return err
	})
	if err != nil {
		return model.AuthResponse{}, err
	}
	return response, nil
}

func (s *Service) consumeInvite(tx *gorm.DB, digest string, userID uint) error {
	var invite model.RegistrationInvite
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Take(&invite, "digest = ?", digest).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrInvalidInvite
	}
	if err != nil {
		return err
	}
	// Read the clock after getting the lock so a waiting signup cannot use an expired code.
	now := s.now().UTC()
	if invite.UsedAt != nil || !invite.ExpiresAt.After(now) {
		return ErrInvalidInvite
	}
	return tx.Model(&invite).Updates(map[string]any{"used_at": now, "used_by": userID}).Error
}
