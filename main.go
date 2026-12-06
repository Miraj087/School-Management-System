package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/mail"
	"os"
	"path/filepath"
	"strings"
	"time"

	"school-management/config"
	"school-management/frontend"
	"school-management/middleware"
	"school-management/models"
	"school-management/routes"
	"school-management/utils"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file was not found")
	}

	if len(os.Args) > 1 && os.Args[1] == "backup" {
		config.ConnectDatabase()
		path, err := createDatabaseBackup(config.DB)
		if err != nil {
			log.Fatal("Database backup failed: ", err)
		}
		log.Println("Database backup created: ", path)
		return
	}

	if len(os.Args) > 1 && os.Args[1] == "import-students" {
		config.ConnectDatabase()
		if err := migrateStudentImportTables(config.DB); err != nil {
			log.Fatal("Student import migration failed: ", err)
		}
		inserted, skipped, err := importStudentSeed(config.DB)
		if err != nil {
			log.Fatal("Student import failed: ", err)
		}
		log.Printf("Student import complete: %d inserted, %d already present", inserted, skipped)
		return
	}

	if err := validateJWTSecret(os.Getenv("JWT_SECRET")); err != nil {
		log.Fatal(err)
	}

	config.ConnectDatabase()

	if err := config.DB.AutoMigrate(
		&models.User{},
		&models.StudentClass{},
		&models.StudentYear{},
		&models.StudentGroup{},
		&models.StudentShift{},
		&models.ExamType{},
		&models.Subject{},
		&models.AssignSubject{},
		&models.Teacher{},
		&models.TeacherAssignment{},
		&models.Student{},
		&models.StudentCredential{},
		&models.Attendance{},
		&models.StudentFee{},
		&models.ClassRoutine{},
		&models.Mark{},
	); err != nil {
		log.Fatal("Database migration failed: ", err)
	}

	if err := seedAdmin(); err != nil {
		log.Fatal("Initial admin could not be created: ", err)
	}

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), middleware.SecurityHeaders(), middleware.CORS())
	if err := r.SetTrustedProxies(nil); err != nil {
		log.Fatal("Trusted proxies could not be configured: ", err)
	}
	routes.SetupRoutes(r)
	frontend.RegisterRoutes(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}
	log.Println("Server running: http://localhost:" + port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Server stopped: ", err)
	}
}

func validateJWTSecret(secret string) error {
	if len([]byte(secret)) < 32 {
		return errors.New("JWT_SECRET must be at least 32 bytes")
	}
	return nil
}

func seedAdmin() error {
	var count int64
	if err := config.DB.Model(&models.User{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	email := strings.TrimSpace(os.Getenv("INITIAL_ADMIN_EMAIL"))
	password := os.Getenv("INITIAL_ADMIN_PASSWORD")
	parsedEmail, emailErr := mail.ParseAddress(email)
	if emailErr != nil || parsedEmail.Address != email || len(password) < 12 {
		return errors.New("For an empty database, set INITIAL_ADMIN_EMAIL and INITIAL_ADMIN_PASSWORD (at least 12 characters)")
	}
	hash, err := utils.HashPassword(password)
	if err != nil {
		return err
	}
	if err := config.DB.Create(&models.User{
		Name:     "Admin",
		Email:    email,
		Password: hash,
		Role:     "admin",
	}).Error; err != nil {
		return err
	}
	log.Println("Initial admin created. Change the password after login.")
	return nil
}

func createDatabaseBackup(db interface {
	DB() (*sql.DB, error)
}) (string, error) {
	rawDB, err := db.DB()
	if err != nil {
		return "", err
	}
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "school.db"
	}
	if dbPath == ":memory:" {
		return "", errors.New("in-memory databases cannot be backed up")
	}
	sourcePath, err := filepath.Abs(dbPath)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(sourcePath); err != nil {
		return "", fmt.Errorf("database file not found: %w", err)
	}

	backupDir := os.Getenv("BACKUP_DIR")
	if backupDir == "" {
		backupDir = "backups"
	}
	backupDir, err = filepath.Abs(backupDir)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(backupDir, 0700); err != nil {
		return "", err
	}
	backupPath := filepath.Join(backupDir, "school-"+time.Now().Format("20060102-150405.000000000")+".db")
	if filepath.Clean(backupPath) == filepath.Clean(sourcePath) {
		return "", errors.New("backup path must differ from the database file")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if _, err := rawDB.ExecContext(ctx, "VACUUM INTO ?", backupPath); err != nil {
		return "", err
	}
	return backupPath, nil
}
