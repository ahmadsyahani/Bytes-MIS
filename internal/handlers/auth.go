package handlers

import (
	"fmt" // <--- JANGAN LUPA INI DITAMBAHIN
	"time"

	"github.com/ahmadsyahani/bytes-mis/internal/config"
	"github.com/ahmadsyahani/bytes-mis/internal/models"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// Struct buat nangkep inputan JSON dari Frontend
type RegisterInput struct {
	Nama     string `json:"nama"`
	NRP      string `json:"nrp"`
	Password string `json:"password"`
}

type LoginInput struct {
	NRP      string `json:"nrp"`
	Password string `json:"password"`
}

// --- REGISTER ---
func Register(c *fiber.Ctx) error {
	var input RegisterInput

	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Input tidak valid"})
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)

	newUser := models.User{
		Nama:     input.Nama,
		NRP:      input.NRP,
		Password: string(hashedPassword),
		Role:     "student",
	}

	result := config.DB.Create(&newUser)
	if result.Error != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal daftar, NRP mungkin sudah ada"})
	}

	return c.JSON(fiber.Map{
		"message": "Register Berhasil! Silakan Login.",
		"user":    newUser,
	})
}

// --- LOGIN (SUDAH DIPERBAIKI) ---
func Login(c *fiber.Ctx) error {
	var input LoginInput
	var user models.User

	// 1. Parse Input
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Input tidak valid"})
	}

	// --- DEBUGGING (Taruh DISINI sebelum query DB) ---
	fmt.Printf("🔍 Mencari NRP: '%s'\n", input.NRP)
	// -----------------------------------------------

	// 2. Cari user berdasarkan NRP
	// (Logic: Cari dulu -> Baru cek ketemu apa nggak)
	config.DB.Where("nrp = ?", input.NRP).First(&user)

	// 3. Cek apakah user ketemu
	if user.ID == 0 {
		fmt.Println("❌ User TIDAK ditemukan di Database!") // Debug tambahan
		return c.Status(404).JSON(fiber.Map{"error": "User tidak ditemukan"})
	}

	// 4. Cek Password
	fmt.Println("✅ User ketemu, cek password...") // Debug tambahan
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password))
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "Password salah!"})
	}

	// 5. Bikin Token
	claims := jwt.MapClaims{
		"id":   user.ID, 
		"role": user.Role,
		"nrp":  user.NRP,
		"exp":  time.Now().Add(time.Hour * 72).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	t, _ := token.SignedString([]byte("rahasia_negara_bytes"))

	return c.JSON(fiber.Map{
		"message": "Login Sukses",
		"token":   t,
		"role":    user.Role,
	})
}
