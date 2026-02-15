# Glofox Booking API
Glofox is a saas platform for boutiques, studios, and gyms which allows business owners to manage their courses, classes, members, memberships etc.
## Overview

This project implements a simple RESTful API to create classes and book sessions.

The solution is intentionally simple, clean, and maintainable.

---
## Project Structure 

glofox-booking-api/
├── cmd/
│   └── main.go              # Application entry point
├── internal/
│   ├── domain/              # Core models (Class, Booking, Session)
│   ├── handler/             # HTTP handlers
│   ├── service/             # Business logic
│   ├── repository/          # In-memory storage implementation
│   └── response/            # Standardized API responses
├── test/                    # Unit tests
├── go.mod
└── README.md

## Features

* Create classes across a date range
* Automatically generate daily sessions per class
* Book a class for a specific date
* Thread-safe in-memory storage
* Clean layered architecture
* Basic unit testing


## Architecture

* REST API built using Go standard library (net/http)
* Layered architecture (Handler → Service → Repository)
* In-memory data storage using sync.RWMutex
* Clear separation of concerns for maintainability
* Proper HTTP status codes and consistent JSON responses
* Basic validation for input and date formats

## How to Run

1. Install Go 1.22+
2. Run:

go mod tidy  
go run ./cmd

Server runs at:
http://localhost:8080

---

## API Endpoints

### POST /classes

Creates a class across a date range.

Request:

{
  "name": "Pilates",
  "start_date": "2024-12-01",
  "end_date": "2024-12-10",
  "capacity": 10
}

---

### POST /bookings

Books a class for a given date.

Request:

{
  "name": "Durgesh",
  "date": "2024-12-02"
}

---

## Run Tests

go test ./...

---

## Assumptions

- Only one class exists per day.
- Overbooking is allowed (as specified in the assignment).
- Data is stored in memory and resets on restart.

---

## Design Decisions

- Clean layered architecture (handler → service → repository).
- Repository abstraction allows future DB integration.
- Thread-safe in-memory storage using RWMutex.
- Consistent JSON response structure.
- Strict date validation (YYYY-MM-DD).

---

## Trade-offs

- No authentication implemented (as instructed).
- No persistence layer (in-memory only).
- No pagination or listing endpoints (not required).

---


