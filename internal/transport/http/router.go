package server

import (
	"net/http"

	"OrgTree/internal/infrastructure/logger"
	"OrgTree/internal/transport/http/handler"
	"OrgTree/internal/transport/http/response"
)

func NewRouter(deptHandler *handler.DepartmentHandler, empHandler *handler.EmployeeHandler, log *logger.Logger) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/_info", func(w http.ResponseWriter, r *http.Request) {
		response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("POST /departments/", deptHandler.CreateDepartment)
	mux.HandleFunc("GET /departments/{id}", deptHandler.GetDepartment)
	mux.HandleFunc("PATCH /departments/{id}", deptHandler.UpdateDepartment)
	mux.HandleFunc("DELETE /departments/{id}", deptHandler.DeleteDepartment)

	mux.HandleFunc("POST /departments/{id}/employees/", empHandler.CreateEmployee)

	return mux
}
