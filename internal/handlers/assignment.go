package handlers

import (
	"fmt"
	"time"

	"github.com/ahmadsyahani/bytes-mis/internal/config"
	"github.com/ahmadsyahani/bytes-mis/internal/models"
	"github.com/gofiber/fiber/v2"
)

// GET: Ambil Semua Tugas
func GetAssignments(c *fiber.Ctx) error {
	var tasks []models.Assignment
	// Ambil deadline yang belum lewat (H-1 dari sekarang)
	config.DB.Where("deadline >= ?", time.Now().AddDate(0, 0, -1)).
		Order("deadline asc").
		Find(&tasks)
	return c.JSON(tasks)
}

// POST: Buat Tugas Baru (Admin Only)
func CreateAssignment(c *fiber.Ctx) error {
	// 1. Struct Input (Sesuaikan dengan yang dikirim Frontend)
	type Request struct {
		Title       string `json:"title"`
		MataKuliah  string `json:"mata_kuliah"`
		Deadline    string `json:"deadline"` // Format String: "2024-02-20"
		Description string `json:"description"`
		Type        string `json:"type"`
	}

	var req Request
	if err := c.BodyParser(&req); err != nil {
		fmt.Println("❌ Error BodyParser:", err)
		return c.Status(400).JSON(fiber.Map{"error": "Format JSON tidak valid"})
	}

	// 2. Debug Log (Cek apa yang dikirim frontend)
	fmt.Printf("📥 Menerima Tugas: %+v\n", req)

	// 3. Validasi Wajib Diisi
	if req.Title == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Judul tugas wajib diisi"})
	}
	if req.MataKuliah == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Mata kuliah wajib dipilih"})
	}
	if req.Deadline == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Deadline wajib diisi"})
	}

	// 4. Parsing Tanggal (YYYY-MM-DD)
	deadlineTime, err := time.Parse("2006-01-02", req.Deadline)
	if err != nil {
		fmt.Println("❌ Error Date Parse:", err)
		return c.Status(400).JSON(fiber.Map{"error": "Format tanggal salah. Gunakan YYYY-MM-DD"})
	}
	// Set jam ke 23:59:59
	deadlineTime = deadlineTime.Add(time.Hour*23 + time.Minute*59 + time.Second*59)

	// 5. Masukkan ke Model
	task := models.Assignment{
		Title:       req.Title,
		MataKuliah:  req.MataKuliah,
		Deadline:    deadlineTime,
		Description: req.Description,
		Type:        req.Type,
	}

	// 6. Simpan ke Database
	if err := config.DB.Create(&task).Error; err != nil {
		// INI BAGIAN PENTING: Print error SQL-nya!
		fmt.Println("❌ Error Database Create:", err)
		return c.Status(500).JSON(fiber.Map{"error": "Gagal menyimpan ke database. Cek server logs."})
	}

	fmt.Println("✅ Sukses buat tugas:", task.Title)
	return c.JSON(task)
}

// DELETE: Hapus Tugas
func DeleteAssignment(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := config.DB.Delete(&models.Assignment{}, id).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal menghapus tugas"})
	}
	return c.JSON(fiber.Map{"message": "Tugas dihapus"})
}
