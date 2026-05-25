package response

import (
	"encoding/json"
	"errors"
	"net/http"

	"OrgTree/internal/domain"
)

func JSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
	}
}

func Error(w http.ResponseWriter, status int, err error) {
	JSON(w, status, map[string]string{"error": err.Error()})
}

func MapDomainError(err error) (status int, message string) {
	switch {
	case errors.Is(err, domain.ErrDepartmentNotFound), errors.Is(err, domain.ErrEmployeeNotFound):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, domain.ErrInvalidInput), errors.Is(err, domain.ErrEmptyName), errors.Is(err, domain.ErrNameTooLong), errors.Is(err, domain.ErrEmptyFullName), errors.Is(err, domain.ErrFullNameTooLong),
		errors.Is(err, domain.ErrEmptyPosition), errors.Is(err, domain.ErrPositionTooLong), errors.Is(err, domain.ErrNameNotUnique):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, domain.ErrCycleDetected):
		return http.StatusConflict, err.Error()
	default:
		return http.StatusInternalServerError, "internal server error"
	}
}

func SendDomainError(w http.ResponseWriter, err error) {
	status, msg := MapDomainError(err)
	Error(w, status, errors.New(msg))
}
