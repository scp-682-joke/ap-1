package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID     uint64
	Name   string
	Role   string
	Salary float64
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	Role        string
	HourlyRate  float64
	HoursWorked float64
}

type Company struct {
	Name      string
	Employees map[uint64]Employee
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-Time Employee: ID=%d, Name=%s, Role=%s, Salary=%.2f", e.ID, e.Name, e.Role, e.Salary)
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-Time Employee: ID=%d, Name=%s, Role=%s, HourlyRate=%.2f, HoursWorked=%.2f", e.ID, e.Name, e.Role, e.HourlyRate, e.HoursWorked)
}

func NewCompany(name string) *Company {
	return &Company{
		Name:      name,
		Employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.Employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.Employees[id] = e
	return nil
}

func (c *Company) ListEmployees() []string {
	details := []string{}
	for _, e := range c.Employees {
		details = append(details, e.GetDetails())
	}
	return details
}
