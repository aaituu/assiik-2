package grpc

import (
	"context"
	"errors"

	"doctor-service/internal/model"
	"doctor-service/internal/usecase"
	pb "doctor-service/proto"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type DoctorHandler struct {
	pb.UnimplementedDoctorServiceServer
	uc *usecase.DoctorUsecase
}

func NewDoctorHandler(uc *usecase.DoctorUsecase) *DoctorHandler {
	return &DoctorHandler{uc: uc}
}

func (h *DoctorHandler) CreateDoctor(ctx context.Context, req *pb.CreateDoctorRequest) (*pb.DoctorResponse, error) {
	if req.FullName == "" || req.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "full_name and email are required")
	}

	doc, err := h.uc.Create(req.FullName, req.Specialization, req.Email)
	if err != nil {
		if errors.Is(err, usecase.ErrEmailExists) {
			return nil, status.Error(codes.AlreadyExists, "email already in use")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	return domainToProto(doc), nil
}

func (h *DoctorHandler) GetDoctor(ctx context.Context, req *pb.GetDoctorRequest) (*pb.DoctorResponse, error) {
	doc, err := h.uc.GetByID(req.Id)
	if err != nil {
		return nil, status.Error(codes.NotFound, "doctor not found")
	}
	return domainToProto(doc), nil
}

func (h *DoctorHandler) ListDoctors(ctx context.Context, req *pb.ListDoctorsRequest) (*pb.ListDoctorsResponse, error) {
	docs := h.uc.GetAll()
	resp := &pb.ListDoctorsResponse{}
	for _, d := range docs {
		resp.Doctors = append(resp.Doctors, domainToProto(d))
	}
	return resp, nil
}

func domainToProto(d model.Doctor) *pb.DoctorResponse {
	return &pb.DoctorResponse{
		Id:             d.ID,
		FullName:       d.FullName,
		Specialization: d.Specialization,
		Email:          d.Email,
	}
}
