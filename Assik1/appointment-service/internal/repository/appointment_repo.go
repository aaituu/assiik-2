package repository

import (
	"errors"
	"sync"

	"appointment-service/internal/model"
)

// repository interface
type AppointmentRepository interface {
	Create(a model.Appointment) error
	GetByID(id string) (model.Appointment, error)
	GetAll() []model.Appointment
	Update(a model.Appointment) error
}

// in-memory storage
type inMemoryAppointmentRepo struct {
	mu           sync.RWMutex
	appointments map[string]model.Appointment
}

func NewInMemoryAppointmentRepo() AppointmentRepository {
	return &inMemoryAppointmentRepo{
		appointments: make(map[string]model.Appointment),
	}
}

func (r *inMemoryAppointmentRepo) Create(a model.Appointment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.appointments[a.ID] = a
	return nil
}

func (r *inMemoryAppointmentRepo) GetByID(id string) (model.Appointment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	// check if appointment exists
	a, ok := r.appointments[id]
	if !ok {
		return model.Appointment{}, errors.New("appointment not found")
	}
	return a, nil
}

func (r *inMemoryAppointmentRepo) GetAll() []model.Appointment {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]model.Appointment, 0, len(r.appointments))
	for _, a := range r.appointments {
		list = append(list, a)
	}
	return list
}

func (r *inMemoryAppointmentRepo) Update(a model.Appointment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.appointments[a.ID]; !ok {
		return errors.New("appointment not found")
	}
	r.appointments[a.ID] = a
	return nil
}
