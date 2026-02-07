package handlers

import (
	"github.com/ahmadsyahani/bytes-mis/internal/config"
	"github.com/ahmadsyahani/bytes-mis/internal/models"
	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

// 1. GET ALL USERS (Kecuali Admin sendiri biar gak kehapus)
func GetAllUsers(c *fiber.Ctx) error {
	var users []models.User
	// Ambil semua user yang role-nya BUKAN admin, urutkan nama
	if err := config.DB.Where("role != ?", "admin").Order("nama asc").Find(&users).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal ambil data user"})
	}
	return c.JSON(users)
}

// 2. RESET PASSWORD (Jadi "12345678")
func ResetUserPassword(c *fiber.Ctx) error {
	id := c.Params("id")
	
	// Hash password default
	bytes, _ := bcrypt.GenerateFromPassword([]byte("12345678"), 14)
	defaultPass := string(bytes)

	// Update DB
	if err := config.DB.Model(&models.User{}).Where("id = ?", id).Update("password", defaultPass).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal reset password"})
	}

	return c.JSON(fiber.Map{"message": "Password berhasil direset ke 12345678"})
}

// 3. DELETE USER (Kick)
func DeleteUser(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := config.DB.Delete(&models.User{}, id).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal hapus user"})
	}
	return c.JSON(fiber.Map{"message": "User berhasil dihapus"})
}