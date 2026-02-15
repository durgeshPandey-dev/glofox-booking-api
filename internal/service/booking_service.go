package service

import (
	"errors"
	"fmt"
	"time"

	"glofox-booking-api/internal/domain"
	"glofox-booking-api/internal/repository"
)

type BookingService struct {
	repository *repository.MemoryRepository
}

func NewBookingService(repository *repository.MemoryRepository) *BookingService {
	return &BookingService{repository: repository}
}

func (s *BookingService) CreateClass(name, startDateStr, endDateStr string, capacity int) (string, error) {

	if name == "" {
		return "", errors.New("class name is required")
	}

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		return "", errors.New("invalid start_date format (YYYY-MM-DD)")
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		return "", errors.New("invalid end_date format (YYYY-MM-DD)")
	}

	if endDate.Before(startDate) {
		return "", errors.New("end_date must be after start_date")
	}

	if capacity <= 0 {
		return "", errors.New("capacity must be greater than zero")
	}

	classID := fmt.Sprintf("class_%d", time.Now().UnixNano())

	sessions := make(map[string]*domain.Session)

	for date := startDate; !date.After(endDate); date = date.AddDate(0, 0, 1) {
		formattedDate := date.Format("2006-01-02")
		sessions[formattedDate] = &domain.Session{
			Date:     formattedDate,
			Bookings: []domain.Booking{},
		}
	}

	newClass := &domain.Class{
		ID:        classID,
		Name:      name,
		StartDate: startDate,
		EndDate:   endDate,
		Capacity:  capacity,
		Sessions:  sessions,
	}

	s.repository.SaveClass(newClass)

	return classID, nil
}

func (s *BookingService) CreateBooking(memberName, date string) (string, error) {

	if memberName == "" {
		return "", errors.New("member name is required")
	}

	_, err := time.Parse("2006-01-02", date)
	if err != nil {
		return "", errors.New("invalid date format (YYYY-MM-DD)")
	}

	session, err := s.repository.FindSessionByDate(date)
	if err != nil {
		return "", errors.New("no class found for the given date")
	}

	bookingID := fmt.Sprintf("booking_%d", time.Now().UnixNano())

	newBooking := domain.Booking{
		ID:         bookingID,
		MemberName: memberName,
		Date:       date,
	}

	session.Bookings = append(session.Bookings, newBooking)

	return bookingID, nil
}
