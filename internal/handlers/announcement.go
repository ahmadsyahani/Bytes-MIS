package handlers

import (
	"github.com/ahmadsyahani/bytes-mis/internal/config"
	"github.com/ahmadsyahani/bytes-mis/internal/models"
	"github.com/gofiber/fiber/v2"
)

// GET: Semua orang bisa liat
func GetAnnouncements(c *fiber.Ctx) error {
	var list []models.Announcement
	// Ambil yang terbaru duluan
	config.DB.Order("created_at desc").Find(&list)
	return c.JSON(list)
}

// POST: Cuma Admin yang bisa
func CreateAnnouncement(c *fiber.Ctx) error {
	var payload models.Announcement
	if err := c.BodyParser(&payload); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	// Set default author kalo kosong
	if payload.Author == "" {
		payload.Author = "Administrator"
	}

	config.DB.Create(&payload)
	return c.JSON(payload)
}

// DELETE: Cuma Admin
func DeleteAnnouncement(c *fiber.Ctx) error {
	id := c.Params("id")
	config.DB.Delete(&models.Announcement{}, id)
	return c.JSON(fiber.Map{"message": "Deleted"})
}
