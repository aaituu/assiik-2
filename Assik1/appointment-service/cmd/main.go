package main

import (
	"log"
	"net"
	"os"

	"appointment-service/internal/client"
	"appointment-service/internal/repository"
	grpchandler "appointment-service/internal/transport/grpc"
	"appointment-service/internal/usecase"
	pb "appointment-service/proto"

	"google.golang.org/grpc"
)

func main() {
	doctorAddr := os.Getenv("DOCTOR_SERVICE_ADDR")
	if doctorAddr == "" {
		doctorAddr = "localhost:50051"
	}

	dc, err := client.NewGRPCDoctorClient(doctorAddr)
	if err != nil {
		log.Fatalf("failed to connect to doctor-service: %v", err)
	}

	repo := repository.NewInMemoryAppointmentRepo()
	uc := usecase.NewAppointmentUsecase(repo, dc)
	handler := grpchandler.NewAppointmentHandler(uc)

	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterAppointmentServiceServer(s, handler)

	log.Println("appointment-service gRPC starting on :50052")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
