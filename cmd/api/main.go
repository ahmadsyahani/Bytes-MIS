package main

import (
	"log"

	"github.com/ahmadsyahani/bytes-mis/internal/config"
	"github.com/ahmadsyahani/bytes-mis/internal/handlers"
	"github.com/ahmadsyahani/bytes-mis/internal/middleware" // <--- WAJIB IMPORT INI
	jwtware "github.com/gofiber/contrib/jwt"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
)

func main() {
	// 1. Load Env & Database
	if err := godotenv.Load(); err != nil {
		log.Println("Info: File .env tidak ditemukan, menggunakan environment system")
	}
	config.ConnectDB()

	// 2. Setup Fiber
	app := fiber.New()
	app.Use(cors.New())

	// ==========================================
	// GROUP API (Prefix /api)
	// ==========================================
	api := app.Group("/api")

	// ------------------------------------------
	// A. PUBLIC ROUTES (Tanpa Login)
	// ------------------------------------------
	api.Post("/register", handlers.Register)
	api.Post("/login", handlers.Login)

	// ------------------------------------------
	// B. JWT MIDDLEWARE (Satpam Token) 🔒
	// ------------------------------------------
	// Semua route di bawah ini WAJIB punya Token valid
	api.Use(jwtware.New(jwtware.Config{
		SigningKey: jwtware.SigningKey{Key: []byte("rahasia_negara_bytes")},
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(401).JSON(fiber.Map{"error": "Unauthorized: Token tidak valid atau kadaluarsa"})
		},
	}))

	// ------------------------------------------
	// C. PROTECTED ROUTES (User Biasa & Admin)
	// ------------------------------------------

	// Jadwal (Read Only buat User)
	api.Get("/schedules", handlers.GetSchedules)

	// Tugas (Read Only buat User)
	api.Get("/assignments", handlers.GetAssignments)

	// Pengumuman (Read Only buat User)
	api.Get("/announcements", handlers.GetAnnouncements)

	// Keuangan Personal
	api.Post("/cash/pay", handlers.PayCash)           // User bayar kas
	api.Get("/cash/status", handlers.GetMyCashStatus) // User cek saldo sendiri

	// Profile (Semua user punya profile)
	api.Get("/profile", handlers.GetProfile)
	api.Put("/profile", handlers.UpdateProfile)

	// ------------------------------------------
	// D. ADMIN ROUTES (Superadmin Only) 🛡️
	// ------------------------------------------
	// Kita pasang 'middleware.AdminOnly' buat proteksi ganda

	// 1. Manage Jadwal (Cuma Admin yg bisa atur)
	api.Post("/schedules", middleware.AdminOnly, handlers.CreateSchedule)
	api.Put("/schedules/:id", middleware.AdminOnly, handlers.UpdateSchedule)
	api.Delete("/schedules/:id", middleware.AdminOnly, handlers.DeleteSchedule)

	// 2. Manage Tugas (Admin bikin PR)
	api.Post("/assignments", middleware.AdminOnly, handlers.CreateAssignment)
	api.Delete("/assignments/:id", middleware.AdminOnly, handlers.DeleteAssignment)

	// 3. Manage Keuangan (Laporan Total)
	api.Get("/cash/admin", middleware.AdminOnly, handlers.GetAdminCashReport)

	// 4. Manage User (Reset Password & Kick)
	api.Get("/users", middleware.AdminOnly, handlers.GetAllUsers)
	api.Put("/users/:id/reset", middleware.AdminOnly, handlers.ResetUserPassword)
	api.Delete("/users/:id", middleware.AdminOnly, handlers.DeleteUser)

	// 5. Manage Pengumuman
	api.Post("/announcements", middleware.AdminOnly, handlers.CreateAnnouncement)
	api.Delete("/announcements/:id", middleware.AdminOnly, handlers.DeleteAnnouncement)

	app.Static("/uploads", "./public/uploads")

	// ------------------------------------------
	// Server Listen
	// ------------------------------------------
	log.Println("Server running on port 8080")
	log.Fatal(app.Listen(":8080"))
}
