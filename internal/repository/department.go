package repository

import (
	"context"
	"go_api_test/internal/model"

	"gorm.io/gorm"
)

type DepartmentRepository interface {
	Create(ctx context.Context, dept *model.Department) error
	GetByID(ctx context.Context, id uint) (*model.Department, error)
	GetTree(ctx context.Context, id uint, maxDepth int, includeEmployees bool) (*model.Department, error)
	Update(ctx context.Context, dept *model.Department) error
	DeleteCascade(ctx context.Context, id uint) error
	DeleteAndReassign(ctx context.Context, id uint, reassignToID uint) error
}

type departmentRepo struct {
	db *gorm.DB
}

func NewDepartmentRepository(db *gorm.DB) DepartmentRepository {
	return &departmentRepo{db: db}
}

func (r *departmentRepo) Create(ctx context.Context, dept *model.Department) error {
	return r.db.WithContext(ctx).Create(dept).Error
}

func (r *departmentRepo) GetByID(ctx context.Context, id uint) (*model.Department, error) {
	var dept model.Department
	err := r.db.WithContext(ctx).First(&dept, id).Error
	if err != nil {
		return nil, err
	}
	return &dept, nil
}

func (r *departmentRepo) Update(ctx context.Context, dept *model.Department) error {
	return r.db.WithContext(ctx).Save(dept).Error
}

func (r *departmentRepo) DeleteCascade(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.Department{}, id).Error
}

func (r *departmentRepo) GetTree(ctx context.Context, id uint, maxDepth int, includeEmployees bool) (*model.Department, error) {
	var dept model.Department

	db := r.db.WithContext(ctx)
	if includeEmployees {
		db = db.Preload("Employees", func(db *gorm.DB) *gorm.DB {
			return db.Order("full_name ASC")
		})
	}

	if err := db.First(&dept, id).Error; err != nil {
		return nil, err
	}

	if maxDepth > 1 {
		var children []model.Department
		if err := r.db.WithContext(ctx).Where("parent_id = ?", id).Find(&children).Error; err == nil {
			for _, child := range children {
				childTree, err := r.GetTree(ctx, child.ID, maxDepth-1, includeEmployees)
				if err == nil && childTree != nil {
					dept.Children = append(dept.Children, *childTree)
				}
			}
		}
	}

	return &dept, nil
}

func (r *departmentRepo) DeleteAndReassign(ctx context.Context, id uint, reassignToID uint) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Model(&model.Employee{}).Where("department_id = ?", id).Update("department_id", reassignToID).Error
		if err != nil {
			return err
		}
		err = tx.Model(&model.Department{}).Where("parent_id = ?", id).Update("parent_id", reassignToID).Error
		if err != nil {
			return err
		}
		return tx.Delete(&model.Department{}, id).Error
	})
}
