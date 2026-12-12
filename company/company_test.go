package company

import (
	"strings"
	"testing"
)

func TestCompanyAddAndDetails(t *testing.T) {
	c := NewCompany()

	ft := FullTimeEmployee{ID: 1, Name: "Alice", MonthlySalary: 5000}
	pt := PartTimeEmployee{ID: 2, Name: "Bob", HourlyRate: 20, HoursWorked: 40}

	if err := c.AddEmployee(ft.ID, ft); err != nil {
		t.Fatalf("unexpected error adding full-time employee: %v", err)
	}
	if err := c.AddEmployee(pt.ID, pt); err != nil {
		t.Fatalf("unexpected error adding part-time employee: %v", err)
	}

	// Duplicate ID must fail
	if err := c.AddEmployee(1, pt); err == nil {
		t.Fatal("expected error for duplicate employee ID, got nil")
	}

	// Nil employee must fail
	if err := c.AddEmployee(3, nil); err == nil {
		t.Fatal("expected error for nil employee, got nil")
	}

	if !strings.Contains(ft.GetDetails(), "Alice") {
		t.Fatalf("expected full-time details to contain Alice, got %q", ft.GetDetails())
	}
	if !strings.Contains(pt.GetDetails(), "Bob") {
		t.Fatalf("expected part-time details to contain Bob, got %q", pt.GetDetails())
	}
}
