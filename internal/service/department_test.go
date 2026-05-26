package service

import (
	"context"
	"go_api_test/internal/model"
	"strings"
	"testing"
)

type mockDepartmentRepo struct{}

func (m *mockDepartmentRepo) Create(ctx context.Context, dept *model.Department) error { return nil }
func (m *mockDepartmentRepo) GetByID(ctx context.Context, id uint) (*model.Department, error) {
	return nil, nil
}
func (m *mockDepartmentRepo) GetTree(ctx context.Context, id uint, maxDepth int, includeEmployees bool) (*model.Department, error) {
	return nil, nil
}
func (m *mockDepartmentRepo) Update(ctx context.Context, dept *model.Department) error { return nil }
func (m *mockDepartmentRepo) DeleteCascade(ctx context.Context, id uint) error         { return nil }
func (m *mockDepartmentRepo) DeleteAndReassign(ctx context.Context, id uint, reassignToID uint) error {
	return nil
}

func TestDepartmentService_Create_Validation(t *testing.T) {
	mockRepo := &mockDepartmentRepo{}
	svc := NewDepartmentService(mockRepo)
	ctx := context.Background()

	_, err := svc.Create(ctx, "   ", nil)
	if err != ErrInvalidName {
		t.Errorf("expected ErrInvalidName, got %v", err)
	}

	longName := strings.Repeat("A", 201)
	_, err = svc.Create(ctx, longName, nil)
	if err != ErrInvalidName {
		t.Errorf("expected ErrInvalidName, got %v", err)
	}

	dept, err := svc.Create(ctx, "  Valid Name  ", nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if dept.Name != "Valid Name" {
		t.Errorf("expected name to be trimmed, got %q", dept.Name)
	}
}
