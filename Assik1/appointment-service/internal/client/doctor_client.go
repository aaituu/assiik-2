package client

import (
	"context"
	"fmt"

	pb "doctor-service/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type DoctorClient interface {
	DoctorExists(id string) (bool, error)
}

type grpcDoctorClient struct {
	client pb.DoctorServiceClient
}

func NewGRPCDoctorClient(addr string) (DoctorClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to doctor-service: %w", err)
	}
	return &grpcDoctorClient{client: pb.NewDoctorServiceClient(conn)}, nil
}

func (c *grpcDoctorClient) DoctorExists(id string) (bool, error) {
	_, err := c.client.GetDoctor(context.Background(), &pb.GetDoctorRequest{Id: id})
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.NotFound {
			return false, nil
		}
		return false, fmt.Errorf("doctor-service unavailable: %w", err)
	}
	return true, nil
}
