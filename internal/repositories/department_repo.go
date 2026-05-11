package repositories

import (
	"encoding/json"
	"os"
	"sync"

	"employee-management/internal/models"
)

type DepartmentRepository interface {
	Create(dept *models.Department) error
	FindAll() ([]models.Department, error)
}

type fileDepartmentRepo struct {
	mu       sync.RWMutex
	filePath string
}

func NewFileDepartmentRepository(path string) DepartmentRepository {
	return &fileDepartmentRepo{filePath: path}
}

func (r *fileDepartmentRepo) loadFromFile() ([]models.Department, error) {
	file, err := os.Open(r.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []models.Department{}, nil
		}
		return nil, err
	}
	defer file.Close()

	var departments []models.Department
	if err := json.NewDecoder(file).Decode(&departments); err != nil {
		return nil, err
	}
	return departments, nil
}

func (r *fileDepartmentRepo) saveToFile(departments []models.Department) error {
	file, err := os.OpenFile(r.filePath, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(departments)
}

func (r *fileDepartmentRepo) Create(dept *models.Department) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	departments, err := r.loadFromFile()
	if err != nil {
		return err
	}

	departments = append(departments, *dept)
	return r.saveToFile(departments)
}

func (r *fileDepartmentRepo) FindAll() ([]models.Department, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.loadFromFile()
}
