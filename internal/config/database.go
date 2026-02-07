package config

import (
	"fmt"
	"log"
	"os"

	"github.com/ahmadsyahani/bytes-mis/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := os.Getenv("DATABASE_URL")

	dbConfig := postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: true,
	}

	gormConfig := &gorm.Config{
		PrepareStmt:            false,
		Logger:                 logger.Default.LogMode(logger.Info),
		SkipDefaultTransaction: true,
	}

	var err error
	DB, err = gorm.Open(postgres.New(dbConfig), gormConfig)

	if err != nil {
		log.Fatal("❌ Gagal connect ke Database: ", err)
	}

	fmt.Println("✅ Sukses connect ke Database!")

	// --- 👇 SOLUSI PERBAIKAN: DROP TABLE LAMA 👇 ---
	// Un-comment baris ini SEKALI SAJA buat ngehapus tabel yang rusak
	// Setelah sukses jalanin sekali, bisa di-comment lagi.
	DB.Migrator().DropTable(&models.Assignment{})
	// -----------------------------------------------

	// Migrasi ulang (Bakal bikin tabel assignments baru yang lengkap)
	err = DB.AutoMigrate(
		&models.User{},
		&models.Schedule{},
		&models.Assignment{}, // Pastikan ini ada!
		&models.CashTransaction{},
		&models.Announcement{},
		&models.CashTransaction{},
	)

	if err != nil {
		log.Fatal("❌ Gagal migrasi database: ", err)
	}
	fmt.Println("✅ Database Migrated & Updated!")
}
