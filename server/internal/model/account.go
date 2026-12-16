package model

import "time"

type UserModelConfig struct {
	UserID       uint   `gorm:"primaryKey;autoIncrement:false"`
	Model        string `gorm:"size:256;not null"`
	BaseURL      string `gorm:"size:2048;not null"`
	EncryptedKey []byte `gorm:"not null" json:"-"`
	UpdatedAt    time.Time
}

// The fixed primary key serializes ownership changes and account moderation.
type SiteOwner struct {
	ID     uint `gorm:"primaryKey;autoIncrement:false;check:site_owner_singleton,id = 1"`
	UserID *uint
}

type ModelUsage struct {
	UserID uint      `gorm:"primaryKey;autoIncrement:false"`
	Day    time.Time `gorm:"type:date;primaryKey"`
	Calls  int64     `gorm:"not null"`
}
