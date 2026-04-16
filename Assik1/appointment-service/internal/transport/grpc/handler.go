package grpc

import (
	"context"
	"errors"

	"appointment-service/internal/model"
	"appointment-service/internal/usecase"
	pb "appointment-service/proto"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AppointmentHandler struct {
	pb.UnimplementedAppointmentServiceServer
	uc *usecase.AppointmentUsecase
}

func NewAppointmentHandler(uc *usecase.AppointmentUsecase) *AppointmentHandler {
	return &AppointmentHandler{uc: uc}
}

func (h *AppointmentHandler) CreateAppointment(ctx context.Context, req *pb.CreateAppointmentRequest) (*pb.AppointmentResponse, error) {
	if req.Title == "" || req.DoctorId == "" {
		return nil, status.Error(codes.InvalidArgument, "title and doctor_id are required")
	}

	a, err := h.uc.Create(req.Title, req.Description, req.DoctorId)
	if err != nil {
		if errors.Is(err, usecase.ErrDoctorUnavailable) {
			return nil, status.Error(codes.Unavailable, "doctor-service is unavailable")
		}
		if errors.Is(err, usecase.ErrDoctorNotFound) {
			return nil, status.Error(codes.FailedPrecondition, "doctor does not exist")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	return domainToProto(a), nil
}

func (h *AppointmentHandler) GetAppointment(ctx context.Context, req *pb.GetAppointmentRequest) (*pb.AppointmentResponse, error) {
	a, err := h.uc.GetByID(req.Id)
	if err != nil {
		return nil, status.Error(codes.NotFound, "appointment not found")
	}
	return domainToProto(a), nil
}

func (h *AppointmentHandler) ListAppointments(ctx context.Context, req *pb.ListAppointmentsRequest) (*pb.ListAppointmentsResponse, error) {
	all := h.uc.GetAll()
	resp := &pb.ListAppointmentsResponse{}
	for _, a := range all {
		resp.Appointments = append(resp.Appointments, domainToProto(a))
	}
	return resp, nil
}

func (h *AppointmentHandler) UpdateAppointmentStatus(ctx context.Context, req *pb.UpdateStatusRequest) (*pb.AppointmentResponse, error) {
	if req.Id == "" || req.Status == "" {
		return nil, status.Error(codes.InvalidArgument, "id and status are required")
	}

	a, err := h.uc.UpdateStatus(req.Id, req.Status)
	if err != nil {
		if errors.Is(err, usecase.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "appointment not found")
		}
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return domainToProto(a), nil
}

func domainToProto(a model.Appointment) *pb.AppointmentResponse {
	return &pb.AppointmentResponse{
		Id:          a.ID,
		Title:       a.Title,
		Description: a.Description,
		DoctorId:    a.DoctorID,
		Status:      a.Status,
		CreatedAt:   a.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:   a.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
}
