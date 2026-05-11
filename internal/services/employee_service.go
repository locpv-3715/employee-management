package services

import (
	"employee-management/internal/models"
	"employee-management/internal/repositories"
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/google/uuid"
)

type EmployeeService interface {
	CreateEmployee(emp *models.Employee) error
	GetEmployees(page, limit int, name, position string) ([]models.Employee, int, error)
	UpdateEmployee(id string, emp *models.Employee) (*models.Employee, error)
	DeleteEmployee(id string) error
	GetEmployeesByDepartment(deptID string) ([]models.Employee, error)
	ExportEmployeesToCSV(filePath string) error
}

type employeeService struct {
	repo repositories.EmployeeRepository
}

func NewEmployeeService(repo repositories.EmployeeRepository) EmployeeService {
	return &employeeService{
		repo: repo,
	}
}

func (s *employeeService) CreateEmployee(emp *models.Employee) error {
	if emp.Name == "" || emp.Position == "" {
		return errors.New("name and position are required")
	}
	if emp.Salary < 0 {
		return errors.New("salary must not be negative")
	}

	emp.ID = uuid.New().String()
	return s.repo.Create(emp)
}

func (s *employeeService) GetEmployees(page, limit int, name, position string) ([]models.Employee, int, error) {
	var employees []models.Employee
	var err error

	if name != "" || position != "" {
		employees, err = s.repo.Search(name, position)
	} else {
		employees, err = s.repo.FindAll()
	}

	if err != nil {
		return nil, 0, err
	}

	total := len(employees)

	startIndex := (page - 1) * limit
	if startIndex >= total {
		return []models.Employee{}, total, nil
	}

	endIndex := startIndex + limit
	if endIndex > total {
		endIndex = total
	}

	return employees[startIndex:endIndex], total, nil
}

func (s *employeeService) UpdateEmployee(id string, emp *models.Employee) (*models.Employee, error) {
	if id == "" {
		return nil, errors.New("invalid employee ID")
	}
	return s.repo.Update(id, emp)
}

func (s *employeeService) DeleteEmployee(id string) error {
	if id == "" {
		return errors.New("invalid ID")
	}
	return s.repo.Delete(id)
}

func (s *employeeService) GetEmployeesByDepartment(deptID string) ([]models.Employee, error) {
	if deptID == "" {
		return nil, errors.New("invalid department ID")
	}
	return s.repo.FindByDepartmentID(deptID)
}

func (s *employeeService) ExportEmployeesToCSV(filePath string) error {
	employees, err := s.repo.FindAll()
	if err != nil {
		return err
	}

	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	writer.Write([]string{"ID", "Name", "Position", "Salary", "Department ID"})

	empChan := make(chan models.Employee, len(employees))
	csvChan := make(chan []string, len(employees))

	var wg sync.WaitGroup

	numWorkers := 3
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for emp := range empChan {
				record := []string{
					emp.ID,
					emp.Name,
					emp.Position,
					fmt.Sprintf("%.2f", emp.Salary),
					emp.DepartmentID,
				}
				csvChan <- record
			}
		}()
	}

	for _, emp := range employees {
		empChan <- emp
	}
	close(empChan)

	go func() {
		wg.Wait()
		close(csvChan)
	}()

	for record := range csvChan {
		writer.Write(record)
	}

	return nil
}
