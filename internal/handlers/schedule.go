package handlers

import (
	"github.com/ahmadsyahani/bytes-mis/internal/config"
	"github.com/ahmadsyahani/bytes-mis/internal/models"
	"github.com/gofiber/fiber/v2"
)

// GET /api/schedules (Bisa diakses semua user)
func GetSchedules(c *fiber.Ctx) error {
	var schedules []models.Schedule

	// Ambil semua data, urutkan berdasarkan hari (opsional logic sorting bisa ditambah nanti)
	result := config.DB.Find(&schedules)

	if result.Error != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengambil data jadwal"})
	}

	return c.JSON(schedules)
}

// POST /api/schedules (Khusus Admin nanti)
func CreateSchedule(c *fiber.Ctx) error {
	var input models.Schedule

	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Input tidak valid"})
	}

	// Simpan ke DB
	if err := config.DB.Create(&input).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal menyimpan jadwal"})
	}

	return c.JSON(fiber.Map{
		"message": "Jadwal berhasil ditambahkan!",
		"data":    input,
	})
}

// --- UPDATE JADWAL ---
func UpdateSchedule(c *fiber.Ctx) error {
	id := c.Params("id") // Ambil ID dari URL (misal: /api/schedules/1)
	var schedule models.Schedule

	// 1. Cari dulu datanya ada gak?
	if err := config.DB.First(&schedule, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Jadwal tidak ditemukan"})
	}

	// 2. Kalau ada, timpa dengan data baru dari input JSON
	var input models.Schedule
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Input tidak valid"})
	}

	// Update field
	schedule.MataKuliah = input.MataKuliah
	schedule.Hari = input.Hari
	schedule.JamMulai = input.JamMulai
	schedule.JamSelesai = input.JamSelesai
	schedule.Ruangan = input.Ruangan
	schedule.Dosen = input.Dosen

	// 3. Simpan perubahan ke DB
	config.DB.Save(&schedule)

	return c.JSON(fiber.Map{
		"message": "Jadwal berhasil diupdate!",
		"data":    schedule,
	})
}

// --- DELETE JADWAL ---
func DeleteSchedule(c *fiber.Ctx) error {
	id := c.Params("id")
	var schedule models.Schedule

	// 1. Cari data (sekalian cek ada gak)
	if err := config.DB.First(&schedule, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Jadwal tidak ditemukan"})
	}

	// 2. Hapus dari DB
	config.DB.Delete(&schedule)

	return c.JSON(fiber.Map{"message": "Jadwal berhasil dihapus"})
}
