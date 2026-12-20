package company

import (
	"errors"
	"fmt"
	"sort"
)

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-time | ID: %d | Name: %s | Monthly salary: %.2f",
		e.ID, e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-time | ID: %d | Name: %s | Hourly rate: %.2f | Hours: %.1f | Pay: %.2f",
		e.ID, e.Name, e.HourlyRate, e.HoursWorked, e.HourlyRate*e.HoursWorked)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{employees: make(map[uint64]Employee)}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if e == nil {
		return errors.New("employee is nil")
	}
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	ids := make([]uint64, 0, len(c.employees))
	for id := range c.employees {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		fmt.Println(c.employees[id].GetDetails())
	}
}

func Run() {
	fmt.Println("=== Company ===")
	c := NewCompany()
	if err := c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Aigerim", MonthlySalary: 450000}); err != nil {
		fmt.Println("Error:", err)
	}
	if err := c.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Daniyar", HourlyRate: 2500, HoursWorked: 60}); err != nil {
		fmt.Println("Error:", err)
	}
	if err := c.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Timur", HourlyRate: 2000, HoursWorked: 40}); err != nil {
		fmt.Println("Error:", err)
	}
	c.ListEmployees()
}
