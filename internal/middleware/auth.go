package middleware

import (
	jwtware "github.com/gofiber/contrib/jwt"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

// 1. Fungsi PROTECTED: Cek apakah user bawa Token yang valid?
func Protected() fiber.Handler {
	return jwtware.New(jwtware.Config{
		SigningKey: jwtware.SigningKey{Key: []byte("rahasia_negara")}, // Pastikan sama dengan secret key di handler login
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(401).JSON(fiber.Map{"error": "Unauthorized: Token tidak valid atau kadaluarsa"})
		},
	})
}

// 2. Fungsi ADMIN ONLY: Cek apakah role-nya 'admin'?
func AdminOnly(c *fiber.Ctx) error {
	// Ambil data user dari token yang udah didecode sama jwtware
	user := c.Locals("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)
	role := claims["role"].(string)

	if role != "admin" {
		return c.Status(403).JSON(fiber.Map{"error": "Forbidden: Khusus Admin woi!"})
	}

	// Kalau admin, lanjut ke handler berikutnya
	return c.Next()
}
