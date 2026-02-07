package models

import (
	"time"
)

type CashTransaction struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	CreatedAt time.Time `json:"created_at"`

	UserID uint `json:"user_id"`
	User   User `json:"user" gorm:"foreignKey:UserID"` // Relasi ke User biar admin tau siapa yg bayar

	Amount      int    `json:"amount"`      // Jumlah uang
	Type        string `json:"type"`        // "income" (masuk) atau "expense" (keluar)
	Description string `json:"description"` // Keterangan
	Status      string `json:"status"`      // "success", "pending"
}
