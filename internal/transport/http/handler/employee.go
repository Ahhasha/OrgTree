package handler

import (
	"net/http"
	"strconv"

	"OrgTree/internal/domain"
	"OrgTree/internal/infrastructure/logger"
	"OrgTree/internal/transport/http/request"
	"OrgTree/internal/transport/http/response"
	"OrgTree/internal/usecase/employee"
)

type EmployeeHandler struct {
	service *employee.Service
	log     *logger.Logger
}

func NewEmployeeHandler(service *employee.Service, log *logger.Logger) *EmployeeHandler {
	return &EmployeeHandler{service: service, log: log}
}

func (h *EmployeeHandler) CreateEmployee(w http.ResponseWriter, r *http.Request) {
	const op = "EmployeeHandler.CreateEmployee"
	log := h.log.WithOp(op)

	idStr := r.PathValue(PathValueID)

	if idStr == "" {
		response.Error(w, http.StatusBadRequest, domain.ErrInvalidInput)
		return
	}

	deptID, err := strconv.ParseUint(idStr, 10, 32)

	if err != nil {
		response.Error(w, http.StatusBadRequest, domain.ErrInvalidInput)
		return
	}

	var req CreateEmployeeRequest

	if err := request.DecodeJSON(r, &req); err != nil {
		log.Error("decode request", "error", err)
		response.Error(w, http.StatusBadRequest, err)
		return
	}

	if err := req.Validate(); err != nil {
		response.Error(w, http.StatusBadRequest, err)
		return
	}

	emp, err := h.service.Create(r.Context(), uint(deptID), req.FullName, req.Position, req.HiredAt)

	if err != nil {
		log.Error("create employee failed", "error", err)
		response.SendDomainError(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, emp)
}
