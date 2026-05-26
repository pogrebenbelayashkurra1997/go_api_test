package service

import (
	"context"
	"errors"
	"go_api_test/internal/model"
	"go_api_test/internal/repository"
	"strings"
	"time"

	"gorm.io/gorm"
)

var (
	ErrInvalidEmployeeData = errors.New("full_name and position must be between 1 and 200 characters")
)

type EmployeeService interface {
	Create(ctx context.Context, deptID uint, fullName, position string, hiredAt *time.Time) (*model.Employee, error)
}

type employeeService struct {
	empRepo  repository.EmployeeRepository
	deptRepo repository.DepartmentRepository
}

func NewEmployeeService(empRepo repository.EmployeeRepository, deptRepo repository.DepartmentRepository) EmployeeService {
	return &employeeService{empRepo: empRepo, deptRepo: deptRepo}
}

func (s *employeeService) Create(ctx context.Context, deptID uint, fullName, position string, hiredAt *time.Time) (*model.Employee, error) {
	_, err := s.deptRepo.GetByID(ctx, deptID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	fullName = strings.TrimSpace(fullName)
	position = strings.TrimSpace(position)

	if fullName == "" || len(fullName) > 200 || position == "" || len(position) > 200 {
		return nil, ErrInvalidEmployeeData
	}

	emp := &model.Employee{
		DepartmentID: deptID,
		FullName:     fullName,
		Position:     position,
		HiredAt:      hiredAt,
	}

	if err := s.empRepo.Create(ctx, emp); err != nil {
		return nil, err
	}
	return emp, nil
}
