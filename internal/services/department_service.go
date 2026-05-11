package services

import (
	"errors"

	"employee-management/internal/models"
	"employee-management/internal/repositories"

	"github.com/google/uuid"
)

type DepartmentService interface {
	CreateDepartment(dept *models.Department) error
	GetAllDepartments() ([]models.Department, error)
}

type departmentService struct {
	repo repositories.DepartmentRepository
}

func NewDepartmentService(repo repositories.DepartmentRepository) DepartmentService {
	return &departmentService{repo: repo}
}

func (s *departmentService) CreateDepartment(dept *models.Department) error {
	if dept.Name == "" {
		return errors.New("department name is required")
	}

	dept.ID = uuid.New().String()
	return s.repo.Create(dept)
}

func (s *departmentService) GetAllDepartments() ([]models.Department, error) {
	return s.repo.FindAll()
}
