package handler

import (
	"errors"
	"net/http"
	"strconv"

	"OrgTree/internal/domain"
	"OrgTree/internal/infrastructure/logger"
	"OrgTree/internal/transport/http/request"
	"OrgTree/internal/transport/http/response"
	"OrgTree/internal/usecase/department"
)

type DepartmentHandler struct {
	service *department.Service
	log     *logger.Logger
}

func NewDepartmentHandler(service *department.Service, log *logger.Logger) *DepartmentHandler {
	return &DepartmentHandler{service: service, log: log}
}

func (h *DepartmentHandler) CreateDepartment(w http.ResponseWriter, r *http.Request) {
	const op = "DepartmentHandler.CreateDepartment"
	log := h.log.WithOp(op)

	var req CreateDepartmentRequest
	if err := request.DecodeJSON(r, &req); err != nil {
		log.Error("decode request", "error", err)
		response.Error(w, http.StatusBadRequest, err)
		return
	}

	if err := req.Validate(); err != nil {
		response.Error(w, http.StatusBadRequest, err)
		return
	}

	dept, err := h.service.Create(r.Context(), req.Name, req.ParentID)

	if err != nil {
		log.Error("create department failed", "error", err)
		response.SendDomainError(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, dept)
}

func (h *DepartmentHandler) GetDepartment(w http.ResponseWriter, r *http.Request) {
	const op = "DepartmentHandler.GetDepartment"
	log := h.log.WithOp(op)

	idStr := r.PathValue(PathValueID)
	if idStr == "" {
		response.Error(w, http.StatusBadRequest, domain.ErrInvalidInput)
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, domain.ErrInvalidInput)
		return
	}

	query := r.URL.Query()

	depth := domain.MinDepth

	if depthStr := query.Get(ParamDepth); depthStr != "" {
		depth, err = strconv.Atoi(depthStr)
		if err != nil || depth < domain.MinDepth || depth > domain.MaxDepth {
			response.Error(w, http.StatusBadRequest, domain.ErrInvalidDepth)
			return
		}
	}

	includeEmployees := true

	if incStr := query.Get(ParamIncludeEmployees); incStr != "" {
		includeEmployees, err = strconv.ParseBool(incStr)
		if err != nil {
			includeEmployees = true
		}
	}

	dept, err := h.service.GetByID(r.Context(), uint(id), depth, includeEmployees)

	if err != nil {
		log.Error("get department failed", "id", id, "error", err)
		response.SendDomainError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, dept)
}

func (h *DepartmentHandler) UpdateDepartment(w http.ResponseWriter, r *http.Request) {
	const op = "DepartmentHandler.UpdateDepartment"
	log := h.log.WithOp(op)

	idStr := r.PathValue(PathValueID)
	if idStr == "" {
		response.Error(w, http.StatusBadRequest, domain.ErrInvalidInput)
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, domain.ErrInvalidInput)
		return
	}

	var raw UpdateDepartmentRaw
	if err := request.DecodeJSON(r, &raw); err != nil {
		log.Error("decode update request", "error", err)
		response.Error(w, http.StatusBadRequest, err)
		return
	}

	data, err := raw.Parse()
	if err != nil {
		response.Error(w, http.StatusBadRequest, err)
		return
	}

	dept, err := h.service.Update(r.Context(), uint(id), data.Name, data.NewParentID, data.SetNull)

	if err != nil {
		log.Error("update department failed", "error", err)
		response.SendDomainError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, dept)
}

func (h *DepartmentHandler) DeleteDepartment(w http.ResponseWriter, r *http.Request) {
	const op = "DepartmentHandler.DeleteDepartment"
	log := h.log.WithOp(op)

	idStr := r.PathValue(PathValueID)
	if idStr == "" {
		response.Error(w, http.StatusBadRequest, domain.ErrInvalidInput)
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, domain.ErrInvalidInput)
		return
	}

	mode := r.URL.Query().Get(ParamMode)

	if mode == "" {
		response.Error(w, http.StatusBadRequest, errors.New("mode is required"))
		return
	}

	var reassignTo *uint

	if mode == department.ModeReassign {
		reassignToStr := r.URL.Query().Get(ParamReassignTo)

		if reassignToStr == "" {
			response.Error(w, http.StatusBadRequest, errors.New("reassign_to_department_id required for mode=reassign"))
			return
		}

		rt, err := strconv.ParseUint(reassignToStr, 10, 32)

		if err != nil {
			response.Error(w, http.StatusBadRequest, errors.New("invalid reassign_to_department_id"))
			return
		}

		reassignToUint := uint(rt)
		reassignTo = &reassignToUint
	}

	err = h.service.Delete(r.Context(), uint(id), mode, reassignTo)

	if err != nil {
		log.Error("delete department failed", "error", err)
		response.SendDomainError(w, err)
		return
	}

	response.JSON(w, http.StatusNoContent, nil)
}


