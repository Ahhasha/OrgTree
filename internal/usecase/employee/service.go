package employee

import (
	"OrgTree/internal/domain"
	"OrgTree/internal/infrastructure/logger"
	"OrgTree/internal/usecase"
	"OrgTree/internal/usecase/ports"
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type Service struct {
	repo     ports.EmployeeRepository
	deptRepo ports.DepartmentRepository
	txMgr    usecase.TxManager
	db       *gorm.DB
	log      *logger.Logger
}

func NewService(repo ports.EmployeeRepository, deptRepo ports.DepartmentRepository, txMgr usecase.TxManager, db *gorm.DB, log *logger.Logger) *Service {
	return &Service{
		repo:     repo,
		deptRepo: deptRepo,
		txMgr:    txMgr,
		db:       db,
		log:      log,
	}
}

func (s *Service) Create(ctx context.Context, deptID uint, fullName, position string, hiredAt *time.Time) (*domain.Employee, error) {
	const op = "EmployeeService.Create"
	log := s.log.WithOp(op)

	var result *domain.Employee
	err := s.txMgr.Do(ctx, func(tx *gorm.DB) error {
		if _, err := s.deptRepo.GetByID(ctx, tx, deptID); err != nil {
			return fmt.Errorf("%w: %w", domain.ErrDepartmentNotFound, err)
		}
		emp := &domain.Employee{
			DepartmentID: deptID,
			FullName:     fullName,
			Position:     position,
			HiredAt:      hiredAt,
			CreatedAt:    time.Now().UTC(),
		}
		if err := emp.Validate(); err != nil {
			return fmt.Errorf("validate: %w", err)
		}
		if err := s.repo.Create(ctx, tx, emp); err != nil {
			return fmt.Errorf("create: %w", err)
		}
		result = emp
		return nil
	})
	if err != nil {
		log.Error("create failed", "error", err)
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	log.Info("employee created", "id", result.ID)
	return result, nil
}
