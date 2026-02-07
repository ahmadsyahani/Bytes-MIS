package models

import (
	"time"

	"gorm.io/gorm"
)

type Announcement struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	Title   string `json:"title"`   // Judul: "Info Penting"
	Content string `json:"content"` // Isi: "Besok libur gaes"
	Type    string `json:"type"`    // Warna: "info" (Biru), "warning" (Kuning), "urgent" (Merah)
	Author  string `json:"author"`  // Siapa yang nulis (Admin)
}
