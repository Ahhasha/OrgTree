package domain

import "errors"

var (
	ErrEmptyName          = errors.New("department name cannot be empty")
	ErrNameTooLong        = errors.New("department name too long (max 200 characters)")
	ErrEmptyFullName      = errors.New("employee full name cannot be empty")
	ErrFullNameTooLong    = errors.New("employee full name too long (max 200 characters)")
	ErrEmptyPosition      = errors.New("employee position cannot be empty")
	ErrPositionTooLong    = errors.New("employee position too long (max 200 characters)")
	ErrDepartmentNotFound = errors.New("department not found")
	ErrEmployeeNotFound   = errors.New("employee not found")
	ErrCycleDetected      = errors.New("cycle detected in department hierarchy")
	ErrInvalidDepth       = errors.New("depth must be between 1 and 5")
	ErrNameNotUnique      = errors.New("department name must be unique within the same parent")
	ErrInvalidInput       = errors.New("invalid input")
)
