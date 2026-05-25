package handler

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"OrgTree/internal/domain"
)

const (
	ParamDepth            = "depth"
	ParamIncludeEmployees = "include_employees"
	ParamMode             = "mode"
	ParamReassignTo       = "reassign_to_department_id"
	PathValueID           = "id"
)

type CreateDepartmentRequest struct {
	Name     string `json:"name"`
	ParentID *uint  `json:"parent_id,omitempty"`
}

func (r *CreateDepartmentRequest) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	if r.Name == "" {
		return domain.ErrEmptyName
	}
	return nil
}

type DepartmentUpdateData struct {
	Name        *string
	NewParentID *uint
	SetNull     bool
}

type UpdateDepartmentRaw struct {
	Name     string          `json:"name"`
	ParentID json.RawMessage `json:"parent_id"`
}

func (r *UpdateDepartmentRaw) Parse() (*DepartmentUpdateData, error) {
	data := &DepartmentUpdateData{}

	r.Name = strings.TrimSpace(r.Name)
	if r.Name != "" {
		data.Name = &r.Name
	}

	if len(r.ParentID) > 0 {
		if string(r.ParentID) == "null" {
			data.SetNull = true
		} else {
			var pid uint64
			if err := json.Unmarshal(r.ParentID, &pid); err != nil {
				return nil, fmt.Errorf("%w: invalid parent_id", domain.ErrInvalidInput)
			}
			pidUint := uint(pid)
			data.NewParentID = &pidUint
		}
	}

	return data, nil
}

type CreateEmployeeRequest struct {
	FullName string     `json:"full_name"`
	Position string     `json:"position"`
	HiredAt  *time.Time `json:"hired_at,omitempty"`
}

func (r *CreateEmployeeRequest) Validate() error {
	r.FullName = strings.TrimSpace(r.FullName)
	if r.FullName == "" {
		return domain.ErrEmptyFullName
	}
	r.Position = strings.TrimSpace(r.Position)
	if r.Position == "" {
		return domain.ErrEmptyPosition
	}
	return nil
}

type DepartmentResponse struct {
	ID        uint                `json:"id"`
	Name      string              `json:"name"`
	ParentID  *uint               `json:"parent_id,omitempty"`
	CreatedAt time.Time           `json:"created_at"`
	Children  []*domain.Department `json:"children,omitempty"`
	Employees []*domain.Employee   `json:"employees,omitempty"`
}

func NewDepartmentResponse(dept *domain.Department) DepartmentResponse {
	return DepartmentResponse{
		ID:        dept.ID,
		Name:      dept.Name,
		ParentID:  dept.ParentID,
		CreatedAt: dept.CreatedAt,
		Children:  dept.Children,
		Employees: dept.Employees,
	}
}

type EmployeeResponse struct {
	ID           uint       `json:"id"`
	DepartmentID uint       `json:"department_id"`
	FullName     string     `json:"full_name"`
	Position     string     `json:"position"`
	HiredAt      *time.Time `json:"hired_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

func NewEmployeeResponse(emp *domain.Employee) EmployeeResponse {
	return EmployeeResponse{
		ID:           emp.ID,
		DepartmentID: emp.DepartmentID,
		FullName:     emp.FullName,
		Position:     emp.Position,
		HiredAt:      emp.HiredAt,
		CreatedAt:    emp.CreatedAt,
	}
}
