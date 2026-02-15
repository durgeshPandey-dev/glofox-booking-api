package repository

import (
	"errors"
	"sync"

	"glofox-booking-api/internal/domain"
)

type MemoryRepository struct {
	mutex   sync.RWMutex
	classes map[string]*domain.Class
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		classes: make(map[string]*domain.Class),
	}
}

func (r *MemoryRepository) SaveClass(class *domain.Class) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.classes[class.ID] = class
}

func (r *MemoryRepository) FindSessionByDate(date string) (*domain.Session, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	for _, class := range r.classes {
		if session, exists := class.Sessions[date]; exists {
			return session, nil
		}
	}
	return nil, errors.New("session not found")
}
