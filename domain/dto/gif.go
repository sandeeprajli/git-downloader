package dto

import (
	"time"

	"github.com/gofrs/uuid"
)

// GifSearchRequest -
type GifSearchRequest struct {
	Name  string `json:"name" form:"name" binding:"required"`
	Limit int    `json:"limit" form:"limit"`
}

// Gif -
type Gif struct {
	GifID     uuid.UUID  `json:"gif_id" db:"gif_id"`
	Name      string     `json:"name" db:"name" config:"name" sql:"user_id"`
	URL       string     `json:"url" db:"url"`
	Rank      int64      `json:"rank" db:"rank"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at" db:"deleted_at"`
	ExpiresAt *time.Time `json:"expires_at" db:"expires_at"`
}
