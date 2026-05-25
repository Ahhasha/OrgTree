//go:build integration

package postgres_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	gormpg "gorm.io/driver/postgres"
	"gorm.io/gorm"

	"OrgTree/internal/domain"
	"OrgTree/internal/infrastructure/postgres"
)

func runMigration(t *testing.T, db *gorm.DB, path string) {
	t.Helper()

	data, err := os.ReadFile(path)
	require.NoError(t, err)

	content := string(data)
	upIdx := strings.Index(content, "-- +goose Up")
	downIdx := strings.Index(content, "-- +goose Down")

	if upIdx >= 0 {
		start := upIdx + len("-- +goose Up\n")
		if downIdx > upIdx {
			content = content[start:downIdx]
		} else {
			content = content[start:]
		}
	}

	content = strings.TrimSpace(content)
	if content != "" {
		require.NoError(t, db.Exec(content).Error)
	}
}

func setupIntegrationDB(t *testing.T) *gorm.DB {
	t.Helper()

	ctx := context.Background()

	pgContainer, err := tcpostgres.RunContainer(ctx,
		tcpostgres.WithDatabase("testdb"),
		tcpostgres.WithUsername("testuser"),
		tcpostgres.WithPassword("testpass"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		require.NoError(t, pgContainer.Terminate(ctx))
	})

	dsn, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	db, err := gorm.Open(gormpg.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)

	migrationPath := filepath.Join("..", "..", "..", "migrations", "20260524123721_create_departments_table.sql")
	runMigration(t, db, migrationPath)

	migrationPath2 := filepath.Join("..", "..", "..", "migrations", "20260524123723_create_employees_table.sql")
	runMigration(t, db, migrationPath2)

	return db
}

func TestDepartmentRepo_Integration_CreateAndGetByID(t *testing.T) {
	db := setupIntegrationDB(t)
	repo := &postgres.GormDepartmentRepository{}

	dept := &domain.Department{Name: "IT", CreatedAt: time.Now().UTC()}
	err := repo.Create(context.Background(), db, dept)
	require.NoError(t, err)
	assert.NotZero(t, dept.ID)

	found, err := repo.GetByID(context.Background(), db, dept.ID)
	require.NoError(t, err)
	assert.Equal(t, "IT", found.Name)
	assert.Nil(t, found.ParentID)
}

func TestDepartmentRepo_Integration_NameUnique(t *testing.T) {
	db := setupIntegrationDB(t)
	repo := &postgres.GormDepartmentRepository{}

	dept := &domain.Department{Name: "HR", CreatedAt: time.Now().UTC()}
	err := repo.Create(context.Background(), db, dept)
	require.NoError(t, err)

	unique, err := repo.IsNameUnique(context.Background(), db, "HR", nil, 0)
	require.NoError(t, err)
	assert.False(t, unique)

	unique2, err := repo.IsNameUnique(context.Background(), db, "HR", nil, dept.ID)
	require.NoError(t, err)
	assert.True(t, unique2)

	unique3, err := repo.IsNameUnique(context.Background(), db, "Engineering", nil, 0)
	require.NoError(t, err)
	assert.True(t, unique3)
}

func TestDepartmentRepo_Integration_GetChildren(t *testing.T) {
	db := setupIntegrationDB(t)
	repo := &postgres.GormDepartmentRepository{}

	parent := &domain.Department{Name: "Root", CreatedAt: time.Now().UTC()}
	err := repo.Create(context.Background(), db, parent)
	require.NoError(t, err)

	child := &domain.Department{Name: "Child", ParentID: &parent.ID, CreatedAt: time.Now().UTC()}
	err = repo.Create(context.Background(), db, child)
	require.NoError(t, err)

	children, err := repo.GetChildren(context.Background(), db, parent.ID)
	require.NoError(t, err)
	assert.Len(t, children, 1)
	assert.Equal(t, "Child", children[0].Name)
}

func TestDepartmentRepo_Integration_GetAllDescendants(t *testing.T) {
	db := setupIntegrationDB(t)
	repo := &postgres.GormDepartmentRepository{}

	root := &domain.Department{Name: "Root", CreatedAt: time.Now().UTC()}
	err := repo.Create(context.Background(), db, root)
	require.NoError(t, err)

	child := &domain.Department{Name: "Child", ParentID: &root.ID, CreatedAt: time.Now().UTC()}
	err = repo.Create(context.Background(), db, child)
	require.NoError(t, err)

	grandchild := &domain.Department{Name: "Grandchild", ParentID: &child.ID, CreatedAt: time.Now().UTC()}
	err = repo.Create(context.Background(), db, grandchild)
	require.NoError(t, err)

	descendants, err := repo.GetAllDescendants(context.Background(), db, root.ID)
	require.NoError(t, err)
	assert.Len(t, descendants, 2)
}

func TestEmployeeRepo_Integration_CreateAndGetByDepartment(t *testing.T) {
	db := setupIntegrationDB(t)
	deptRepo := &postgres.GormDepartmentRepository{}
	empRepo := &postgres.GormEmployeeRepository{}

	dept := &domain.Department{Name: "IT", CreatedAt: time.Now().UTC()}
	err := deptRepo.Create(context.Background(), db, dept)
	require.NoError(t, err)

	emp := &domain.Employee{
		DepartmentID: dept.ID,
		FullName:     "John Doe",
		Position:     "Developer",
		CreatedAt:    time.Now().UTC(),
	}
	err = empRepo.Create(context.Background(), db, emp)
	require.NoError(t, err)
	assert.NotZero(t, emp.ID)

	employees, err := empRepo.GetByDepartmentID(context.Background(), db, dept.ID)
	require.NoError(t, err)
	assert.Len(t, employees, 1)
	assert.Equal(t, "John Doe", employees[0].FullName)
}

func TestCascadeDelete_Integration(t *testing.T) {
	db := setupIntegrationDB(t)
	deptRepo := &postgres.GormDepartmentRepository{}
	empRepo := &postgres.GormEmployeeRepository{}

	parent := &domain.Department{Name: "Parent", CreatedAt: time.Now().UTC()}
	err := deptRepo.Create(context.Background(), db, parent)
	require.NoError(t, err)

	child := &domain.Department{Name: "Child", ParentID: &parent.ID, CreatedAt: time.Now().UTC()}
	err = deptRepo.Create(context.Background(), db, child)
	require.NoError(t, err)

	emp := &domain.Employee{
		DepartmentID: parent.ID,
		FullName:     "Jane",
		Position:     "Manager",
		CreatedAt:    time.Now().UTC(),
	}
	err = empRepo.Create(context.Background(), db, emp)
	require.NoError(t, err)

	err = deptRepo.Delete(context.Background(), db, parent.ID)
	require.NoError(t, err)

	_, err = deptRepo.GetByID(context.Background(), db, parent.ID)
	assert.ErrorIs(t, err, domain.ErrDepartmentNotFound)

	_, err = deptRepo.GetByID(context.Background(), db, child.ID)
	assert.ErrorIs(t, err, domain.ErrDepartmentNotFound)
}
