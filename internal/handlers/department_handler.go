package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"employee-management/internal/models"
	"employee-management/internal/services"
)

type DepartmentHandler struct {
	service    services.DepartmentService
	empService services.EmployeeService
}

func NewDepartmentHandler(deptService services.DepartmentService, empService services.EmployeeService) *DepartmentHandler {
	return &DepartmentHandler{
		service:    deptService,
		empService: empService,
	}
}

func (h *DepartmentHandler) HandleDepartments(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		h.createDepartment(w, r)
	case http.MethodGet:
		h.getDepartments(w, r)
	default:
		h.respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (h *DepartmentHandler) createDepartment(w http.ResponseWriter, r *http.Request) {
	var dept models.Department
	if err := json.NewDecoder(r.Body).Decode(&dept); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	if err := h.service.CreateDepartment(&dept); err != nil {
		h.respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondWithJSON(w, http.StatusCreated, dept)
}

func (h *DepartmentHandler) getDepartments(w http.ResponseWriter, r *http.Request) {
	depts, err := h.service.GetAllDepartments()
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.respondWithJSON(w, http.StatusOK, depts)
}

func (h *DepartmentHandler) respondWithError(w http.ResponseWriter, code int, message string) {
	h.respondWithJSON(w, code, map[string]string{"error": message})
}

func (h *DepartmentHandler) respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

func (h *DepartmentHandler) GetDepartmentEmployees(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 || pathParts[2] == "" || pathParts[3] != "employees" {
		h.respondWithError(w, http.StatusBadRequest, "Invalid URL")
		return
	}
	deptID := pathParts[2]

	employees, err := h.empService.GetEmployeesByDepartment(deptID)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondWithJSON(w, http.StatusOK, employees)
}
