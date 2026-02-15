package handler

import (
	"encoding/json"
	"net/http"

	"glofox-booking-api/internal/response"
	"glofox-booking-api/internal/service"
)

type BookingHandler struct {
	service *service.BookingService
}

func NewBookingHandler(service *service.BookingService) *BookingHandler {
	return &BookingHandler{service: service}
}

type CreateBookingRequest struct {
	Name string `json:"name"`
	Date string `json:"date"`
}

func (h *BookingHandler) CreateBooking(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		response.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request CreateBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		response.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	id, err := h.service.CreateBooking(request.Name, request.Date)
	if err != nil {
		response.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	response.Success(w, map[string]string{
		"id":      id,
		"message": "booking confirmed",
	}, http.StatusCreated)
}
