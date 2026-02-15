package test

import (
	"testing"

	"glofox-booking-api/internal/repository"
	"glofox-booking-api/internal/service"
)

func setupService() *service.BookingService {
	repo := repository.NewMemoryRepository()
	return service.NewBookingService(repo)
}

func TestCreateClass_GivenValidInput_ShouldCreateClassSuccessfully(t *testing.T) {
	bookingService := setupService()

	classID, err := bookingService.CreateClass(
		"Pilates",
		"2024-12-01",
		"2024-12-05",
		10,
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if classID == "" {
		t.Fatalf("expected class ID to be generated")
	}
}

func TestCreateClass_GivenEndDateBeforeStartDate_ShouldReturnError(t *testing.T) {
	bookingService := setupService()

	_, err := bookingService.CreateClass(
		"Yoga",
		"2024-12-10",
		"2024-12-01",
		10,
	)

	if err == nil {
		t.Fatalf("expected error when end_date is before start_date")
	}
}

func TestCreateClass_GivenInvalidDateFormat_ShouldReturnError(t *testing.T) {
	bookingService := setupService()

	_, err := bookingService.CreateClass(
		"Yoga",
		"invalid-date",
		"2024-12-10",
		10,
	)

	if err == nil {
		t.Fatalf("expected error for invalid date format")
	}
}

func TestCreateBooking_GivenExistingSession_ShouldCreateBookingSuccessfully(t *testing.T) {
	bookingService := setupService()

	// First create a class
	_, err := bookingService.CreateClass(
		"Pilates",
		"2024-12-01",
		"2024-12-03",
		10,
	)

	if err != nil {
		t.Fatalf("unexpected error while creating class: %v", err)
	}

	// Then create booking
	bookingID, err := bookingService.CreateBooking("John", "2024-12-02")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if bookingID == "" {
		t.Fatalf("expected booking ID to be generated")
	}
}

func TestCreateBooking_GivenNonExistingSession_ShouldReturnError(t *testing.T) {
	bookingService := setupService()

	_, err := bookingService.CreateBooking("John", "2024-12-10")

	if err == nil {
		t.Fatalf("expected error when booking non-existing session")
	}
}

func TestCreateBooking_GivenEmptyMemberName_ShouldReturnError(t *testing.T) {
	bookingService := setupService()

	// Create class first
	_, _ = bookingService.CreateClass(
		"Pilates",
		"2024-12-01",
		"2024-12-03",
		10,
	)

	_, err := bookingService.CreateBooking("", "2024-12-02")

	if err == nil {
		t.Fatalf("expected error when member name is empty")
	}
}
