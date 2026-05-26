package handler

import (
	"encoding/json"
	"errors"
	"go_api_test/internal/service"
	"net/http"
	"strconv"
)

type DepartmentHandler struct {
	service service.DepartmentService
}

func NewDepartmentHandler(s service.DepartmentService) *DepartmentHandler {
	return &DepartmentHandler{service: s}
}

func (h *DepartmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		ParentID *uint  `json:"parent_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}

	dept, err := h.service.Create(r.Context(), req.Name, req.ParentID)
	if err != nil {
		if errors.Is(err, service.ErrInvalidName) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(dept)
}

func (h *DepartmentHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	query := r.URL.Query()
	depth, _ := strconv.Atoi(query.Get("depth"))
	includeEmployees := true
	if query.Get("include_employees") == "false" {
		includeEmployees = false
	}

	dept, err := h.service.GetByID(r.Context(), uint(id), depth, includeEmployees)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dept)
}

func (h *DepartmentHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var req struct {
		Name     *string `json:"name"`
		ParentID *uint   `json:"parent_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}

	dept, err := h.service.Update(r.Context(), uint(id), req.Name, req.ParentID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		if errors.Is(err, service.ErrCycleDetected) || errors.Is(err, service.ErrInvalidName) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dept)
}

func (h *DepartmentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	query := r.URL.Query()
	mode := query.Get("mode") // cascade | reassign
	if mode != "cascade" && mode != "reassign" {
		mode = "cascade" // дефолт
	}

	var reassignToID *uint
	if mode == "reassign" {
		rID, err := strconv.ParseUint(query.Get("reassign_to_department_id"), 10, 64)
		if err != nil {
			http.Error(w, "reassign_to_department_id is required and must be int", http.StatusBadRequest)
			return
		}
		uRID := uint(rID)
		reassignToID = &uRID
	}

	err = h.service.Delete(r.Context(), uint(id), mode, reassignToID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
