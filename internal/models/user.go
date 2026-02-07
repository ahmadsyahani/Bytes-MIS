package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	// Ganti gorm.Model dengan ini biar JSON-nya "id" (huruf kecil)
	ID        uint           `json:"id" gorm:"primaryKey"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"` // Sembunyikan field ini dari JSON

	Nama     string `json:"nama"`
	NRP      string `json:"nrp" gorm:"unique"`
	Password string `json:"-"` // Password gak dikirim (aman)
	Role     string `json:"role"`

	// --- TAMBAHAN BARU ---
	Nickname string `json:"nickname"`
	Phone    string `json:"phone"`
	Gender   string `json:"gender"`
	Email    string `json:"email"`
	Avatar   string `json:"avatar"`
}
