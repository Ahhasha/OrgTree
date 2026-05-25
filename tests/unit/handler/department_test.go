package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"OrgTree/internal/domain"
	"OrgTree/internal/infrastructure/logger"
	"OrgTree/internal/transport/http/handler"
	"OrgTree/internal/usecase/department"
	"OrgTree/internal/usecase/department/mocks"
)

func mockTxDo(txMgr *mocks.TxManager) {
	txMgr.On("Do", mock.Anything, mock.Anything).
		Return(func(_ context.Context, fn func(*gorm.DB) error) error {
			return fn(nil)
		})
}

func TestCreateDepartmentHandler_Success(t *testing.T) {
	deptRepo := mocks.NewDepartmentRepository(t)
	empRepo := mocks.NewEmployeeRepository(t)
	txMgr := mocks.NewTxManager(t)
	mockTxDo(txMgr)

	log := logger.New("error", "text")
	svc := department.NewService(deptRepo, empRepo, txMgr, &gorm.DB{}, log)
	h := handler.NewDepartmentHandler(svc, log)

	deptRepo.On("IsNameUnique", mock.Anything, mock.Anything, "Backend", mock.Anything, uint(0)).
		Return(true, nil)
	deptRepo.On("Create", mock.Anything, mock.Anything, mock.AnythingOfType("*domain.Department")).
		Return(nil).
		Run(func(args mock.Arguments) {
			dept := args.Get(2).(*domain.Department)
			dept.ID = 1
		})

	body := `{"name":"Backend"}`
	req := httptest.NewRequest(http.MethodPost, "/departments/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.CreateDepartment(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp map[string]interface{}
	err := json.NewDecoder(w.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Equal(t, float64(1), resp["id"])
	assert.Equal(t, "Backend", resp["name"])
}

func TestCreateDepartmentHandler_EmptyName(t *testing.T) {
	deptRepo := mocks.NewDepartmentRepository(t)
	empRepo := mocks.NewEmployeeRepository(t)
	txMgr := mocks.NewTxManager(t)

	log := logger.New("error", "text")
	svc := department.NewService(deptRepo, empRepo, txMgr, &gorm.DB{}, log)
	h := handler.NewDepartmentHandler(svc, log)

	body := `{"name":"  "}`
	req := httptest.NewRequest(http.MethodPost, "/departments/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.CreateDepartment(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp map[string]string
	err := json.NewDecoder(w.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Contains(t, resp["error"], "empty")
}

func TestCreateDepartmentHandler_InvalidJSON(t *testing.T) {
	deptRepo := mocks.NewDepartmentRepository(t)
	empRepo := mocks.NewEmployeeRepository(t)
	txMgr := mocks.NewTxManager(t)

	log := logger.New("error", "text")
	svc := department.NewService(deptRepo, empRepo, txMgr, &gorm.DB{}, log)
	h := handler.NewDepartmentHandler(svc, log)

	req := httptest.NewRequest(http.MethodPost, "/departments/", strings.NewReader("{invalid}"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.CreateDepartment(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
