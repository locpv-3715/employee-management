package repositories

import (
	"employee-management/internal/models"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
)

type EmployeeRepository interface {
	Create(emp *models.Employee) error
	FindAll() ([]models.Employee, error)
	Update(id string, updatedData *models.Employee) (*models.Employee, error)
	Delete(id string) error
	FindByDepartmentID(deptID string) ([]models.Employee, error)
	Search(name, position string) ([]models.Employee, error)
}

type fileEmployeeRepo struct {
	mu       sync.RWMutex
	filePath string
}

func NewFileEmployeeRepository(path string) EmployeeRepository {
	return &fileEmployeeRepo{
		filePath: path,
	}
}

func (r *fileEmployeeRepo) loadFromFile() ([]models.Employee, error) {
	file, err := os.Open(r.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []models.Employee{}, nil
		}
		return nil, err
	}
	defer file.Close()

	var employees []models.Employee
	if err := json.NewDecoder(file).Decode(&employees); err != nil {
		return nil, err
	}
	return employees, nil
}

func (r *fileEmployeeRepo) saveToFile(employees []models.Employee) error {
	file, err := os.OpenFile(r.filePath, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(employees)
}

func (r *fileEmployeeRepo) Create(emp *models.Employee) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	employees, err := r.loadFromFile()
	if err != nil {
		return err
	}

	employees = append(employees, *emp)
	return r.saveToFile(employees)
}

func (r *fileEmployeeRepo) FindAll() ([]models.Employee, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.loadFromFile()
}

func (r *fileEmployeeRepo) Update(id string, updatedData *models.Employee) (*models.Employee, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	employees, err := r.loadFromFile()
	if err != nil {
		return nil, err
	}

	found := false
	var updatedEmployee *models.Employee

	for i, emp := range employees {
		if emp.ID == id {
			if updatedData.Name != "" {
				employees[i].Name = updatedData.Name
			}
			if updatedData.Position != "" {
				employees[i].Position = updatedData.Position
			}
			if updatedData.Salary > 0 {
				employees[i].Salary = updatedData.Salary
			}
			if updatedData.DepartmentID != "" {
				employees[i].DepartmentID = updatedData.DepartmentID
			}

			updatedEmployee = &employees[i]
			found = true
			break
		}
	}

	if !found {
		return nil, errors.New("employee not found")
	}

	if err := r.saveToFile(employees); err != nil {
		return nil, err
	}

	return updatedEmployee, nil
}

func (r *fileEmployeeRepo) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	employees, err := r.loadFromFile()
	if err != nil {
		return err
	}

	found := false
	newEmployees := []models.Employee{}

	for _, emp := range employees {
		if emp.ID == id {
			found = true
			continue
		}
		newEmployees = append(newEmployees, emp)
	}

	if !found {
		return errors.New("employee not found")
	}

	return r.saveToFile(newEmployees)
}

func (r *fileEmployeeRepo) FindByDepartmentID(deptID string) ([]models.Employee, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	employees, err := r.loadFromFile()
	if err != nil {
		return nil, err
	}

	var result []models.Employee
	for _, emp := range employees {
		if emp.DepartmentID == deptID {
			result = append(result, emp)
		}
	}

	if result == nil {
		result = []models.Employee{}
	}

	return result, nil
}

func (r *fileEmployeeRepo) Search(name, position string) ([]models.Employee, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	employees, err := r.loadFromFile()
	if err != nil {
		return nil, err
	}

	var result []models.Employee
	searchName := strings.ToLower(name)
	searchPos := strings.ToLower(position)

	for _, emp := range employees {
		matchName := true
		matchPos := true

		if searchName != "" {
			matchName = strings.Contains(strings.ToLower(emp.Name), searchName)
		}
		if searchPos != "" {
			matchPos = strings.Contains(strings.ToLower(emp.Position), searchPos)
		}

		if matchName && matchPos {
			result = append(result, emp)
		}
	}

	if result == nil {
		result = []models.Employee{}
	}
	return result, nil
}
