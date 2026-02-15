package domain

import "time"

type Class struct {
	ID        string
	Name      string
	StartDate time.Time
	EndDate   time.Time
	Capacity  int
	Sessions  map[string]*Session
}

type Session struct {
	Date     string
	Bookings []Booking
}
