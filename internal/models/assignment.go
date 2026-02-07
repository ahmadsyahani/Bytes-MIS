package models

import (
	"time"

	"gorm.io/gorm"
)

type Assignment struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	Title       string    `json:"title"`       // Judul Tugas: "Makalah AI"
	MataKuliah  string    `json:"mata_kuliah"` // Matkul: "Kecerdasan Buatan"
	Deadline    time.Time `json:"deadline"`    // Batas Waktu
	Description string    `json:"description"` // Detail: "Kumpul di e-learning"
	Type        string    `json:"type"`        // "individu" atau "kelompok"
}
