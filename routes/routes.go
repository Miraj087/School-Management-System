package routes

import (
	"school-management/controllers"
	"school-management/middleware"
	"school-management/models"

	"github.com/gin-gonic/gin"
)

func crud[T any](read, write *gin.RouterGroup, path string) {
	read.GET(path, controllers.ListItems[T]())
	write.POST(path, controllers.CreateItem[T]())
	write.PUT(path+"/:id", controllers.UpdateItem[T]())
	write.DELETE(path+"/:id", controllers.DeleteItem[T]())
}

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api")

	api.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Server is running"})
	})
	api.POST("/auth/login", controllers.Login)

	auth := api.Group("")
	auth.Use(middleware.AuthRequired())
	auth.GET("/profile", controllers.Profile)
	auth.PUT("/auth/change-password", controllers.ChangePassword)

	student := auth.Group("")
	student.Use(middleware.RequireRole("student"))
	student.GET("/student/me", controllers.StudentProfile)
	student.GET("/student/marks", controllers.StudentMarks)
	student.GET("/student/attendance", controllers.StudentAttendance)
	student.GET("/student/fees", controllers.StudentFees)
	student.GET("/student/routines", controllers.StudentRoutines)

	staff := auth.Group("")
	staff.Use(middleware.RequireRole("admin", "teacher", "accountant"))

	admin := auth.Group("")
	admin.Use(middleware.RequireRole("admin"))
	admin.GET("/users", controllers.ListUsers)
	admin.POST("/users", controllers.CreateUser)

	admin.GET("/teachers", controllers.ListTeachers)
	admin.POST("/teachers", controllers.CreateTeacher)
	admin.PUT("/teachers/:id", controllers.UpdateTeacher)
	admin.DELETE("/teachers/:id", controllers.DeleteTeacher)
	staff.GET("/teachers/me", controllers.MyTeacherProfile)
	staff.PUT("/teachers/me", controllers.UpdateMyTeacherProfile)
	admin.GET("/teacher-assignments", controllers.ListTeacherAssignments)
	admin.POST("/teacher-assignments", controllers.CreateTeacherAssignment)
	admin.DELETE("/teacher-assignments/:id", controllers.DeleteTeacherAssignment)

	accountant := auth.Group("")
	accountant.Use(middleware.RequireRole("admin", "accountant"))
	accountant.GET("/fees", controllers.ListFees)
	accountant.POST("/fees", controllers.CreateFee)
	accountant.PUT("/fees/:id", controllers.UpdateFee)
	accountant.DELETE("/fees/:id", controllers.DeleteFee)

	staff.GET("/routines", controllers.ListRoutines)
	admin.POST("/routines", controllers.CreateRoutine)
	admin.PUT("/routines/:id", controllers.UpdateRoutine)
	admin.DELETE("/routines/:id", controllers.DeleteRoutine)

	teacher := auth.Group("")
	teacher.Use(middleware.RequireRole("teacher"))
	teacher.GET("/teacher-assignments/me", controllers.MyTeacherAssignments)
	teacher.POST("/marks/entry", controllers.EnterMarks)
	teacher.PUT("/marks/:id", controllers.UpdateMark)

	teacherAttendance := auth.Group("")
	teacherAttendance.Use(middleware.RequireRole("admin", "teacher"))
	staff.GET("/attendance", controllers.ListAttendance)
	teacherAttendance.POST("/attendance", controllers.EnterAttendance)

	crud[models.StudentClass](staff, admin, "/classes")
	crud[models.StudentYear](staff, admin, "/years")
	crud[models.StudentGroup](staff, admin, "/groups")
	crud[models.StudentShift](staff, admin, "/shifts")
	crud[models.ExamType](staff, admin, "/exam-types")
	crud[models.Subject](staff, admin, "/subjects")

	staff.GET("/assign-subjects", controllers.ListAssignSubjects)
	admin.POST("/assign-subjects", controllers.CreateAssignSubject)
	admin.DELETE("/assign-subjects/:id", controllers.DeleteAssignSubject)

	staff.GET("/students", controllers.ListStudents)
	staff.GET("/students/:id", controllers.GetStudent)
	admin.POST("/students", controllers.CreateStudent)
	admin.PUT("/students/:id", controllers.UpdateStudent)
	admin.DELETE("/students/:id", controllers.DeleteStudent)

	staff.GET("/marks", controllers.ListMarks)
	staff.GET("/marks/marksheet/:id", controllers.Marksheet)
}
