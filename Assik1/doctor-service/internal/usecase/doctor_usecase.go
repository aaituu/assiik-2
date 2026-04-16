package usecase

import (
	"doctor-service/internal/model"
	"doctor-service/internal/repository"
	"errors"

	"github.com/google/uuid"
)

var (
    ErrEmailExists = errors.New("email already in use")
    ErrNotFound    = errors.New("doctor not found")
)


type DoctorUsecase struct {
	repo repository.DoctorRepository
}

func NewDoctorUsecase(repo repository.DoctorRepository) *DoctorUsecase {
	return &DoctorUsecase{repo: repo}
}

// create a new doctor
func (u *DoctorUsecase) Create(fullName, specialization, email string) (model.Doctor, error) {
	if fullName == "" || specialization == "" || email == "" {
		return model.Doctor{}, errors.New("all fields are required")
	}

	// email must be unique
	if u.repo.EmailExists(email) {
    return model.Doctor{}, ErrEmailExists
}

	doc := model.Doctor{
		ID:             uuid.NewString(),
		FullName:       fullName,
		Specialization: specialization,
		Email:          email,
	}

	if err := u.repo.Create(doc); err != nil {
		return model.Doctor{}, err
	}
	return doc, nil
}

func (u *DoctorUsecase) GetByID(id string) (model.Doctor, error) {
	return u.repo.GetByID(id)
}

func (u *DoctorUsecase) GetAll() []model.Doctor {
	return u.repo.GetAll()
}
