package handlers

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/ahmadsyahani/bytes-mis/internal/config"
	"github.com/ahmadsyahani/bytes-mis/internal/models"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// --- HELPER: Ambil ID dari Token dengan Aman ---
// Fungsi ini mencegah aplikasi crash (panic) kalau token rusak/lama
func getUserIDFromToken(c *fiber.Ctx) (uint, error) {
	userToken := c.Locals("user").(*jwt.Token)
	claims := userToken.Claims.(jwt.MapClaims)

	// 1. Cek apakah key "id" ada?
	idClaim, ok := claims["id"]
	if !ok {
		return 0, fmt.Errorf("token tidak memiliki claim ID")
	}

	// 2. Cek tipe datanya (biasanya float64 dari JSON)
	if floatID, ok := idClaim.(float64); ok {
		return uint(floatID), nil
	}

	return 0, fmt.Errorf("format ID dalam token salah")
}

// ==========================================
// 1. GET PROFILE (Ambil Data User Login)
// ==========================================
func GetProfile(c *fiber.Ctx) error {
	// Panggil Helper
	userID, err := getUserIDFromToken(c)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized: " + err.Error()})
	}

	var user models.User
	// Cari user berdasarkan ID
	if err := config.DB.First(&user, userID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User tidak ditemukan"})
	}

	return c.JSON(user)
}

// Update Profile
func UpdateProfile(c *fiber.Ctx) error {
	userID, err := getUserIDFromToken(c)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User not found"})
	}

	// U DB
	if val := c.FormValue("nickname"); val != "" {
		user.Nickname = val
	}
	if val := c.FormValue("phone"); val != "" {
		user.Phone = val
	}

	if val := c.FormValue("nama"); val != "" {
		user.Nama = val
	}
	if val := c.FormValue("nrp"); val != "" {
		user.NRP = val
	}
	if val := c.FormValue("gender"); val != "" {
		user.Gender = val
	}
	if val := c.FormValue("email"); val != "" {
		user.Email = val
	}

	// Foto
	file, err := c.FormFile("avatar")
	if err == nil {
		ext := filepath.Ext(file.Filename)
		newFilename := fmt.Sprintf("%d_%d%s", user.ID, time.Now().Unix(), ext)
		destination := fmt.Sprintf("./public/uploads/%s", newFilename)
		if err := c.SaveFile(file, destination); err == nil {
			user.Avatar = fmt.Sprintf("/uploads/%s", newFilename)
		}
	}

	// Handle Password
	password := c.FormValue("password")
	if password != "" {
		hashed, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		user.Password = string(hashed)
	}

	if err := config.DB.Save(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal update profile"})
	}

	return c.JSON(fiber.Map{
		"message": "Profile updated successfully",
		"user":    user,
	})
}
