package department_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"OrgTree/internal/domain"
	"OrgTree/internal/infrastructure/logger"
	"OrgTree/internal/usecase/department"
	"OrgTree/internal/usecase/department/mocks"
)

func mockTxDo(txMgr *mocks.TxManager) {
	txMgr.On("Do", mock.Anything, mock.Anything).
		Return(func(_ context.Context, fn func(*gorm.DB) error) error {
			return fn(nil)
		})
}

func TestService_Create_Success(t *testing.T) {
	deptRepo := mocks.NewDepartmentRepository(t)
	empRepo := mocks.NewEmployeeRepository(t)
	txMgr := mocks.NewTxManager(t)
	mockTxDo(txMgr)

	log := logger.New("error", "text")
	svc := department.NewService(deptRepo, empRepo, txMgr, &gorm.DB{}, log)

	deptRepo.On("IsNameUnique", mock.Anything, mock.Anything, "Backend", mock.Anything, uint(0)).
		Return(true, nil)

	deptRepo.On("Create", mock.Anything, mock.Anything, mock.AnythingOfType("*domain.Department")).
		Return(nil).
		Run(func(args mock.Arguments) {
			dept := args.Get(2).(*domain.Department)
			dept.ID = 1
		})

	created, err := svc.Create(context.Background(), "Backend", nil)

	require.NoError(t, err)
	require.NotNil(t, created)
	assert.Equal(t, uint(1), created.ID)
	assert.Equal(t, "Backend", created.Name)
	assert.Nil(t, created.ParentID)
}

func TestService_Create_EmptyName(t *testing.T) {
	deptRepo := mocks.NewDepartmentRepository(t)
	empRepo := mocks.NewEmployeeRepository(t)
	txMgr := mocks.NewTxManager(t)
	mockTxDo(txMgr)

	log := logger.New("error", "text")
	svc := department.NewService(deptRepo, empRepo, txMgr, &gorm.DB{}, log)

	created, err := svc.Create(context.Background(), "  ", nil)

	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrEmptyName)
	assert.Nil(t, created)
}

func TestService_Create_NameNotUnique(t *testing.T) {
	deptRepo := mocks.NewDepartmentRepository(t)
	empRepo := mocks.NewEmployeeRepository(t)
	txMgr := mocks.NewTxManager(t)
	mockTxDo(txMgr)

	log := logger.New("error", "text")
	svc := department.NewService(deptRepo, empRepo, txMgr, &gorm.DB{}, log)

	deptRepo.On("IsNameUnique", mock.Anything, mock.Anything, "Backend", mock.Anything, uint(0)).
		Return(false, nil)

	created, err := svc.Create(context.Background(), "Backend", nil)

	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrNameNotUnique)
	assert.Nil(t, created)
}

func TestService_Create_ParentNotFound(t *testing.T) {
	deptRepo := mocks.NewDepartmentRepository(t)
	empRepo := mocks.NewEmployeeRepository(t)
	txMgr := mocks.NewTxManager(t)
	mockTxDo(txMgr)

	log := logger.New("error", "text")
	svc := department.NewService(deptRepo, empRepo, txMgr, &gorm.DB{}, log)

	parentID := uint(999)

	deptRepo.On("IsNameUnique", mock.Anything, mock.Anything, "Backend", &parentID, uint(0)).
		Return(true, nil)

	deptRepo.On("GetByID", mock.Anything, mock.Anything, parentID).
		Return(nil, domain.ErrDepartmentNotFound)

	created, err := svc.Create(context.Background(), "Backend", &parentID)

	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrDepartmentNotFound)
	assert.Nil(t, created)
}

func TestService_GetByID_InvalidDepth(t *testing.T) {
	deptRepo := mocks.NewDepartmentRepository(t)
	empRepo := mocks.NewEmployeeRepository(t)
	txMgr := mocks.NewTxManager(t)

	log := logger.New("error", "text")
	svc := department.NewService(deptRepo, empRepo, txMgr, &gorm.DB{}, log)

	dept, err := svc.GetByID(context.Background(), 1, 10, false)

	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrInvalidDepth)
	assert.Nil(t, dept)
}

func TestService_Update_SelfParent(t *testing.T) {
	deptRepo := mocks.NewDepartmentRepository(t)
	empRepo := mocks.NewEmployeeRepository(t)
	txMgr := mocks.NewTxManager(t)
	mockTxDo(txMgr)

	log := logger.New("error", "text")
	svc := department.NewService(deptRepo, empRepo, txMgr, &gorm.DB{}, log)

	deptRepo.On("GetByID", mock.Anything, mock.Anything, uint(1)).
		Return(&domain.Department{ID: 1}, nil)

	parentID := uint(1)
	updated, err := svc.Update(context.Background(), 1, nil, &parentID, false)

	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrCycleDetected)
	assert.Nil(t, updated)
}
