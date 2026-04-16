package usecase

import (
	"errors"
	"fmt"
	"log"
	"time"

	"appointment-service/internal/client"
	"appointment-service/internal/model"
	"appointment-service/internal/repository"

	"github.com/google/uuid"
)

var validStatuses = map[string]bool{
	"new":         true,
	"in_progress": true,
	"done":        true,
}

// Sentinel errors — используются в gRPC handler
var (
	ErrDoctorUnavailable = errors.New("doctor-service is unavailable")
	ErrDoctorNotFound    = errors.New("doctor not found")
	ErrNotFound          = errors.New("appointment not found")
)

type AppointmentUsecase struct {
	repo         repository.AppointmentRepository
	doctorClient client.DoctorClient
}

func NewAppointmentUsecase(repo repository.AppointmentRepository, dc client.DoctorClient) *AppointmentUsecase {
	return &AppointmentUsecase{repo: repo, doctorClient: dc}
}

func (u *AppointmentUsecase) Create(title, description, doctorID string) (model.Appointment, error) {
	if title == "" || doctorID == "" {
		return model.Appointment{}, errors.New("title and doctor_id are required")
	}

	exists, err := u.doctorClient.DoctorExists(doctorID)
	if err != nil {
		log.Printf("error calling doctor-service: %v", err)
		return model.Appointment{}, fmt.Errorf("%w: %v", ErrDoctorUnavailable, err)
	}
	if !exists {
		return model.Appointment{}, ErrDoctorNotFound
	}

	now := time.Now()
	a := model.Appointment{
		ID:          uuid.NewString(),
		Title:       title,
		Description: description,
		DoctorID:    doctorID,
		Status:      "new",
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := u.repo.Create(a); err != nil {
		return model.Appointment{}, err
	}
	return a, nil
}

func (u *AppointmentUsecase) GetByID(id string) (model.Appointment, error) {
	a, err := u.repo.GetByID(id)
	if err != nil {
		return model.Appointment{}, ErrNotFound
	}
	return a, nil
}

func (u *AppointmentUsecase) GetAll() []model.Appointment {
	return u.repo.GetAll()
}

func (u *AppointmentUsecase) UpdateStatus(id, newStatus string) (model.Appointment, error) {
	if !validStatuses[newStatus] {
		return model.Appointment{}, fmt.Errorf("invalid status: %s", newStatus)
	}

	a, err := u.repo.GetByID(id)
	if err != nil {
		return model.Appointment{}, ErrNotFound
	}

	if a.Status == "done" && newStatus == "new" {
		return model.Appointment{}, errors.New("cannot transition from done back to new")
	}

	a.Status = newStatus
	a.UpdatedAt = time.Now()

	if err := u.repo.Update(a); err != nil {
		return model.Appointment{}, err
	}
	return a, nil
}
