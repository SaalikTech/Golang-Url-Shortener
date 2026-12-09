package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	FirstName string `json:"first_name" gorm:"size:100;not null"`
	LastName  string `json:"last_name" gorm:"size:100;not null"`
	Email     string `json:"email" gorm:"size:255;uniqueIndex;not null"`
	Password  string `json:"-" gorm:"not null"`
}

type ShortURL struct {
	gorm.Model
	OriginalURL string     `json:"original_url" gorm:"type:text;not null"`
	ShortCode   string     `json:"short_code" gorm:"size:32;uniqueIndex;not null"`
	UserID      uint       `json:"user_id" gorm:"index;not null"`
	Clicks      uint       `json:"clicks" gorm:"not null;default:0"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

type RegisterRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Password  string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type CreateURLRequest struct {
	URL       string     `json:"url"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}
