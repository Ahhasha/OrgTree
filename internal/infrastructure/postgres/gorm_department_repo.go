package postgres

import (
	"OrgTree/internal/domain"
	"OrgTree/internal/usecase/ports"
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

type GormDepartmentRepository struct{}

func NewGormDepartmentRepository() ports.DepartmentRepository {
	return &GormDepartmentRepository{}
}

func (r *GormDepartmentRepository) Create(ctx context.Context, db *gorm.DB, dept *domain.Department) error {
	const op = "GormDepartmentRepository.Create"

	if err := db.WithContext(ctx).Create(dept).Error; err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *GormDepartmentRepository) GetByID(ctx context.Context, db *gorm.DB, id uint) (*domain.Department, error) {
	const op = "GormDepartmentRepository.GetByID"

	var dept domain.Department

	err := db.WithContext(ctx).First(&dept, id).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("%s: %w", op, domain.ErrDepartmentNotFound)
	}

	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &dept, nil
}

func (r *GormDepartmentRepository) Update(ctx context.Context, db *gorm.DB, dept *domain.Department) error {
	const op = "GormDepartmentRepository.Update"

	result := db.WithContext(ctx).Save(dept)

	if result.Error != nil {
		return fmt.Errorf("%s: %w", op, result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("%s: %w", op, domain.ErrDepartmentNotFound)
	}

	return nil
}

func (r *GormDepartmentRepository) Delete(ctx context.Context, db *gorm.DB, id uint) error {
	const op = "GormDepartmentRepository.Delete"

	result := db.WithContext(ctx).Delete(&domain.Department{}, id)

	if result.Error != nil {
		return fmt.Errorf("%s: %w", op, result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("%s: %w", op, domain.ErrDepartmentNotFound)
	}

	return nil
}

func (r *GormDepartmentRepository) GetChildren(ctx context.Context, db *gorm.DB, parentID uint) ([]*domain.Department, error) {
	const op = "GormDepartmentRepository.GetChildren"

	var children []*domain.Department

	err := db.WithContext(ctx).Where("parent_id = ?", parentID).Order("name ASC").Find(&children).Error

	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return children, nil
}

func (r *GormDepartmentRepository) GetAllDescendants(ctx context.Context, db *gorm.DB, rootID uint) ([]*domain.Department, error) {
	const op = "GormDepartmentRepository.GetAllDescendants"

	var descendants []*domain.Department
	query := `
		WITH RECURSIVE dept_tree AS (
			SELECT id, name, parent_id, created_at
			FROM departments
			WHERE id = ?
			UNION ALL
			SELECT d.id, d.name, d.parent_id, d.created_at
			FROM departments d
			INNER JOIN dept_tree dt ON d.parent_id = dt.id
		)
		SELECT id, name, parent_id, created_at FROM dept_tree WHERE id != ?
	`

	err := db.WithContext(ctx).Raw(query, rootID, rootID).Scan(&descendants).Error

	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return descendants, nil
}

func (r *GormDepartmentRepository) IsNameUnique(ctx context.Context, db *gorm.DB, name string, parentID *uint, excludeID uint) (bool, error) {
	const op = "GormDepartmentRepository.IsNameUnique"

	var count int64

	query := db.WithContext(ctx).Model(&domain.Department{}).Where("name = ?", name)

	if parentID != nil {
		query = query.Where("parent_id = ?", parentID)
	} else {
		query = query.Where("parent_id IS NULL")
	}

	if excludeID != 0 {
		query = query.Where("id != ?", excludeID)
	}

	err := query.Count(&count).Error

	if err != nil {
		return false, fmt.Errorf("%s: %w", op, err)
	}

	return count == 0, nil
}

func (r *GormDepartmentRepository) ReassignEmployees(ctx context.Context, db *gorm.DB, fromDeptID, toDeptID uint) error {
	const op = "GormDepartmentRepository.ReassignEmployees"

	err := db.WithContext(ctx).Model(&domain.Employee{}).Where("department_id = ?", fromDeptID).Update("department_id", toDeptID).Error

	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
