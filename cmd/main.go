package main

import (
	"log"
	"net/http"

	"glofox-booking-api/internal/handler"
	"glofox-booking-api/internal/repository"
	"glofox-booking-api/internal/service"
)

func main() {
	repository := repository.NewMemoryRepository()
	bookingService := service.NewBookingService(repository)

	classHandler := handler.NewClassHandler(bookingService)
	bookingHandler := handler.NewBookingHandler(bookingService)

	mux := http.NewServeMux()
	mux.HandleFunc("/classes", classHandler.CreateClass)
	mux.HandleFunc("/bookings", bookingHandler.CreateBooking)

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
