# Employee Management API

A RESTful API for managing employees and departments, built with **Go** using only the standard library (no external web framework).

## 🚀 Tech Stack

- **Language:** Go 1.26+
- **Storage:** JSON files (file-based persistence)
- **Dependencies:** [`github.com/google/uuid`](https://github.com/google/uuid) for ID generation

## 📁 Project Structure

```
employee-management/
├── cmd/
│   └── server/
│       └── main.go          # Entry point, route registration
├── data/
│   ├── departments.json     # Department data storage
│   └── employees.json       # Employee data storage
├── internal/
│   ├── handlers/
│   │   ├── employee_handler.go    # HTTP handlers for employees
│   │   └── department_handler.go  # HTTP handlers for departments
│   ├── middlewares/
│   │   └── common.go        # Logging & recovery middleware
│   ├── models/
│   │   ├── employee.go      # Employee model
│   │   └── department.go    # Department model
│   ├── repositories/
│   │   ├── employee_repo.go    # File-based employee repository
│   │   └── department_repo.go  # File-based department repository
│   └── services/
│       ├── employee_service.go    # Business logic for employees
│       └── department_service.go  # Business logic for departments
├── go.mod
└── go.sum
```

## 🛠️ Getting Started

### Prerequisites

- Go 1.20 or higher installed

### Installation

```bash
git clone https://github.com/your-username/employee-management.git
cd employee-management
go mod tidy
```

### Run the server

```bash
go run cmd/server/main.go
```

The server will start at `http://localhost:8080`.

## 📌 API Endpoints

### Health Check

| Method | Endpoint | Description      |
|--------|----------|------------------|
| GET    | `/`      | API health check |

---

### Employees

| Method | Endpoint                  | Description                        |
|--------|---------------------------|------------------------------------|
| GET    | `/employees`              | Get list of employees (with pagination & filter) |
| POST   | `/employees`              | Create a new employee              |
| PUT    | `/employees/{id}`         | Update an employee by ID           |
| DELETE | `/employees/{id}`         | Delete an employee by ID           |
| GET    | `/employees/export`       | Export all employees to CSV        |

#### Query Parameters for `GET /employees`

| Parameter  | Type   | Description                     |
|------------|--------|---------------------------------|
| `page`     | int    | Page number (default: 1)        |
| `limit`    | int    | Items per page (default: 10)    |
| `name`     | string | Filter by employee name         |
| `position` | string | Filter by employee position     |

#### Employee JSON Body

```json
{
  "name": "Nguyen Van A",
  "position": "Software Engineer",
  "salary": 1500.00,
  "department_id": "<department-uuid>"
}
```

---

### Departments

| Method | Endpoint                          | Description                          |
|--------|-----------------------------------|--------------------------------------|
| GET    | `/departments`                    | Get all departments                  |
| POST   | `/departments`                    | Create a new department              |
| GET    | `/departments/{id}/employees`     | Get all employees in a department    |

#### Department JSON Body

```json
{
  "name": "Engineering"
}
```

---

## 🧱 Architecture

The project follows a **layered architecture** pattern:

```
Handler → Service → Repository → Storage (JSON File)
```

- **Handler:** Parses HTTP requests and writes responses
- **Service:** Contains business logic and validation
- **Repository:** Handles data persistence (read/write JSON files)

## 🗄️ Storage Layer

Data is persisted using **JSON files** stored in the `data/` directory:

| File                          | Description                        |
|-------------------------------|------------------------------------|
| `data/employees.json`         | Stores all employee records        |
| `data/departments.json`       | Stores all department records      |
| `data/exported_employees.csv` | Generated when exporting employees |

### How it works

- On every **read**, the repository loads and parses the JSON file from disk.
- On every **write** (create/update/delete), the repository serializes the updated data and overwrites the JSON file.
- Each record is identified by a **UUID** generated via `github.com/google/uuid`.

> **Note:** This file-based approach is used for simplicity and learning purposes. In a production environment, it should be replaced with a proper database (e.g., PostgreSQL, MySQL).

## 🔧 Middleware

- **LoggingMiddleware:** Logs each incoming request with method, path, and response time
- **RecoverMiddleware:** Recovers from panics and returns a 500 error response
- **BasicAuthMiddleware:** Validates `Authorization: Basic <base64>` header against hardcoded users

### Basic Auth – Hardcoded Users

| Username | Password   |
|----------|------------|
| `admin`  | `admin123` |
| `user`   | `user123`  |

**Example request:**
```bash
curl -u admin:admin123 http://localhost:8080/employees
```

> All endpoints require Basic Authentication. Requests without valid credentials will receive a `401 Unauthorized` response.

## 📄 License

This project is for learning purposes.
