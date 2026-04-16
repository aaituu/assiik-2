package repository

import (
	"errors"
	"sync"

	"doctor-service/internal/model"
)

// repository interface
type DoctorRepository interface {
	Create(doctor model.Doctor) error
	GetByID(id string) (model.Doctor, error)
	GetAll() []model.Doctor
	EmailExists(email string) bool
}

// in-memory storage
type inMemoryDoctorRepo struct {
	mu      sync.RWMutex
	doctors map[string]model.Doctor
}

func NewInMemoryDoctorRepo() DoctorRepository {
	return &inMemoryDoctorRepo{
		doctors: make(map[string]model.Doctor),
	}
}

func (r *inMemoryDoctorRepo) Create(doctor model.Doctor) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.doctors[doctor.ID] = doctor
	return nil
}

func (r *inMemoryDoctorRepo) GetByID(id string) (model.Doctor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	// check if doctor exists
	doc, ok := r.doctors[id]
	if !ok {
		return model.Doctor{}, errors.New("doctor not found")
	}
	return doc, nil
}

func (r *inMemoryDoctorRepo) GetAll() []model.Doctor {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]model.Doctor, 0, len(r.doctors))
	for _, d := range r.doctors {
		list = append(list, d)
	}
	return list
}

// check if email is already taken
func (r *inMemoryDoctorRepo) EmailExists(email string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, d := range r.doctors {
		if d.Email == email {
			return true
		}
	}
	return false
}
