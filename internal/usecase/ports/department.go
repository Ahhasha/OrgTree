//go:generate mockery --name DepartmentRepository --dir=. --output=../department/mocks --outpkg=mocks
package ports

import (
	"context"

	"OrgTree/internal/domain"

	"gorm.io/gorm"
)

type DepartmentRepository interface {
	Create(ctx context.Context, tx *gorm.DB, dept *domain.Department) error
	GetByID(ctx context.Context, tx *gorm.DB, id uint) (*domain.Department, error)
	Update(ctx context.Context, tx *gorm.DB, dept *domain.Department) error
	Delete(ctx context.Context, tx *gorm.DB, id uint) error
	GetChildren(ctx context.Context, tx *gorm.DB, parentID uint) ([]*domain.Department, error)
	GetAllDescendants(ctx context.Context, tx *gorm.DB, rootID uint) ([]*domain.Department, error)
	IsNameUnique(ctx context.Context, tx *gorm.DB, name string, parentID *uint, excludeID uint) (bool, error)
	ReassignEmployees(ctx context.Context, tx *gorm.DB, fromDeptID, toDeptID uint) error
}
