package usermodel

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrNotConfigured   = errors.New("请先在设置中保存模型配置")
	ErrInvalidSettings = errors.New("请填写模型、有效的公网 HTTPS Base URL 和 API Key")
	ErrKeyRequired     = errors.New("首次保存或更换 Base URL 时，请重新填写 API Key")
	ErrAccountBanned   = errors.New("此账号已被封禁")
)

type Store struct {
	db   *gorm.DB
	aead cipher.AEAD
}

type Settings struct {
	Model     string `json:"model"`
	BaseURL   string `json:"base_url"`
	HasAPIKey bool   `json:"has_api_key"`
}

type Input struct {
	Model   string `json:"model"`
	BaseURL string `json:"base_url"`
	APIKey  string `json:"api_key"`
}

func NewStore(db *gorm.DB, secret string) (*Store, error) {
	secret = strings.TrimSpace(secret)
	if secret == "" {
		return nil, errors.New("MODEL_CONFIG_ENCRYPTION_KEY is missing. See the local setup in README.md to generate a key. If the database contains encrypted model API keys, restore the original key")
	}
	key, err := hex.DecodeString(secret)
	if err != nil || len(key) != 32 {
		return nil, errors.New("MODEL_CONFIG_ENCRYPTION_KEY must contain 64 hexadecimal characters (32 bytes). See the local setup in README.md")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}
	return &Store{db: db, aead: aead}, nil
}

func (s *Store) Settings(ctx context.Context, userID uint) (Settings, error) {
	var row model.UserModelConfig
	err := s.db.WithContext(ctx).Select("model", "base_url").First(&row, userID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Settings{}, nil
	}
	return Settings{Model: row.Model, BaseURL: row.BaseURL, HasAPIKey: err == nil}, err
}

func (s *Store) Save(ctx context.Context, userID uint, input Input) (Settings, error) {
	name := strings.TrimSpace(input.Model)
	key := strings.TrimSpace(input.APIKey)
	base, err := normalizeURL(input.BaseURL)
	if err != nil || name == "" || len(name) > 256 || len(key) > 4096 || strings.ContainsAny(key, "\r\n") {
		return Settings{}, ErrInvalidSettings
	}
	db := s.db.WithContext(ctx)
	if key == "" {
		result := db.Model(&model.UserModelConfig{}).Where("user_id = ? AND base_url = ?", userID, base).
			Update("model", name)
		if result.Error != nil {
			return Settings{}, result.Error
		}
		if result.RowsAffected != 1 {
			return Settings{}, ErrKeyRequired
		}
	} else {
		row := model.UserModelConfig{UserID: userID, Model: name, BaseURL: base,
			EncryptedKey: s.aead.Seal(nil, nil, []byte(key), associatedData(userID, base))}
		err := db.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"model", "base_url", "encrypted_key", "updated_at"}),
		}).Create(&row).Error
		if err != nil {
			return Settings{}, err
		}
	}
	return Settings{Model: name, BaseURL: base, HasAPIKey: true}, nil
}

func (s *Store) Delete(ctx context.Context, userID uint) error {
	return s.db.WithContext(ctx).Delete(&model.UserModelConfig{}, userID).Error
}

func (s *Store) Load(ctx context.Context, userID uint) (Input, error) {
	if userID == 0 {
		return Input{}, ErrNotConfigured
	}
	var account model.User
	db := s.db.WithContext(ctx)
	if err := db.Select("id", "banned").First(&account, userID).Error; err != nil {
		return Input{}, err
	}
	if account.Banned {
		return Input{}, ErrAccountBanned
	}
	var row model.UserModelConfig
	if err := db.First(&row, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Input{}, ErrNotConfigured
		}
		return Input{}, err
	}
	plain, err := s.aead.Open(nil, nil, row.EncryptedKey, associatedData(userID, row.BaseURL))
	if err != nil {
		return Input{}, errors.New("无法读取已保存的模型密钥，请重新保存")
	}
	return Input{Model: row.Model, BaseURL: row.BaseURL, APIKey: string(plain)}, nil
}

func associatedData(userID uint, base string) []byte {
	return []byte(strconv.FormatUint(uint64(userID), 10) + "\x00" + base)
}

func (s *Store) RecordCall(ctx context.Context, userID uint) error {
	row := model.ModelUsage{UserID: userID, Day: time.Now().UTC().Truncate(24 * time.Hour), Calls: 1}
	return s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "day"}},
		DoUpdates: clause.Assignments(map[string]any{"calls": gorm.Expr("model_usages.calls + 1")}),
	}).Create(&row).Error
}

type userKey struct{}

func WithUser(ctx context.Context, userID uint) context.Context {
	return context.WithValue(ctx, userKey{}, userID)
}

func UserID(ctx context.Context) uint {
	id, _ := ctx.Value(userKey{}).(uint)
	return id
}

type modelNameKey struct{}

func WithModelName(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, modelNameKey{}, name)
}

func ModelName(ctx context.Context) string {
	name, _ := ctx.Value(modelNameKey{}).(string)
	return name
}
