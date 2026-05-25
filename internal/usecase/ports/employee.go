//go:generate mockery --name EmployeeRepository --dir=. --output=../department/mocks --outpkg=mocks
package ports

import (
	"context"

	"OrgTree/internal/domain"

	"gorm.io/gorm"
)

type EmployeeRepository interface {
	Create(ctx context.Context, tx *gorm.DB, emp *domain.Employee) error
	GetByID(ctx context.Context, tx *gorm.DB, id uint) (*domain.Employee, error)
	GetByDepartmentID(ctx context.Context, tx *gorm.DB, deptID uint) ([]*domain.Employee, error)
	Update(ctx context.Context, tx *gorm.DB, emp *domain.Employee) error
	Delete(ctx context.Context, tx *gorm.DB, id uint) error
	DeleteByDepartmentID(ctx context.Context, tx *gorm.DB, deptID uint) error
	UpdateDepartmentID(ctx context.Context, tx *gorm.DB, empID, newDeptID uint) error
}
