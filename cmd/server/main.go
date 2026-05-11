package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"employee-management/internal/handlers"
	"employee-management/internal/middlewares"
	"employee-management/internal/repositories"
	"employee-management/internal/services"
)

func main() {
	employeeRepo := repositories.NewFileEmployeeRepository("data/employees.json")
	employeeService := services.NewEmployeeService(employeeRepo)
	employeeHandler := handlers.NewEmployeeHandler(employeeService)

	departmentRepo := repositories.NewFileDepartmentRepository("data/departments.json")
	departmentService := services.NewDepartmentService(departmentRepo)
	departmentHandler := handlers.NewDepartmentHandler(departmentService, employeeService)

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "Employee Management API is running", "endpoints": ["/employees"]}`))
	})

	mux.HandleFunc("/employees", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			employeeHandler.CreateEmployee(w, r)
		case http.MethodGet:
			employeeHandler.GetEmployees(w, r)
		default:
			http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/employees/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/employees/export" {
			employeeHandler.ExportEmployees(w, r)
			return
		}

		switch r.Method {
		case http.MethodPut:
			employeeHandler.UpdateEmployee(w, r)
		case http.MethodDelete:
			employeeHandler.DeleteEmployee(w, r)
		default:
			http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/departments", departmentHandler.HandleDepartments)

	mux.HandleFunc("/departments/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/employees") {
			departmentHandler.GetDepartmentEmployees(w, r)
			return
		}
		http.Error(w, `{"error": "Not Found"}`, http.StatusNotFound)
	})

	var handler http.Handler = mux
	handler = middlewares.BasicAuthMiddleware(handler)
	handler = middlewares.RecoverMiddleware(handler)
	handler = middlewares.LoggingMiddleware(handler)

	port := ":8080"
	fmt.Printf("Server is running at http://localhost%s\n", port)
	if err := http.ListenAndServe(port, handler); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
