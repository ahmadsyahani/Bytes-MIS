package models

import "time"

type Schedule struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	MataKuliah string    `json:"mata_kuliah"`
	Hari       string    `json:"hari"`        // Senin, Selasa, dst
	JamMulai   string    `json:"jam_mulai"`   // "08:00"
	JamSelesai string    `json:"jam_selesai"` // "10:30"
	Ruangan    string    `json:"ruangan"`
	Dosen      string    `json:"dosen"`
	CreatedAt  time.Time `json:"created_at"`
}
