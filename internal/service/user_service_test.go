// internal/service/user_service_test.go

package service

import (
	"testing"
	"time"
)

func TestCalculateAge_BirthdayPassed(t *testing.T) {
	dob := time.Now().AddDate(-25, 0, -1) // 25 years ago, yesterday
	age := CalculateAge(dob)
	if age != 25 {
		t.Errorf("expected 25, got %d", age)
	}
}

func TestCalculateAge_BirthdayNotYet(t *testing.T) {
	dob := time.Now().AddDate(-25, 0, 10) // birthday is 10 days from now
	age := CalculateAge(dob)
	if age != 24 {
		t.Errorf("expected 24, got %d", age)
	}
}

func TestCalculateAge_BirthdayToday(t *testing.T) {
	dob := time.Now().AddDate(-30, 0, 0) // exactly 30 years ago today
	age := CalculateAge(dob)
	if age != 30 {
		t.Errorf("expected 30, got %d", age)
	}
}

func TestCalculateAge_FixedDate(t *testing.T) {
	dob := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	age := CalculateAge(dob)
	if age < 35 {
		t.Errorf("expected age >= 35 for DOB 1990-01-01, got %d", age)
	}
}
