package client

import (
	"context"
	"fmt"
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/proto/gen/registration"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type RegistrationClient struct {
	conn   *grpc.ClientConn
	client registration.RegistrationServiceClient
}

func NewRegistrationClient(registrationServiceURL string) (*RegistrationClient, error) {
	conn, err := grpc.Dial(registrationServiceURL, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to auth service: %w", err)
	}

	client := registration.NewRegistrationServiceClient(conn)
	
	return &RegistrationClient{
		conn:   conn,
		client: client,
	}, nil
}

func (rc *RegistrationClient) GetClassIDsByPeriodID(ctx context.Context, req *registration.GetClassIDsByPeriodIDRequest) (*registration.GetClassIDsByPeriodIDResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	
	resp, err := rc.client.GetClassIDsByPeriodID(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get class IDs by period ID: %w", err)
	}
	
	return resp, nil
}

func (rc *RegistrationClient) GetClassEnrollmentCounts(ctx context.Context, req *registration.GetClassEnrollmentCountsRequest) (*registration.GetClassEnrollmentCountsResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	
	resp, err := rc.client.GetClassEnrollmentCounts(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get class enrollment counts: %w", err)
	}
	
	return resp, nil
}

func (rc *RegistrationClient) InitializeClassShards(ctx context.Context, req *registration.InitializeClassShardsRequest) (*registration.InitializeClassShardsResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	resp, err := rc.client.InitializeClassShards(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize class shards: %w", err)
	}

	return resp, nil
}

func (rc *RegistrationClient) Close() error {
	return rc.conn.Close()
}
