package handlers

import (
	"github.com/ahmadsyahani/bytes-mis/internal/config"
	"github.com/ahmadsyahani/bytes-mis/internal/models"
	"github.com/gofiber/fiber/v2"
)

// CATATAN:
// Kita TIDAK PERLU menulis ulang func getUserIDFromToken() di sini.
// Karena func itu sudah ada di profile.go, maka file ini bisa langsung memakainya.

// ==========================================
// 1. USER: BAYAR KAS (POST /api/cash/pay)
// ==========================================
func PayCash(c *fiber.Ctx) error {
	// Pake helper dari profile.go
	userID, err := getUserIDFromToken(c)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	// Struct buat nangkep input JSON
	type PayRequest struct {
		Amount      int    `json:"amount"`
		Description string `json:"description"`
	}

	var req PayRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Input tidak valid"})
	}

	// Validasi
	if req.Amount <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "Nominal harus lebih dari 0"})
	}

	// Simpan Transaksi
	transaction := models.CashTransaction{
		UserID:      userID,
		Amount:      req.Amount,
		Type:        "income", // Pemasukan kas
		Description: req.Description,
		Status:      "success", // Anggap langsung sukses (karena manual input)
	}

	if err := config.DB.Create(&transaction).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal menyimpan transaksi"})
	}

	return c.JSON(fiber.Map{"message": "Pembayaran berhasil dicatat", "data": transaction})
}

// ==========================================
// 2. USER: CEK STATUS KAS SAYA (GET /api/cash/status)
// ==========================================
func GetMyCashStatus(c *fiber.Ctx) error {
	userID, err := getUserIDFromToken(c)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	var transactions []models.CashTransaction
	
	// Ambil semua transaksi user ini
	config.DB.Where("user_id = ?", userID).Order("created_at desc").Find(&transactions)

	// Hitung total bayar
	totalPaid := 0
	for _, t := range transactions {
		totalPaid += t.Amount
	}

	return c.JSON(fiber.Map{
		"total_paid": totalPaid,
		"history":    transactions,
	})
}

// ==========================================
// 3. ADMIN: LAPORAN KEUANGAN (GET /api/cash/admin)
// ==========================================
func GetAdminCashReport(c *fiber.Ctx) error {
	// Gak perlu cek UserID, karena middleware AdminOnly di main.go udah ngejagain route ini.

	var transactions []models.CashTransaction
	// Preload User biar tau siapa yang bayar
	config.DB.Preload("User").Order("created_at desc").Find(&transactions)

	totalCollected := 0
	for _, t := range transactions {
		totalCollected += t.Amount
	}

	return c.JSON(fiber.Map{
		"total_collected": totalCollected,
		"transactions":    transactions,
	})
}