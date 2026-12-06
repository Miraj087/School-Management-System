package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"school-management/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

//go:embed data/students.json
var studentSeedJSON []byte

type studentSeedData struct {
	AcademicYear string              `json:"academic_year"`
	Students     []studentSeedRecord `json:"students"`
}

type studentSeedRecord struct {
	StudentID  string `json:"student_id"`
	Name       string `json:"name"`
	Roll       int    `json:"roll"`
	DOB        string `json:"dob"`
	FatherName string `json:"father_name"`
	MotherName string `json:"mother_name"`
	BloodGroup string `json:"blood_group"`
	Class      int    `json:"class"`
	Group      string `json:"group"`
	Shift      string `json:"shift"`
}

func migrateStudentImportTables(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.StudentClass{},
		&models.StudentYear{},
		&models.StudentGroup{},
		&models.StudentShift{},
		&models.Student{},
	)
}

func importStudentSeed(db *gorm.DB) (inserted, skipped int64, err error) {
	var seed studentSeedData
	if err := json.Unmarshal(studentSeedJSON, &seed); err != nil {
		return 0, 0, fmt.Errorf("decode student seed data: %w", err)
	}
	if err := validateStudentSeed(seed); err != nil {
		return 0, 0, err
	}

	err = db.Transaction(func(tx *gorm.DB) error {
		classes := make(map[int]uint, 10)
		for classNumber := 1; classNumber <= 10; classNumber++ {
			class, err := ensureStudentClass(tx, strconv.Itoa(classNumber))
			if err != nil {
				return err
			}
			classes[classNumber] = class.ID
		}

		year, err := ensureStudentYear(tx, seed.AcademicYear)
		if err != nil {
			return err
		}

		groups := make(map[string]uint)
		for _, name := range []string{"Science", "Humanities"} {
			group, err := ensureStudentGroup(tx, name)
			if err != nil {
				return err
			}
			groups[name] = group.ID
		}

		shifts := make(map[string]uint, 2)
		for _, name := range []string{"Morning", "Day"} {
			shift, err := ensureStudentShift(tx, name)
			if err != nil {
				return err
			}
			shifts[name] = shift.ID
		}

		for _, record := range seed.Students {
			student := models.Student{
				Name:               record.Name,
				FatherName:         record.FatherName,
				MotherName:         record.MotherName,
				GuardianBloodGroup: record.BloodGroup,
				DOB:                record.DOB,
				Roll:               record.Roll,
				StudentID:          record.StudentID,
				ClassID:            classes[record.Class],
				YearID:             year.ID,
				ShiftID:            shifts[record.Shift],
				Status:             "active",
			}
			if record.Group != "" {
				groupID := groups[record.Group]
				student.GroupID = &groupID
			}

			result := tx.Omit(clause.Associations).
				Clauses(clause.OnConflict{
					Columns:   []clause.Column{{Name: "student_id"}},
					DoNothing: true,
				}).
				Create(&student)
			if result.Error != nil {
				return fmt.Errorf("import student %s: %w", record.StudentID, result.Error)
			}
			if result.RowsAffected == 0 {
				skipped++
			} else {
				inserted++
			}
		}
		return nil
	})
	if err != nil {
		return 0, 0, fmt.Errorf("import student seed: %w", err)
	}
	return inserted, skipped, nil
}

func validateStudentSeed(seed studentSeedData) error {
	if strings.TrimSpace(seed.AcademicYear) == "" {
		return errors.New("student seed academic_year is required")
	}
	if len(seed.Students) != 100 {
		return fmt.Errorf("student seed must contain exactly 100 students; found %d", len(seed.Students))
	}

	seenIDs := make(map[string]struct{}, len(seed.Students))
	seenRolls := make(map[string]struct{}, len(seed.Students))
	for index, record := range seed.Students {
		row := index + 1
		if strings.TrimSpace(record.StudentID) == "" || strings.TrimSpace(record.Name) == "" {
			return fmt.Errorf("student seed row %d requires student_id and name", row)
		}
		if _, exists := seenIDs[record.StudentID]; exists {
			return fmt.Errorf("student seed row %d has duplicate student_id %q", row, record.StudentID)
		}
		seenIDs[record.StudentID] = struct{}{}
		if _, err := time.Parse("2006-01-02", record.DOB); err != nil {
			return fmt.Errorf("student seed row %d has invalid date of birth %q", row, record.DOB)
		}
		if record.Class < 1 || record.Class > 10 || record.Roll < 1 || record.Roll > 10 {
			return fmt.Errorf("student seed row %d has an invalid class or roll", row)
		}
		if record.Shift != "Morning" && record.Shift != "Day" {
			return fmt.Errorf("student seed row %d has invalid shift %q", row, record.Shift)
		}
		expectedShift := "Day"
		if record.Roll%2 == 1 {
			expectedShift = "Morning"
		}
		if record.Shift != expectedShift {
			return fmt.Errorf("student seed row %d must use %s shift for roll %d", row, expectedShift, record.Roll)
		}
		if record.Class >= 9 {
			if record.Group != "Science" && record.Group != "Humanities" {
				return fmt.Errorf("student seed row %d requires Science or Humanities group", row)
			}
		} else if record.Group != "" {
			return fmt.Errorf("student seed row %d must not have a group before Class 9", row)
		}
		rollKey := fmt.Sprintf("%d:%d", record.Class, record.Roll)
		if _, exists := seenRolls[rollKey]; exists {
			return fmt.Errorf("student seed row %d duplicates roll %d in class %d", row, record.Roll, record.Class)
		}
		seenRolls[rollKey] = struct{}{}
	}
	return nil
}

func ensureStudentClass(tx *gorm.DB, name string) (models.StudentClass, error) {
	var item models.StudentClass
	err := tx.Where("name = ?", name).FirstOrCreate(&item, models.StudentClass{Name: name}).Error
	return item, err
}

func ensureStudentYear(tx *gorm.DB, name string) (models.StudentYear, error) {
	var item models.StudentYear
	err := tx.Where("name = ?", name).FirstOrCreate(&item, models.StudentYear{Name: name}).Error
	return item, err
}

func ensureStudentGroup(tx *gorm.DB, name string) (models.StudentGroup, error) {
	var item models.StudentGroup
	err := tx.Where("name = ?", name).FirstOrCreate(&item, models.StudentGroup{Name: name}).Error
	return item, err
}

func ensureStudentShift(tx *gorm.DB, name string) (models.StudentShift, error) {
	var item models.StudentShift
	result := tx.Where("name = ?", name).Limit(1).Find(&item)
	if result.Error != nil {
		return item, result.Error
	}
	if result.RowsAffected > 0 {
		return item, nil
	}
	if name == "Morning" {
		result = tx.Where("name = ?", "Morining").Limit(1).Find(&item)
		if result.Error != nil {
			return item, result.Error
		}
		if result.RowsAffected > 0 {
			if err := tx.Model(&item).Update("name", name).Error; err != nil {
				return item, err
			}
			item.Name = name
			return item, nil
		}
	}
	item.Name = name
	return item, tx.Create(&item).Error
}
