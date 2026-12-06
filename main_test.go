package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestValidateJWTSecret(t *testing.T) {
	if err := validateJWTSecret("short"); err == nil {
		t.Fatal("expected a short JWT secret to be rejected")
	}
	if err := validateJWTSecret("a-long-enough-test-secret-with-32-bytes"); err != nil {
		t.Fatalf("expected a sufficiently long secret to pass: %v", err)
	}
}

func TestCreateDatabaseBackup(t *testing.T) {
	root := t.TempDir()
	dbPath := filepath.Join(root, "school.db")
	backupDir := filepath.Join(root, "backups")
	t.Setenv("DB_PATH", dbPath)
	t.Setenv("BACKUP_DIR", backupDir)

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sourceSQL, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sourceSQL.Close()
	if err := db.Exec("CREATE TABLE backup_probe (value TEXT NOT NULL)").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO backup_probe (value) VALUES (?)", "preserved").Error; err != nil {
		t.Fatal(err)
	}

	path, err := createDatabaseBackup(db)
	if err != nil {
		t.Fatalf("createDatabaseBackup returned an error: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("backup file was not created: %v", err)
	}

	backup, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	backupSQL, err := backup.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer backupSQL.Close()
	var value string
	if err := backup.Raw("SELECT value FROM backup_probe").Scan(&value).Error; err != nil {
		t.Fatal(err)
	}
	if value != "preserved" {
		t.Fatalf("backup data = %q, want %q", value, "preserved")
	}
}
