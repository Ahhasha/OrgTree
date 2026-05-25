package domain

import (
	"strings"
	"time"
)

type Employee struct {
	ID           uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	DepartmentID uint       `gorm:"not null;index" json:"department_id"`
	FullName     string     `gorm:"type:varchar(200);not null" json:"full_name"`
	Position     string     `gorm:"type:varchar(200);not null" json:"position"`
	HiredAt      *time.Time `gorm:"type:date" json:"hired_at,omitempty"`
	CreatedAt    time.Time  `gorm:"autoCreateTime" json:"created_at"`

	Department *Department `gorm:"-" json:"-"`
}

func (Employee) TableName() string {
	return "employees"
}

func (e *Employee) Validate() error {
	e.FullName = strings.TrimSpace(e.FullName)
	if e.FullName == "" {
		return ErrEmptyFullName
	}
	if len(e.FullName) > MaxNameLength {
		return ErrFullNameTooLong
	}
	e.Position = strings.TrimSpace(e.Position)
	if e.Position == "" {
		return ErrEmptyPosition
	}
	if len(e.Position) > MaxNameLength {
		return ErrPositionTooLong
	}
	return nil
}
