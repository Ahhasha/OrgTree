package main

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"

	"OrgTree/internal/domain"
	"OrgTree/internal/infrastructure/config"
	"OrgTree/internal/infrastructure/postgres"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	db, err := postgres.NewGormDB(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to connect to database: %v\n", err)
		os.Exit(1)
	}

	now := time.Now().UTC()

	it := &domain.Department{Name: "IT", CreatedAt: now}
	hr := &domain.Department{Name: "HR", CreatedAt: now}
	for _, d := range []*domain.Department{it, hr} {
		if err := db.Create(d).Error; err != nil {
			fmt.Fprintf(os.Stderr, "failed to create department %s: %v\n", d.Name, err)
			os.Exit(1)
		}
	}

	children := []*domain.Department{
		{Name: "Backend", ParentID: &it.ID, CreatedAt: now},
		{Name: "Frontend", ParentID: &it.ID, CreatedAt: now},
		{Name: "DevOps", ParentID: &it.ID, CreatedAt: now},
		{Name: "Recruiting", ParentID: &hr.ID, CreatedAt: now},
		{Name: "Payroll", ParentID: &hr.ID, CreatedAt: now},
	}
	for _, d := range children {
		if err := db.Create(d).Error; err != nil {
			fmt.Fprintf(os.Stderr, "failed to create department %s: %v\n", d.Name, err)
			os.Exit(1)
		}
	}

	employees := []*domain.Employee{
		{DepartmentID: it.ID, FullName: "Alice Smith", Position: "CTO", CreatedAt: now},
		{DepartmentID: it.ID, FullName: "Bob Jones", Position: "Backend Lead", CreatedAt: now},
		{DepartmentID: children[0].ID, FullName: "Charlie Brown", Position: "Go Developer", CreatedAt: now},
		{DepartmentID: children[1].ID, FullName: "Diana Prince", Position: "React Developer", CreatedAt: now},
		{DepartmentID: children[2].ID, FullName: "Eve Wilson", Position: "SRE", CreatedAt: now},
		{DepartmentID: hr.ID, FullName: "Frank Miller", Position: "HR Director", CreatedAt: now},
	}
	for _, e := range employees {
		if err := db.Create(e).Error; err != nil {
			fmt.Fprintf(os.Stderr, "failed to create employee %s: %v\n", e.FullName, err)
			os.Exit(1)
		}
	}

	fmt.Println("Seed completed successfully!")
	fmt.Printf("  Departments: IT(id=%d), HR(id=%d)\n", it.ID, hr.ID)
	fmt.Printf("  Children: ")
	for _, c := range children {
		fmt.Printf("%s(id=%d) ", c.Name, c.ID)
	}
	fmt.Println()
	fmt.Printf("  Employees: %d\n", len(employees))
}
