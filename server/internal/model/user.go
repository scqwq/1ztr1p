package model

import "time"

type User struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	Username       string    `gorm:"uniqueIndex;size:64;not null" json:"username"`
	PasswordHash   string    `gorm:"size:255;not null" json:"-"`
	Banned         bool      `gorm:"not null;default:false" json:"banned"`
	SessionVersion uint      `gorm:"not null;default:0" json:"-"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type AuthRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token string       `json:"token"`
	User  AuthUserInfo `json:"user"`
}

type AuthUserInfo struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
}
