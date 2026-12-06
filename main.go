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
	if err:= godotenv.Load(); err!= nil {
 log.Println(".env ফাইল পাওয়া যায়নি")
}

	if len(os.Args) > 1 && os.Args[1] == "backup" {
 config.ConnectDatabase()
 path, err:= createDatabaseBackup(config.DB)
 if err!= nil {
 log.Fatal("Database backup হয়নি: ", err)
}
 log.Println("Database backup তৈরি হয়েছে: ", path)
 return
}

	if err:= validateJWTSecret(os.Getenv("JWT_SECRET")); err!= nil {
 log.Fatal(err)
}

	config.ConnectDatabase()

	if err:= config.DB.AutoMigrate(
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
); err!= nil {
 log.Fatal("Table তৈরি হয়নি: ", err)
}

	if err:= seedAdmin(); err!= nil {
 log.Fatal("প্রথম admin তৈরি করা যায়নি: ", err)
}

	r:= gin.New()
	r.Use(gin.Logger(), gin.Recovery(), middleware.SecurityHeaders(), middleware.CORS())
	if err:= r.SetTrustedProxies(nil); err!= nil {
 log.Fatal("Trusted proxies সেট করা যায়নি: ", err)
}
	routes.SetupRoutes(r)
	frontend.RegisterRoutes(r)

	port:= os.Getenv("PORT")
	if port == "" {
 port = "8081"
}
	log.Println("Server চালু: http://localhost:" + port)
	if err:= r.Run(":" + port); err!= nil {
 log.Fatal("Server বন্ধ হয়েছে: ", err)
}
}

func validateJWTSecret(secret string) error {
	if len([]byte(secret)) < 32 {
 return errors.New("JWT_SECRET কমপক্ষে ৩২ byte হতে হবে")
}
	return nil
}

func seedAdmin() error {
	var count int64
	if err:= config.DB.Model(&models.User{}).Count(&count).Error; err!= nil {
 return err
}
	if count > 0 {
 return nil
}
	email:= strings.TrimSpace(os.Getenv("INITIAL_ADMIN_EMAIL"))
	password:= os.Getenv("INITIAL_ADMIN_PASSWORD")
	parsedEmail, emailErr:= mail.ParseAddress(email)
	if emailErr!= nil || parsedEmail.Address!= email || len(password) < 12 {
 return errors.New("empty database-র জন্য INITIAL_ADMIN_EMAIL এবং কমপক্ষে ১২ অক্ষরের INITIAL_ADMIN_PASSWORD দিতে হবে")
}
	hash, err:= utils.HashPassword(password)
	if err!= nil {
 return err
}
	if err:= config.DB.Create(&models.User{
 Name: "Admin",
 Email: email,
 Password: hash,
 Role: "admin",
}).Error; err!= nil {
 return err
}
	log.Println("প্রথম admin তৈরি হয়েছে। Login করার পরে password পরিবর্তন করুন।")
	return nil
}

func createDatabaseBackup(db interface {
	DB() (*sql.DB, error)
}) (string, error) {
	rawDB, err:= db.DB()
	if err!= nil {
 return "", err
}
	dbPath:= os.Getenv("DB_PATH")
	if dbPath == "" {
 dbPath = "school.db"
}
	if dbPath == ":memory:" {
 return "", errors.New("in-memory database backup করা যায় না")
}
	sourcePath, err:= filepath.Abs(dbPath)
	if err!= nil {
 return "", err
}
	if _, err:= os.Stat(sourcePath); err!= nil {
 return "", fmt.Errorf("database file পাওয়া যায়নি: %w", err)
}

	backupDir:= os.Getenv("BACKUP_DIR")
	if backupDir == "" {
 backupDir = "backups"
}
	backupDir, err = filepath.Abs(backupDir)
	if err!= nil {
 return "", err
}
	if err:= os.MkdirAll(backupDir, 0700); err!= nil {
 return "", err
}
	backupPath:= filepath.Join(backupDir, "school-"+time.Now().Format("20060102-150405.000000000")+".db")
	if filepath.Clean(backupPath) == filepath.Clean(sourcePath) {
 return "", errors.New("backup path database file-এর সঙ্গে মিলে গেছে")
}

	ctx, cancel:= context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if _, err:= rawDB.ExecContext(ctx, "VACUUM INTO and", backupPath); err!= nil {
 return "", err
}
	return backupPath, nil
}
