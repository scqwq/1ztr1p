package journey

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Saved struct {
	ID        uuid.UUID  `json:"id"`
	Title     string     `json:"title"`
	Request   Request    `json:"request"`
	Workspace *Workspace `json:"workspace,omitempty"`
	Revision  int64      `json:"revision"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type Store struct {
	db *gorm.DB
}

func NewStore(db *gorm.DB) *Store {
	return &Store{db: db}
}

type ValidationError struct{ error }

func (s *Store) Save(ctx context.Context, owner uint, id uuid.UUID, req Request) (Saved, error) {
	if _, err := validate(req, true); err != nil {
		return Saved{}, ValidationError{err}
	}
	if s.db == nil {
		return Saved{}, errors.New("journey store unavailable")
	}
	payload, err := json.Marshal(req)
	if err != nil {
		return Saved{}, err
	}
	row := model.SavedJourney{UserID: owner, Payload: datatypes.JSON(payload)}
	db := s.db.WithContext(ctx)
	if id == uuid.Nil {
		row.ID = uuid.New()
		err = db.Create(&row).Error
	} else {
		err = db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND user_id = ?", id, owner).First(&row).Error; err != nil {
				return err
			}
			if len(row.Workspace) > 0 {
				old, err := record(row)
				if err != nil {
					return err
				}
				next := mergeLegacyRoute(old.Workspace, req)
				if err := next.Normalize(); err != nil {
					return ValidationError{err}
				}
				value, err := json.Marshal(next)
				if err != nil {
					return err
				}
				row.Workspace = value
			}
			row.Revision++
			row.Payload = payload
			row.UpdatedAt = time.Now()
			return tx.Model(&row).Select("payload", "workspace", "revision", "updated_at").Updates(&row).Error
		})
	}
	if err != nil {
		return Saved{}, err
	}
	r, err := record(row)
	if err != nil {
		return Saved{}, err
	}
	return Saved{ID: row.ID, Title: r.Workspace.Title, Request: req, Workspace: &r.Workspace, Revision: r.Revision, UpdatedAt: row.UpdatedAt}, nil
}

func (s *Store) List(ctx context.Context, owner uint, offset, limit int) ([]Saved, int64, error) {
	if s.db == nil {
		return nil, 0, errors.New("journey store unavailable")
	}
	query := s.db.WithContext(ctx).Model(&model.SavedJourney{}).Where("user_id = ?", owner)
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}
	var rows []model.SavedJourney
	if err := query.Order("updated_at DESC, id").Offset(offset).Limit(limit).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	items := make([]Saved, 0, len(rows))
	for _, row := range rows {
		var req Request
		if err := json.Unmarshal(row.Payload, &req); err != nil {
			return nil, 0, err
		}
		r, err := record(row)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, Saved{ID: row.ID, Title: r.Workspace.Title, Workspace: &r.Workspace, Revision: r.Revision, Request: req, UpdatedAt: row.UpdatedAt})
	}
	return items, count, nil
}
