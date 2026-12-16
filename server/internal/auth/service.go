package auth

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/golang-jwt/jwt"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrDuplicateUsername  = errors.New("username already exists")
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrInvalidRequest     = errors.New("username and password are required")
	ErrBanned             = errors.New("account is banned")
)

type Service struct {
	db      *gorm.DB
	secret  []byte
	expires time.Duration
	now     func() time.Time
}

type Claims struct {
	Username       string `json:"username"`
	SessionVersion uint   `json:"session_version,omitempty"`
	jwt.StandardClaims
}

func NewService(db *gorm.DB, cfg config.AuthConfig) *Service {
	return &Service{
		db:      db,
		secret:  []byte(cfg.JWTSecret),
		expires: time.Duration(cfg.JWTExpiresHours) * time.Hour,
		now:     time.Now,
	}
}

// Register creates a new user and returns a signed JWT for that user.
func (s *Service) Register(username, password string) (model.AuthResponse, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return model.AuthResponse{}, ErrInvalidRequest
	}

	var existing model.User
	err := s.db.Where("username = ?", username).First(&existing).Error
	if err == nil {
		return model.AuthResponse{}, ErrDuplicateUsername
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return model.AuthResponse{}, err
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return model.AuthResponse{}, fmt.Errorf("hash password: %w", err)
	}

	user := model.User{
		Username:     username,
		PasswordHash: string(passwordHash),
	}
	if err := s.db.Create(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return model.AuthResponse{}, ErrDuplicateUsername
		}
		return model.AuthResponse{}, err
	}

	return s.authResponse(user)
}

// Login verifies credentials and returns a signed JWT for the user.
func (s *Service) Login(username, password string) (model.AuthResponse, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return model.AuthResponse{}, ErrInvalidRequest
	}

	var user model.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.AuthResponse{}, ErrInvalidCredentials
		}
		return model.AuthResponse{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return model.AuthResponse{}, ErrInvalidCredentials
	}
	if user.Banned {
		return model.AuthResponse{}, ErrBanned
	}

	return s.authResponse(user)
}

func (s *Service) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, ErrInvalidCredentials
		}
		return s.secret, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	if !s.activeSession(claims) {
		return nil, ErrInvalidCredentials
	}

	return claims, nil
}

func (s *Service) activeSession(claims *Claims) bool {
	// The standalone token verifier has no account store.
	if s.db == nil {
		return true
	}
	id, err := parseUserID(claims.Subject)
	if err != nil || id == 0 {
		return false
	}
	var user model.User
	err = s.db.Select("id", "banned", "session_version").First(&user, id).Error
	return err == nil && !user.Banned && user.SessionVersion == claims.SessionVersion
}

func (s *Service) ConversationIDsByToken(token string) ([]string, error) {
	claims, err := s.ValidateToken(token)
	if err != nil {
		return nil, err
	}

	userID, err := parseUserID(claims.Subject)
	if err != nil {
		return nil, err
	}
	return s.ConversationIDs(userID)
}

func (s *Service) ConversationIDs(userID uint) ([]string, error) {
	var conversations []model.Conversation
	if err := s.db.
		Select("conversation_id").
		Where("user_id = ?", userID).
		Order("updated_at DESC").
		Find(&conversations).Error; err != nil {
		return nil, err
	}

	uuids := make([]string, 0, len(conversations))
	for _, conversation := range conversations {
		uuids = append(uuids, conversation.ConversationID.String())
	}
	return uuids, nil
}

// RefreshToken validates the current token and issues a new one with a fresh expiry.
func (s *Service) RefreshToken(tokenString string) (model.AuthResponse, error) {
	claims, err := s.ValidateToken(tokenString)
	if err != nil {
		return model.AuthResponse{}, ErrInvalidCredentials
	}

	userID, err := parseUserID(claims.Subject)
	if err != nil {
		return model.AuthResponse{}, err
	}

	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return model.AuthResponse{}, err
	}
	if user.Banned || user.SessionVersion != claims.SessionVersion {
		return model.AuthResponse{}, ErrInvalidCredentials
	}

	return s.authResponse(user)
}

func (s *Service) authResponse(user model.User) (model.AuthResponse, error) {
	token, err := s.generateToken(user)
	if err != nil {
		return model.AuthResponse{}, err
	}
	return model.AuthResponse{
		Token: token,
		User: model.AuthUserInfo{
			ID:       user.ID,
			Username: user.Username,
		},
	}, nil
}

// generateToken signs the JWT used by authenticated clients.
func (s *Service) generateToken(user model.User) (string, error) {
	now := s.now()
	claims := Claims{
		Username:       user.Username,
		SessionVersion: user.SessionVersion,
		StandardClaims: jwt.StandardClaims{
			Subject:   strconv.FormatUint(uint64(user.ID), 10),
			IssuedAt:  now.Unix(),
			ExpiresAt: now.Add(s.expires).Unix(),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("sign jwt: %w", err)
	}
	return signed, nil
}

func parseUserID(raw string) (uint, error) {
	parsed, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse user id from token: %w", err)
	}
	return uint(parsed), nil
}
