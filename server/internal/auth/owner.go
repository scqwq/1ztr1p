package auth

import (
	"context"
	"errors"
	"strings"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrOwnerRequired  = errors.New("site owner permission required")
	ErrOwnerExists    = errors.New("site owner already exists; use transfer")
	ErrNoOwner        = errors.New("no site owner; use grant")
	ErrOwnerProtected = errors.New("the site owner cannot be banned")
	ErrTargetBanned   = errors.New("a banned account cannot become site owner")
)

func (s *Service) IsOwner(ctx context.Context, userID uint) (bool, error) {
	var owner model.SiteOwner
	err := s.db.WithContext(ctx).First(&owner, 1).Error
	return err == nil && owner.UserID != nil && *owner.UserID == userID, err
}

func (s *Service) SetOwner(ctx context.Context, username string, transfer bool) error {
	return s.withLockedOwner(ctx, func(tx *gorm.DB, owner model.SiteOwner) error {
		var user model.User
		if err := tx.Where("username = ?", strings.TrimSpace(username)).First(&user).Error; err != nil {
			return err
		}
		if user.Banned {
			return ErrTargetBanned
		}
		if owner.UserID != nil && *owner.UserID == user.ID {
			return nil
		}
		if owner.UserID != nil && !transfer {
			return ErrOwnerExists
		}
		if owner.UserID == nil && transfer {
			return ErrNoOwner
		}
		return tx.Model(&owner).Update("user_id", user.ID).Error
	})
}

func (s *Service) SetBanned(ctx context.Context, actor, target uint, banned bool) error {
	return s.withLockedOwner(ctx, func(tx *gorm.DB, owner model.SiteOwner) error {
		if owner.UserID == nil || *owner.UserID != actor {
			return ErrOwnerRequired
		}
		if actor == target && banned {
			return ErrOwnerProtected
		}
		var user model.User
		if err := tx.First(&user, target).Error; err != nil {
			return err
		}
		if user.Banned == banned {
			return nil
		}
		return tx.Model(&user).Updates(map[string]any{
			"banned":          banned,
			"session_version": gorm.Expr("session_version + 1"),
		}).Error
	})
}

func (s *Service) withLockedOwner(ctx context.Context, change func(*gorm.DB, model.SiteOwner) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var owner model.SiteOwner
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&owner, 1).Error; err != nil {
			return err
		}
		return change(tx, owner)
	})
}

type AccountPage struct {
	Users      []model.User `json:"users"`
	Total      int64        `json:"total"`
	Banned     int64        `json:"banned"`
	ModelCalls int64        `json:"model_calls"`
	AsyncTasks int64        `json:"async_tasks"`
}

const AccountPageSize = 50

func (s *Service) Accounts(ctx context.Context, actor uint, page int) (AccountPage, error) {
	ok, err := s.IsOwner(ctx, actor)
	if err != nil {
		return AccountPage{}, err
	}
	if !ok {
		return AccountPage{}, ErrOwnerRequired
	}
	db := s.db.WithContext(ctx)
	var result AccountPage
	if err := db.Model(&model.User{}).Count(&result.Total).Error; err != nil {
		return result, err
	}
	if err := db.Model(&model.User{}).Where("banned = ?", true).Count(&result.Banned).Error; err != nil {
		return result, err
	}
	if err := db.Model(&model.AsyncPlanTask{}).Count(&result.AsyncTasks).Error; err != nil {
		return result, err
	}
	if err := db.Model(&model.ModelUsage{}).Select("COALESCE(SUM(calls), 0)").Scan(&result.ModelCalls).Error; err != nil {
		return result, err
	}
	err = db.Select("id", "username", "banned", "created_at", "updated_at").Order("id").
		Limit(AccountPageSize).Offset((page - 1) * AccountPageSize).Find(&result.Users).Error
	return result, err
}
