package handler

import (
	"encoding/json"
	"net/http"

	"glofox-booking-api/internal/response"
	"glofox-booking-api/internal/service"
)

type ClassHandler struct {
	service *service.BookingService
}

func NewClassHandler(service *service.BookingService) *ClassHandler {
	return &ClassHandler{service: service}
}

type CreateClassRequest struct {
	Name      string `json:"name"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Capacity  int    `json:"capacity"`
}

func (h *ClassHandler) CreateClass(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		response.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request CreateClassRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		response.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	id, err := h.service.CreateClass(
		request.Name,
		request.StartDate,
		request.EndDate,
		request.Capacity,
	)

	if err != nil {
		response.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response.Success(w, map[string]string{
		"id":      id,
		"message": "class created successfully",
	}, http.StatusCreated)
}
