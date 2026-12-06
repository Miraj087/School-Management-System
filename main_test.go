package main

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"school-management/models"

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

func TestImportStudentSeedIsIdempotent(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "students.db")
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	if err := migrateStudentImportTables(db); err != nil {
		t.Fatal(err)
	}

	var classSix models.StudentClass
	if err := db.Create(&models.StudentClass{Name: "6"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.First(&classSix, "name = ?", "6").Error; err != nil {
		t.Fatal(err)
	}
	var year models.StudentYear
	if err := db.Create(&models.StudentYear{Name: "2026"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.First(&year, "name = ?", "2026").Error; err != nil {
		t.Fatal(err)
	}
	var misspelledMorning models.StudentShift
	if err := db.Create(&models.StudentShift{Name: "Morining"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.First(&misspelledMorning, "name = ?", "Morining").Error; err != nil {
		t.Fatal(err)
	}
	var dayShift models.StudentShift
	if err := db.Create(&models.StudentShift{Name: "Day"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.First(&dayShift, "name = ?", "Day").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.StudentGroup{Name: "Science"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.StudentGroup{Name: "Humanities"}).Error; err != nil {
		t.Fatal(err)
	}
	existing := models.Student{
		Name:      "Existing student",
		StudentID: "KEEP001",
		ClassID:   classSix.ID,
		YearID:    year.ID,
		ShiftID:   misspelledMorning.ID,
		Status:    "active",
	}
	if err := db.Create(&existing).Error; err != nil {
		t.Fatal(err)
	}

	inserted, skipped, err := importStudentSeed(db)
	if err != nil {
		t.Fatalf("first import failed: %v", err)
	}
	if inserted != 100 || skipped != 0 {
		t.Fatalf("first import inserted %d and skipped %d; want 100 and 0", inserted, skipped)
	}

	inserted, skipped, err = importStudentSeed(db)
	if err != nil {
		t.Fatalf("second import failed: %v", err)
	}
	if inserted != 0 || skipped != 100 {
		t.Fatalf("second import inserted %d and skipped %d; want 0 and 100", inserted, skipped)
	}

	var total int64
	if err := db.Model(&models.Student{}).Count(&total).Error; err != nil {
		t.Fatal(err)
	}
	if total != 101 {
		t.Fatalf("student count = %d, want 101 including the existing student", total)
	}
	var preserved models.Student
	if err := db.First(&preserved, "student_id = ?", "KEEP001").Error; err != nil {
		t.Fatalf("existing student was not preserved: %v", err)
	}
	if preserved.Name != "Existing student" {
		t.Fatalf("existing student name changed to %q", preserved.Name)
	}

	var morning models.StudentShift
	if err := db.First(&morning, "name = ?", "Morning").Error; err != nil {
		t.Fatalf("Morning shift was not normalized: %v", err)
	}
	for classNumber := 1; classNumber <= 10; classNumber++ {
		var class models.StudentClass
		if err := db.First(&class, "name = ?", strconv.Itoa(classNumber)).Error; err != nil {
			t.Fatalf("class %d was not created: %v", classNumber, err)
		}
		for _, shiftID := range []uint{morning.ID, dayShift.ID} {
			var count int64
			if err := db.Model(&models.Student{}).
				Where("class_id = ? AND shift_id = ? AND student_id LIKE 'STU%'", class.ID, shiftID).
				Count(&count).Error; err != nil {
				t.Fatal(err)
			}
			if count != 5 {
				t.Fatalf("class %d shift %d has %d seeded students, want 5", classNumber, shiftID, count)
			}
		}
	}
}
