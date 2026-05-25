package department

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

const (
	ModeCascade  = "cascade"
	ModeReassign = "reassign"
)

type Service struct {
	repo    ports.DepartmentRepository
	empRepo ports.EmployeeRepository
	txMgr   usecase.TxManager
	db      *gorm.DB
	log     *logger.Logger
}

func NewService(repo ports.DepartmentRepository, empRepo ports.EmployeeRepository, txMgr usecase.TxManager, db *gorm.DB, log *logger.Logger) *Service {
	return &Service{
		repo:    repo,
		empRepo: empRepo,
		txMgr:   txMgr,
		db:      db,
		log:     log,
	}
}

func (s *Service) Create(ctx context.Context, name string, parentID *uint) (*domain.Department, error) {
	const op = "DepartmentService.Create"
	log := s.log.WithOp(op)

	var result *domain.Department

	err := s.txMgr.Do(ctx, func(tx *gorm.DB) error {
		dept := &domain.Department{
			Name:      name,
			ParentID:  parentID,
			CreatedAt: time.Now().UTC(),
		}
		if err := dept.Validate(); err != nil {
			return fmt.Errorf("validate: %w", err)
		}
		unique, err := s.repo.IsNameUnique(ctx, tx, name, parentID, 0)
		if err != nil {
			return fmt.Errorf("check uniqueness: %w", err)
		}
		if !unique {
			return domain.ErrNameNotUnique
		}
		if parentID != nil {
			if _, err := s.repo.GetByID(ctx, tx, *parentID); err != nil {
				return fmt.Errorf("%w: %w", domain.ErrDepartmentNotFound, err)
			}
		}
		if err := s.repo.Create(ctx, tx, dept); err != nil {
			return fmt.Errorf("create: %w", err)
		}
		result = dept
		return nil
	})

	if err != nil {
		log.Error("create failed", "error", err)
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	log.Info("department created", "id", result.ID)
	return result, nil
}

func (s *Service) GetByID(ctx context.Context, id uint, depth int, includeEmployees bool) (*domain.Department, error) {
	const op = "DepartmentService.GetByID"
	log := s.log.WithOp(op)

	if depth < domain.MinDepth {
		depth = domain.MinDepth
	}

	if depth > domain.MaxDepth {
		return nil, fmt.Errorf("%s: %w", op, domain.ErrInvalidDepth)
	}

	dept, err := s.repo.GetByID(ctx, s.db, id)

	if err != nil {
		log.Error("get department failed", "id", id, "error", err)
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if includeEmployees {
		employees, err := s.empRepo.GetByDepartmentID(ctx, s.db, id)
		if err != nil {
			log.Error("get employees failed", "error", err)
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		dept.Employees = employees
	}

	if depth > 1 {
		children, err := s.getChildrenTree(ctx, id, depth-1, includeEmployees)
		if err != nil {
			log.Error("get children tree failed", "error", err)
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		dept.Children = children
	}
	return dept, nil
}

func (s *Service) getChildrenTree(ctx context.Context, parentID uint, remainingDepth int, includeEmployees bool) ([]*domain.Department, error) {
	if remainingDepth <= 0 {
		return []*domain.Department{}, nil
	}

	children, err := s.repo.GetChildren(ctx, s.db, parentID)
	if err != nil {
		return nil, fmt.Errorf("get children: %w", err)
	}

	for _, child := range children {
		if includeEmployees {
			emps, err := s.empRepo.GetByDepartmentID(ctx, s.db, child.ID)
			if err != nil {
				return nil, fmt.Errorf("get employees for child %d: %w", child.ID, err)
			}
			child.Employees = emps
		}
		grand, err := s.getChildrenTree(ctx, child.ID, remainingDepth-1, includeEmployees)
		if err != nil {
			return nil, fmt.Errorf("get children tree for child %d: %w", child.ID, err)
		}
		child.Children = grand
	}
	return children, nil
}

func (s *Service) Update(ctx context.Context, id uint, newName *string, newParentID *uint, setParentNull bool) (*domain.Department, error) {
	const op = "DepartmentService.Update"
	log := s.log.WithOp(op)

	var dept *domain.Department
	err := s.txMgr.Do(ctx, func(tx *gorm.DB) error {
		var err error
		dept, err = s.repo.GetByID(ctx, tx, id)
		if err != nil {
			return fmt.Errorf("get department: %w", err)
		}

		if newName != nil && *newName != "" {
			dept.Name = *newName
			if err := dept.Validate(); err != nil {
				return fmt.Errorf("validate name: %w", err)
			}
			parentForCheck := dept.ParentID
			if newParentID != nil {
				parentForCheck = newParentID
			}
			unique, err := s.repo.IsNameUnique(ctx, tx, dept.Name, parentForCheck, dept.ID)
			if err != nil {
				return fmt.Errorf("check uniqueness: %w", err)
			}
			if !unique {
				return domain.ErrNameNotUnique
			}
		}

		if newParentID != nil {
			if *newParentID == dept.ID {
				return domain.ErrCycleDetected
			}
			descendants, err := s.repo.GetAllDescendants(ctx, tx, dept.ID)
			if err != nil {
				return fmt.Errorf("get descendants: %w", err)
			}
			for _, d := range descendants {
				if d.ID == *newParentID {
					return domain.ErrCycleDetected
				}
			}
			dept.ParentID = newParentID
		} else if setParentNull {
			dept.ParentID = nil
		}

		if err := s.repo.Update(ctx, tx, dept); err != nil {
			return fmt.Errorf("update: %w", err)
		}
		return nil
	})
	if err != nil {
		log.Error("update failed", "error", err)
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return dept, nil
}

func (s *Service) Delete(ctx context.Context, id uint, mode string, reassignTo *uint) error {
	const op = "DepartmentService.Delete"

	switch mode {
	case ModeCascade:
		err := s.txMgr.Do(ctx, func(tx *gorm.DB) error {
			if err := s.repo.Delete(ctx, tx, id); err != nil {
				return fmt.Errorf("cascade delete: %w", err)
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		return nil

	case ModeReassign:
		if reassignTo == nil {
			return fmt.Errorf("%s: reassign_to_department_id is required", op)
		}
		err := s.txMgr.Do(ctx, func(tx *gorm.DB) error {
			if _, err := s.repo.GetByID(ctx, tx, *reassignTo); err != nil {
				return fmt.Errorf("%w: %w", domain.ErrDepartmentNotFound, err)
			}

			children, err := s.repo.GetChildren(ctx, tx, id)
			if err != nil {
				return fmt.Errorf("get children: %w", err)
			}
			if len(children) > 0 {
				return fmt.Errorf("%s: cannot reassign department with children, please handle them first", op)
			}

			if err := s.repo.ReassignEmployees(ctx, tx, id, *reassignTo); err != nil {
				return fmt.Errorf("reassign employees: %w", err)
			}

			if err := s.repo.Delete(ctx, tx, id); err != nil {
				return fmt.Errorf("delete after reassign: %w", err)
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		return nil

	default:
		return fmt.Errorf("%s: invalid mode '%s'", op, mode)
	}
}
