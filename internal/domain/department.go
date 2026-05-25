package domain

import (
	"strings"
	"time"
)

type Department struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Name      string    `gorm:"type:varchar(200);not null" json:"name"`
	ParentID  *uint     `gorm:"index;constraint:OnDelete:CASCADE" json:"parent_id,omitempty"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`

	Children  []*Department `gorm:"-" json:"children,omitempty"`
	Employees []*Employee   `gorm:"-" json:"employees,omitempty"`
}

func (Department) TableName() string {
	return "departments"
}

func (d *Department) Validate() error {
	d.Name = strings.TrimSpace(d.Name)

	if d.Name == "" {
		return ErrEmptyName
	}

	if len(d.Name) > MaxNameLength {
		return ErrNameTooLong
	}

	return nil
}

func (d *Department) SetParentID(id *uint) {
	d.ParentID = id
}
