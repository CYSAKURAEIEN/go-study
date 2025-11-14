package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// API holds the storage and provides HTTP handlers
type API struct {
	storage Storage
}

// NewAPI creates a new API instance
func NewAPI(storage Storage) *API {
	return &API{storage: storage}
}

// tasksHandler handles /tasks (list and create)
func (api *API) tasksHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		api.listTasks(w, r)
	case http.MethodPost:
		api.createTask(w, r)
	default:
		api.respondError(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// taskHandler handles /tasks/:id (get, update, delete)
func (api *API) taskHandler(w http.ResponseWriter, r *http.Request) {
	// Extract ID from path
	id, err := api.extractID(r.URL.Path)
	if err != nil {
		api.respondError(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		api.getTask(w, r, id)
	case http.MethodPut:
		api.updateTask(w, r, id)
	case http.MethodDelete:
		api.deleteTask(w, r, id)
	default:
		api.respondError(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// GET /tasks - List all tasks
func (api *API) listTasks(w http.ResponseWriter, r *http.Request) {
	tasks := api.storage.GetAll()
	api.respondJSON(w, tasks, http.StatusOK)
}

// POST /tasks - Create new task
func (api *API) createTask(w http.ResponseWriter, r *http.Request) {
	var req CreateTaskRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.respondError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validation
	if req.Title == "" {
		api.respondError(w, "Title is required", http.StatusBadRequest)
		return
	}

	task := api.storage.Create(req.Title, req.Description)
	api.respondJSON(w, task, http.StatusCreated)
}

// GET /tasks/:id - Get task by ID
func (api *API) getTask(w http.ResponseWriter, r *http.Request, id int) {
	task, err := api.storage.GetByID(id)
	if err != nil {
		api.respondError(w, "Task not found", http.StatusNotFound)
		return
	}

	api.respondJSON(w, task, http.StatusOK)
}

// PUT /tasks/:id - Update task
func (api *API) updateTask(w http.ResponseWriter, r *http.Request, id int) {
	var req UpdateTaskRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.respondError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	task, err := api.storage.Update(id, req)
	if err != nil {
		api.respondError(w, "Task not found", http.StatusNotFound)
		return
	}

	api.respondJSON(w, task, http.StatusOK)
}

// DELETE /tasks/:id - Delete task
func (api *API) deleteTask(w http.ResponseWriter, r *http.Request, id int) {
	if err := api.storage.Delete(id); err != nil {
		api.respondError(w, "Task not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Helper: Extract ID from URL path
func (api *API) extractID(path string) (int, error) {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) != 2 {
		return 0, nil
	}

	id, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, err
	}

	return id, nil
}

// Helper: Send JSON response
func (api *API) respondJSON(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// Helper: Send error response
func (api *API) respondError(w http.ResponseWriter, message string, status int) {
	api.respondJSON(w, ErrorResponse{Error: message}, status)
}
