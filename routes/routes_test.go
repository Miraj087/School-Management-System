package routes

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"school-management/config"
	"school-management/models"
	"school-management/utils"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestAuthAndFeeRoleAccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("JWT_SECRET", "test-secret-with-more-than-thirty-two-bytes")

	previousDB := config.DB
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "api-test.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	config.DB = db
	t.Cleanup(func() {
		config.DB = previousDB
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	if err := db.AutoMigrate(
		&models.User{}, &models.StudentClass{}, &models.StudentYear{}, &models.StudentGroup{},
		&models.StudentShift{}, &models.ExamType{}, &models.Subject{}, &models.AssignSubject{},
		&models.Teacher{}, &models.TeacherAssignment{}, &models.Student{}, &models.StudentCredential{}, &models.Attendance{},
		&models.StudentFee{}, &models.ClassRoutine{}, &models.Mark{},
	); err != nil {
		t.Fatal(err)
	}
	passwordHash, err := utils.HashPassword("test-password-123")
	if err != nil {
		t.Fatal(err)
	}
	for _, user := range []models.User{
		{Name: "Test Admin", Email: "admin@example.test", Password: passwordHash, Role: "admin"},
		{Name: "Test Teacher", Email: "teacher@example.test", Password: passwordHash, Role: "teacher"},
	} {
		if err := db.Create(&user).Error; err != nil {
			t.Fatal(err)
		}
	}

	class := models.StudentClass{Name: "Test class"}
	year := models.StudentYear{Name: "2026"}
	shift := models.StudentShift{Name: "Morning"}
	subject := models.Subject{Name: "Math"}
	unassignedSubject := models.Subject{Name: "Science"}
	exam := models.ExamType{Name: "Final"}
	for _, value := range []interface{}{&class, &year, &shift, &subject, &unassignedSubject, &exam} {
		if err := db.Create(value).Error; err != nil {
			t.Fatal(err)
		}
	}
	student := models.Student{
		Name: "Test Student", StudentID: "STU-100", ClassID: class.ID, YearID: year.ID, ShiftID: shift.ID, Status: "active",
	}
	if err := db.Create(&student).Error; err != nil {
		t.Fatal(err)
	}
	otherStudent := models.Student{
		Name: "Other Student", StudentID: "STU-200", ClassID: class.ID, YearID: year.ID, ShiftID: shift.ID, Status: "active",
	}
	if err := db.Create(&otherStudent).Error; err != nil {
		t.Fatal(err)
	}
	studentPassword, err := utils.HashPassword("student-password-123")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.StudentCredential{StudentID: student.ID, Password: studentPassword}).Error; err != nil {
		t.Fatal(err)
	}
	marks := []models.Mark{
		{StudentID: student.ID, SubjectID: subject.ID, ExamTypeID: exam.ID, YearID: year.ID, Marks: 88},
		{StudentID: otherStudent.ID, SubjectID: subject.ID, ExamTypeID: exam.ID, YearID: year.ID, Marks: 41},
	}
	if err := db.Create(&marks).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	SetupRoutes(router)

	unauthenticated := httptest.NewRecorder()
	router.ServeHTTP(unauthenticated, httptest.NewRequest(http.MethodGet, "/api/fees", nil))
	if unauthenticated.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated GET /api/fees status = %d, want %d", unauthenticated.Code, http.StatusUnauthorized)
	}

	adminToken := loginForTest(t, router, "admin@example.test")
	createStudentRequest := httptest.NewRequest(http.MethodPost, "/api/students", bytes.NewBufferString(
		`{"name":"New Student","student_id":"STU-300","class_id":1,"year_id":1,"shift_id":1,"dob":"2010-03-01","guardian_blood_group":"O+","password":"temporary-password-123"}`,
	))
	createStudentRequest.Header.Set("Content-Type", "application/json")
	createStudentRequest.Header.Set("Authorization", "Bearer "+adminToken)
	createStudentResponse := httptest.NewRecorder()
	router.ServeHTTP(createStudentResponse, createStudentRequest)
	if createStudentResponse.Code != http.StatusCreated {
		t.Fatalf("admin POST /api/students status = %d, want %d: %s", createStudentResponse.Code, http.StatusCreated, createStudentResponse.Body.String())
	}
	var createdStudent models.Student
	if err := json.Unmarshal(createStudentResponse.Body.Bytes(), &createdStudent); err != nil {
		t.Fatal(err)
	}
	if createdStudent.DOB != "2010-03-01" || createdStudent.GuardianBloodGroup != "O+" {
		t.Fatalf("created student personal details = DOB %q, guardian blood group %q", createdStudent.DOB, createdStudent.GuardianBloodGroup)
	}
	if bytes.Contains(createStudentResponse.Body.Bytes(), []byte("temporary-password-123")) ||
		bytes.Contains(createStudentResponse.Body.Bytes(), []byte("$2")) {
		t.Fatal("student create response exposed the password or its hash")
	}
	if token := loginStudentForTest(t, router, "STU-300", "temporary-password-123"); token == "" {
		t.Fatal("newly created student could not log in")
	}

	adminRequest := httptest.NewRequest(http.MethodGet, "/api/fees", nil)
	adminRequest.Header.Set("Authorization", "Bearer "+adminToken)
	adminResponse := httptest.NewRecorder()
	router.ServeHTTP(adminResponse, adminRequest)
	if adminResponse.Code != http.StatusOK {
		t.Fatalf("admin GET /api/fees status = %d, want %d: %s", adminResponse.Code, http.StatusOK, adminResponse.Body.String())
	}

	adminMarkEntryRequest := httptest.NewRequest(http.MethodPost, "/api/marks/entry", bytes.NewBufferString(
		`{"exam_type_id":1,"year_id":1,"subject_id":1,"entries":[{"student_code":"STU-100","marks":45}]}`,
	))
	adminMarkEntryRequest.Header.Set("Content-Type", "application/json")
	adminMarkEntryRequest.Header.Set("Authorization", "Bearer "+adminToken)
	adminMarkEntryResponse := httptest.NewRecorder()
	router.ServeHTTP(adminMarkEntryResponse, adminMarkEntryRequest)
	if adminMarkEntryResponse.Code != http.StatusForbidden {
		t.Fatalf("admin POST /api/marks/entry status = %d, want %d", adminMarkEntryResponse.Code, http.StatusForbidden)
	}

	teacherToken := loginForTest(t, router, "teacher@example.test")
	var teacherUser models.User
	if err := db.Where("email = ?", "teacher@example.test").First(&teacherUser).Error; err != nil {
		t.Fatal(err)
	}
	teacher := models.Teacher{UserID: teacherUser.ID}
	if err := db.Create(&teacher).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.TeacherAssignment{
		TeacherID: teacher.ID, ClassID: class.ID, SubjectID: subject.ID,
	}).Error; err != nil {
		t.Fatal(err)
	}
	assignmentRequest := httptest.NewRequest(http.MethodGet, "/api/teacher-assignments/me", nil)
	assignmentRequest.Header.Set("Authorization", "Bearer "+teacherToken)
	assignmentResponse := httptest.NewRecorder()
	router.ServeHTTP(assignmentResponse, assignmentRequest)
	if assignmentResponse.Code != http.StatusOK {
		t.Fatalf("teacher GET /api/teacher-assignments/me status = %d, want %d: %s", assignmentResponse.Code, http.StatusOK, assignmentResponse.Body.String())
	}
	var teacherAssignments []models.TeacherAssignment
	if err := json.Unmarshal(assignmentResponse.Body.Bytes(), &teacherAssignments); err != nil {
		t.Fatal(err)
	}
	if len(teacherAssignments) != 1 || teacherAssignments[0].ClassID != class.ID || teacherAssignments[0].SubjectID != subject.ID {
		t.Fatalf("teacher assignments = %#v, want the teacher's assigned class and subject", teacherAssignments)
	}
	teacherProfileRequest := httptest.NewRequest(http.MethodGet, "/api/teachers/me", nil)
	teacherProfileRequest.Header.Set("Authorization", "Bearer "+teacherToken)
	teacherProfileResponse := httptest.NewRecorder()
	router.ServeHTTP(teacherProfileResponse, teacherProfileRequest)
	if teacherProfileResponse.Code != http.StatusOK {
		t.Fatalf("teacher GET /api/teachers/me status = %d, want %d: %s", teacherProfileResponse.Code, http.StatusOK, teacherProfileResponse.Body.String())
	}
	var teacherProfile models.Teacher
	if err := json.Unmarshal(teacherProfileResponse.Body.Bytes(), &teacherProfile); err != nil {
		t.Fatal(err)
	}
	if len(teacherProfile.Assignments) != 1 ||
		teacherProfile.Assignments[0].Class.Name != class.Name ||
		teacherProfile.Assignments[0].Subject.Name != subject.Name {
		t.Fatalf("teacher profile assignments = %#v, want assigned class and subject names", teacherProfile.Assignments)
	}
	markEntryRequest := httptest.NewRequest(http.MethodPost, "/api/marks/entry", bytes.NewBufferString(
		`{"exam_type_id":1,"year_id":1,"subject_id":1,"entries":[{"student_code":"STU-100","marks":45}]}`,
	))
	markEntryRequest.Header.Set("Content-Type", "application/json")
	markEntryRequest.Header.Set("Authorization", "Bearer "+teacherToken)
	markEntryResponse := httptest.NewRecorder()
	router.ServeHTTP(markEntryResponse, markEntryRequest)
	if markEntryResponse.Code != http.StatusOK {
		t.Fatalf("teacher POST /api/marks/entry status = %d, want %d: %s", markEntryResponse.Code, http.StatusOK, markEntryResponse.Body.String())
	}
	unassignedMarkBody, err := json.Marshal(map[string]interface{}{
		"exam_type_id": exam.ID,
		"year_id":      year.ID,
		"subject_id":   unassignedSubject.ID,
		"entries":      []map[string]interface{}{{"student_code": "STU-100", "marks": 45}},
	})
	if err != nil {
		t.Fatal(err)
	}
	unassignedMarkRequest := httptest.NewRequest(http.MethodPost, "/api/marks/entry", bytes.NewReader(unassignedMarkBody))
	unassignedMarkRequest.Header.Set("Content-Type", "application/json")
	unassignedMarkRequest.Header.Set("Authorization", "Bearer "+teacherToken)
	unassignedMarkResponse := httptest.NewRecorder()
	router.ServeHTTP(unassignedMarkResponse, unassignedMarkRequest)
	if unassignedMarkResponse.Code != http.StatusForbidden {
		t.Fatalf("teacher POST /api/marks/entry for unassigned subject status = %d, want %d", unassignedMarkResponse.Code, http.StatusForbidden)
	}
	var savedMark models.Mark
	if err := db.Where("student_id = ? AND subject_id = ? AND exam_type_id = ? AND year_id = ?",
		student.ID, subject.ID, exam.ID, year.ID).First(&savedMark).Error; err != nil {
		t.Fatal(err)
	}
	if savedMark.Marks != 45 {
		t.Fatalf("saved marks = %v, want 45", savedMark.Marks)
	}
	markSearchRequest := httptest.NewRequest(http.MethodGet, "/api/marks?student_code=STU-100", nil)
	markSearchRequest.Header.Set("Authorization", "Bearer "+teacherToken)
	markSearchResponse := httptest.NewRecorder()
	router.ServeHTTP(markSearchResponse, markSearchRequest)
	if markSearchResponse.Code != http.StatusOK {
		t.Fatalf("teacher GET /api/marks by student code status = %d, want %d: %s", markSearchResponse.Code, http.StatusOK, markSearchResponse.Body.String())
	}
	var searchedMarks []models.Mark
	if err := json.Unmarshal(markSearchResponse.Body.Bytes(), &searchedMarks); err != nil {
		t.Fatal(err)
	}
	if len(searchedMarks) != 1 || searchedMarks[0].StudentID != student.ID {
		t.Fatalf("marks searched by student code = %#v, want marks for student %d", searchedMarks, student.ID)
	}

	teacherRequest := httptest.NewRequest(http.MethodPost, "/api/fees", bytes.NewBufferString(`{"student_id":1,"title":"Tuition","period":"2026-01","amount":1000}`))
	teacherRequest.Header.Set("Content-Type", "application/json")
	teacherRequest.Header.Set("Authorization", "Bearer "+teacherToken)
	teacherResponse := httptest.NewRecorder()
	router.ServeHTTP(teacherResponse, teacherRequest)
	if teacherResponse.Code != http.StatusForbidden {
		t.Fatalf("teacher POST /api/fees status = %d, want %d", teacherResponse.Code, http.StatusForbidden)
	}

	studentToken := loginStudentForTest(t, router, "STU-100", "student-password-123")
	studentProfileRequest := httptest.NewRequest(http.MethodGet, "/api/student/me", nil)
	studentProfileRequest.Header.Set("Authorization", "Bearer "+studentToken)
	studentProfileResponse := httptest.NewRecorder()
	router.ServeHTTP(studentProfileResponse, studentProfileRequest)
	if studentProfileResponse.Code != http.StatusOK {
		t.Fatalf("student GET /api/student/me status = %d, want %d: %s", studentProfileResponse.Code, http.StatusOK, studentProfileResponse.Body.String())
	}
	var profile models.Student
	if err := json.Unmarshal(studentProfileResponse.Body.Bytes(), &profile); err != nil {
		t.Fatal(err)
	}
	if profile.ID != student.ID {
		t.Fatalf("student profile id = %d, want %d", profile.ID, student.ID)
	}

	studentMarksRequest := httptest.NewRequest(http.MethodGet, "/api/student/marks", nil)
	studentMarksRequest.Header.Set("Authorization", "Bearer "+studentToken)
	studentMarksResponse := httptest.NewRecorder()
	router.ServeHTTP(studentMarksResponse, studentMarksRequest)
	if studentMarksResponse.Code != http.StatusOK {
		t.Fatalf("student GET /api/student/marks status = %d, want %d: %s", studentMarksResponse.Code, http.StatusOK, studentMarksResponse.Body.String())
	}
	var visibleMarks []models.Mark
	if err := json.Unmarshal(studentMarksResponse.Body.Bytes(), &visibleMarks); err != nil {
		t.Fatal(err)
	}
	if len(visibleMarks) != 1 || visibleMarks[0].StudentID != student.ID {
		t.Fatalf("student marks = %#v, want only marks for student %d", visibleMarks, student.ID)
	}

	studentListRequest := httptest.NewRequest(http.MethodGet, "/api/students", nil)
	studentListRequest.Header.Set("Authorization", "Bearer "+studentToken)
	studentListResponse := httptest.NewRecorder()
	router.ServeHTTP(studentListResponse, studentListRequest)
	if studentListResponse.Code != http.StatusForbidden {
		t.Fatalf("student GET /api/students status = %d, want %d", studentListResponse.Code, http.StatusForbidden)
	}
}

func loginForTest(t *testing.T, router http.Handler, email string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"email": email, "password": "test-password-123"})
	request := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}

	var result struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Token == "" {
		t.Fatal("login response did not contain a token")
	}
	return result.Token
}

func loginStudentForTest(t *testing.T, router http.Handler, studentID, password string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"identifier": studentID, "password": password})
	request := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("student login status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	var result struct {
		Token string `json:"token"`
		User  struct {
			Role string `json:"role"`
		} `json:"user"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Token == "" || result.User.Role != "student" {
		t.Fatalf("student login response user = %#v, token empty: %t", result.User, result.Token == "")
	}
	return result.Token
}
