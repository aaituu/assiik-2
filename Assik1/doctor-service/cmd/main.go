package main

import (
	"log"
	"net"

	"doctor-service/internal/repository"
	grpchandler "doctor-service/internal/transport/grpc"
	"doctor-service/internal/usecase"
	pb "doctor-service/proto"

	"google.golang.org/grpc"
)

func main() {
	repo := repository.NewInMemoryDoctorRepo()
	uc := usecase.NewDoctorUsecase(repo)
	handler := grpchandler.NewDoctorHandler(uc)

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterDoctorServiceServer(s, handler)

	log.Println("doctor-service gRPC starting on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
