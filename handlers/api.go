package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"project/db"
)

type APIHandler struct {
	repo *db.Repository
}

type PaginatedResponse struct {
	Data       []db.DeviceMessage `json:"data"`
	Page       int                `json:"page"`
	Limit      int                `json:"limit"`
	Total      int                `json:"total"`
	TotalPages int                `json:"total_pages"`
}

func NewAPIHandler(repo *db.Repository) *APIHandler {
	return &APIHandler{repo: repo}
}

func (h *APIHandler) GetDeviceData(w http.ResponseWriter, r *http.Request) {
	unitGUID := r.URL.Query().Get("unit_guid")
	if unitGUID == "" {
		http.Error(w, "unit_guid parameter is required", http.StatusBadRequest)
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	messages, err := h.repo.GetDeviceMessagesByUnitGUID(unitGUID, page, limit)
	if err != nil {
		log.Printf("Database error: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	total, err := h.repo.GetTotalMessagesCount(unitGUID)
	if err != nil {
		log.Printf("Database error: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	response := PaginatedResponse{
		Data:       messages,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: (total + limit - 1) / limit,
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(response)
}
