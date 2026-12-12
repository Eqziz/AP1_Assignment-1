package company

import (
	"bufio"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Employee represents a company employee whose details can be retrieved.
type Employee interface {
	GetDetails() string
}

// FullTimeEmployee represents a salaried full-time employee.
type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

// GetDetails returns a formatted summary of the full-time employee.
func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("[Full-Time] ID: %d | Name: %s | Monthly Salary: %.2f", f.ID, f.Name, f.MonthlySalary)
}

// PartTimeEmployee represents an hourly part-time employee.
type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

// GetDetails returns a formatted summary of the part-time employee.
func (p PartTimeEmployee) GetDetails() string {
	total := p.HourlyRate * p.HoursWorked
	return fmt.Sprintf("[Part-Time] ID: %d | Name: %s | Rate: %.2f/hr | Hours: %.1f | Pay: %.2f",
		p.ID, p.Name, p.HourlyRate, p.HoursWorked, total)
}

// Company stores employees in a map keyed by employee ID.
type Company struct {
	employees map[uint64]Employee
}

// NewCompany creates and initializes an empty Company.
func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

// AddEmployee adds an employee under the given ID, returning an error if the ID already exists.
func (c *Company) AddEmployee(id uint64, e Employee) error {
	if e == nil {
		return fmt.Errorf("employee cannot be nil")
	}
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

// ListEmployees prints the details of every employee in deterministic ID order.
func (c *Company) ListEmployees() {
	if len(c.employees) == 0 {
		fmt.Println("No employees registered.")
		return
	}

	ids := make([]uint64, 0, len(c.employees))
	for id := range c.employees {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	for _, id := range ids {
		fmt.Println(c.employees[id].GetDetails())
	}
}

func promptLine(scanner *bufio.Scanner, label string) (string, bool) {
	fmt.Print(label)
	if !scanner.Scan() {
		return "", false
	}
	return strings.TrimSpace(scanner.Text()), true
}

// RunMenu runs the interactive console menu for the company package.
func RunMenu(scanner *bufio.Scanner) {
	comp := NewCompany()
	_ = comp.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Alice Johnson", MonthlySalary: 4500})
	_ = comp.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Bob Smith", HourlyRate: 25, HoursWorked: 80})

	for {
		fmt.Println("\n=== Company ===")
		fmt.Println("1. Add full-time employee  2. Add part-time employee  3. List employees  0. Back")
		choice, ok := promptLine(scanner, "> ")
		if !ok {
			return
		}

		switch choice {
		case "1":
			idStr, ok := promptLine(scanner, "ID: ")
			if !ok {
				return
			}
			id, err := strconv.ParseUint(idStr, 10, 64)
			if err != nil {
				fmt.Println("Error: invalid ID")
				continue
			}
			name, ok := promptLine(scanner, "Name: ")
			if !ok {
				return
			}
			salStr, ok := promptLine(scanner, "Monthly salary: ")
			if !ok {
				return
			}
			salary, err := strconv.ParseFloat(salStr, 64)
			if err != nil || salary < 0 {
				fmt.Println("Error: invalid salary")
				continue
			}
			if err := comp.AddEmployee(id, FullTimeEmployee{ID: id, Name: name, MonthlySalary: salary}); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Println("Full-time employee added.")
			}
		case "2":
			idStr, ok := promptLine(scanner, "ID: ")
			if !ok {
				return
			}
			id, err := strconv.ParseUint(idStr, 10, 64)
			if err != nil {
				fmt.Println("Error: invalid ID")
				continue
			}
			name, ok := promptLine(scanner, "Name: ")
			if !ok {
				return
			}
			rateStr, ok := promptLine(scanner, "Hourly rate: ")
			if !ok {
				return
			}
			rate, err := strconv.ParseFloat(rateStr, 64)
			if err != nil || rate < 0 {
				fmt.Println("Error: invalid hourly rate")
				continue
			}
			hoursStr, ok := promptLine(scanner, "Hours worked: ")
			if !ok {
				return
			}
			hours, err := strconv.ParseFloat(hoursStr, 64)
			if err != nil || hours < 0 {
				fmt.Println("Error: invalid hours worked")
				continue
			}
			if err := comp.AddEmployee(id, PartTimeEmployee{ID: id, Name: name, HourlyRate: rate, HoursWorked: hours}); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Println("Part-time employee added.")
			}
		case "3":
			comp.ListEmployees()
		case "0":
			return
		default:
			fmt.Println("Invalid option. Please choose 0-3.")
		}
	}
}
