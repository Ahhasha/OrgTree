package postgres

import (
	"OrgTree/internal/domain"
	"OrgTree/internal/usecase/ports"
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

type GormEmployeeRepository struct{}

func NewGormEmployeeRepository() ports.EmployeeRepository {
	return &GormEmployeeRepository{}
}

func (r *GormEmployeeRepository) Create(ctx context.Context, db *gorm.DB, emp *domain.Employee) error {
	const op = "GormEmployeeRepository.Create"

	if err := db.WithContext(ctx).Create(emp).Error; err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *GormEmployeeRepository) GetByID(ctx context.Context, db *gorm.DB, id uint) (*domain.Employee, error) {
	const op = "GormEmployeeRepository.GetByID"

	var emp domain.Employee

	err := db.WithContext(ctx).First(&emp, id).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("%s: %w", op, domain.ErrEmployeeNotFound)
	}

	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &emp, nil
}

func (r *GormEmployeeRepository) GetByDepartmentID(ctx context.Context, db *gorm.DB, deptID uint) ([]*domain.Employee, error) {
	const op = "GormEmployeeRepository.GetByDepartmentID"

	var employees []*domain.Employee

	err := db.WithContext(ctx).Where("department_id = ?", deptID).Order("created_at ASC, full_name ASC").Find(&employees).Error

	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return employees, nil
}

func (r *GormEmployeeRepository) Update(ctx context.Context, db *gorm.DB, emp *domain.Employee) error {
	const op = "GormEmployeeRepository.Update"

	result := db.WithContext(ctx).Save(emp)

	if result.Error != nil {
		return fmt.Errorf("%s: %w", op, result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("%s: %w", op, domain.ErrEmployeeNotFound)
	}

	return nil
}

func (r *GormEmployeeRepository) Delete(ctx context.Context, db *gorm.DB, id uint) error {
	const op = "GormEmployeeRepository.Delete"

	result := db.WithContext(ctx).Delete(&domain.Employee{}, id)

	if result.Error != nil {
		return fmt.Errorf("%s: %w", op, result.Error)
	}

	return nil
}

func (r *GormEmployeeRepository) DeleteByDepartmentID(ctx context.Context, db *gorm.DB, deptID uint) error {
	const op = "GormEmployeeRepository.DeleteByDepartmentID"

	err := db.WithContext(ctx).Where("department_id = ?", deptID).Delete(&domain.Employee{}).Error

	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *GormEmployeeRepository) UpdateDepartmentID(ctx context.Context, db *gorm.DB, empID, newDeptID uint) error {
	const op = "GormEmployeeRepository.UpdateDepartmentID"

	err := db.WithContext(ctx).Model(&domain.Employee{}).Where("id = ?", empID).Update("department_id", newDeptID).Error

	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
