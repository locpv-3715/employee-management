package handlers

import (
	"employee-management/internal/models"
	"employee-management/internal/services"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type EmployeeHandler struct {
	service services.EmployeeService
}

func NewEmployeeHandler(service services.EmployeeService) *EmployeeHandler {
	return &EmployeeHandler{service: service}
}

func (h *EmployeeHandler) CreateEmployee(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var emp models.Employee
	if err := json.NewDecoder(r.Body).Decode(&emp); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	if err := h.service.CreateEmployee(&emp); err != nil {
		h.respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondWithJSON(w, http.StatusCreated, emp)
}

func (h *EmployeeHandler) respondWithError(w http.ResponseWriter, code int, message string) {
	h.respondWithJSON(w, code, map[string]string{"error": message})
}

func (h *EmployeeHandler) respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

func (h *EmployeeHandler) GetEmployees(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	query := r.URL.Query()

	page, _ := strconv.Atoi(query.Get("page"))
	if page <= 0 {
		page = 1
	}
	limit, _ := strconv.Atoi(query.Get("limit"))
	if limit <= 0 {
		limit = 10
	}

	name := query.Get("name")
	position := query.Get("position")

	emps, total, err := h.service.GetEmployees(page, limit, name, position)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"data":  emps,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

func (h *EmployeeHandler) UpdateEmployee(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		h.respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 3 || pathParts[2] == "" {
		h.respondWithError(w, http.StatusBadRequest, "Missing employee ID")
		return
	}
	id := pathParts[2]

	var emp models.Employee
	if err := json.NewDecoder(r.Body).Decode(&emp); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	updatedEmp, err := h.service.UpdateEmployee(id, &emp)
	if err != nil {
		code := http.StatusInternalServerError
		if err.Error() == "employee not found" {
			code = http.StatusNotFound
		}
		h.respondWithError(w, code, err.Error())
		return
	}

	h.respondWithJSON(w, http.StatusOK, updatedEmp)
}

func (h *EmployeeHandler) DeleteEmployee(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		h.respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 3 || pathParts[2] == "" {
		h.respondWithError(w, http.StatusBadRequest, "Missing employee ID")
		return
	}
	id := pathParts[2]

	if err := h.service.DeleteEmployee(id); err != nil {
		code := http.StatusInternalServerError
		if err.Error() == "employee not found" {
			code = http.StatusNotFound
		}
		h.respondWithError(w, code, err.Error())
		return
	}

	h.respondWithJSON(w, http.StatusOK, map[string]string{"message": "Employee deleted successfully"})
}

func (h *EmployeeHandler) ExportEmployees(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	exportPath := "data/exported_employees.csv"

	err := h.service.ExportEmployeesToCSV(exportPath)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "Failed to export data: "+err.Error())
		return
	}

	h.respondWithJSON(w, http.StatusOK, map[string]string{
		"message": "Data exported successfully",
		"file":    exportPath,
	})
}
