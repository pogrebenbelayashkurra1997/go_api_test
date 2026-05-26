package service

import (
	"context"
	"errors"
	"go_api_test/internal/model"
	"go_api_test/internal/repository"
	"strings"

	"gorm.io/gorm"
)

var (
	ErrInvalidName   = errors.New("department name must be between 1 and 200 characters")
	ErrCycleDetected = errors.New("cannot move department inside itself or its children")
	ErrNotFound      = errors.New("department not found")
)

type DepartmentService interface {
	Create(ctx context.Context, name string, parentID *uint) (*model.Department, error)
	GetByID(ctx context.Context, id uint, depth int, includeEmployees bool) (*model.Department, error)
	Update(ctx context.Context, id uint, name *string, parentID *uint) (*model.Department, error)
	Delete(ctx context.Context, id uint, mode string, reassignToID *uint) error
}

type departmentService struct {
	repo repository.DepartmentRepository
}

func NewDepartmentService(repo repository.DepartmentRepository) DepartmentService {
	return &departmentService{repo: repo}
}

func (s *departmentService) Create(ctx context.Context, name string, parentID *uint) (*model.Department, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 200 {
		return nil, ErrInvalidName
	}

	dept := &model.Department{
		Name:     name,
		ParentID: parentID,
	}

	if err := s.repo.Create(ctx, dept); err != nil {
		return nil, err
	}
	return dept, nil
}

func (s *departmentService) GetByID(ctx context.Context, id uint, depth int, includeEmployees bool) (*model.Department, error) {
	if depth < 1 {
		depth = 1
	}
	if depth > 5 {
		depth = 5
	}

	dept, err := s.repo.GetTree(ctx, id, depth, includeEmployees)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return dept, nil
}

func (s *departmentService) Update(ctx context.Context, id uint, name *string, parentID *uint) (*model.Department, error) {
	dept, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if name != nil {
		trimmed := strings.TrimSpace(*name)
		if trimmed == "" || len(trimmed) > 200 {
			return nil, ErrInvalidName
		}
		dept.Name = trimmed
	}

	if parentID != nil {
		if *parentID == id {
			return nil, ErrCycleDetected
		}

		isCycle, err := s.hasCycle(ctx, *parentID, id)
		if err != nil {
			return nil, err
		}
		if isCycle {
			return nil, ErrCycleDetected
		}

		dept.ParentID = parentID
	}

	if err := s.repo.Update(ctx, dept); err != nil {
		return nil, err
	}
	return dept, nil
}

func (s *departmentService) Delete(ctx context.Context, id uint, mode string, reassignToID *uint) error {
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return ErrNotFound
	}

	if mode == "reassign" {
		if reassignToID == nil {
			return errors.New("reassign_to_department_id is required for reassign mode")
		}
		return s.repo.DeleteAndReassign(ctx, id, *reassignToID)
	}

	return s.repo.DeleteCascade(ctx, id)
}

func (s *departmentService) hasCycle(ctx context.Context, targetParentID, currentID uint) (bool, error) {
	currParentID := &targetParentID

	for currParentID != nil {
		if *currParentID == currentID {
			return true, nil
		}
		parent, err := s.repo.GetByID(ctx, *currParentID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return false, nil
			}
			return false, err
		}
		currParentID = parent.ParentID
	}
	return false, nil
}
