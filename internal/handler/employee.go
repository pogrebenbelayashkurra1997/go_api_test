package handler

import (
	"encoding/json"
	"errors"
	"go_api_test/internal/service"
	"net/http"
	"strconv"
	"time"
)

type EmployeeHandler struct {
	service service.EmployeeService
}

func NewEmployeeHandler(s service.EmployeeService) *EmployeeHandler {
	return &EmployeeHandler{service: s}
}

func (h *EmployeeHandler) Create(w http.ResponseWriter, r *http.Request) {
	deptIDStr := r.PathValue("id")
	deptID, err := strconv.ParseUint(deptIDStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid department id", http.StatusBadRequest)
		return
	}

	var req struct {
		FullName string  `json:"full_name"`
		Position string  `json:"position"`
		HiredAt  *string `json:"hired_at"` // принимаем строкой, парсим в дату
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}

	var hiredAtTime *time.Time
	if req.HiredAt != nil && *req.HiredAt != "" {
		t, err := time.Parse("2006-01-02", *req.HiredAt)
		if err != nil {
			http.Error(w, "invalid hired_at date format, use YYYY-MM-DD", http.StatusBadRequest)
			return
		}
		hiredAtTime = &t
	}

	emp, err := h.service.Create(r.Context(), uint(deptID), req.FullName, req.Position, hiredAtTime)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		if errors.Is(err, service.ErrInvalidEmployeeData) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(emp)
}
