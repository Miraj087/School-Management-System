package controllers

import (
	"testing"

	"school-management/models"
)

func TestFeeStatusAndDue(t *testing.T) {
	tests := []struct {
		name       string
		paid       float64
		wantStatus string
		wantDue    float64
	}{
		{name: "unpaid", paid: 0, wantStatus: "unpaid", wantDue: 500},
		{name: "partial", paid: 200, wantStatus: "partial", wantDue: 300},
		{name: "paid", paid: 500, wantStatus: "paid", wantDue: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toFeeResponse(models.StudentFee{Amount: 500, PaidAmount: tt.paid})
			if got.Status != tt.wantStatus || got.DueAmount != tt.wantDue {
				t.Fatalf("got status=%q due=%v; want status=%q due=%v",
					got.Status, got.DueAmount, tt.wantStatus, tt.wantDue)
			}
		})
	}
}

func TestValidRoutineInput(t *testing.T) {
	valid := routineInput{
		ClassID: 1, SubjectID: 2, TeacherID: 3,
		Day: "Monday", StartTime: "09:00", EndTime: "09:45",
	}
	if !validRoutineInput(valid) {
		t.Fatal("expected a valid weekly routine")
	}

	invalid := valid
	invalid.EndTime = "09:00"
	if validRoutineInput(invalid) {
		t.Fatal("expected a zero-length routine to be invalid")
	}
	invalid = valid
	invalid.Day = "Funday"
	if validRoutineInput(invalid) {
		t.Fatal("expected an unknown weekday to be invalid")
	}
}
