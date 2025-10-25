package client

import (
	"context"
	"fmt"
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/proto/gen/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type AuthClient struct {
	conn   *grpc.ClientConn
	client auth.AuthServiceClient
}

func NewAuthClient(authServiceURL string) (*AuthClient, error) {
	conn, err := grpc.Dial(authServiceURL, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to auth service: %w", err)
	}

	client := auth.NewAuthServiceClient(conn)
	
	return &AuthClient{
		conn:   conn,
		client: client,
	}, nil
}

func (ac *AuthClient) GetInstructorById(ctx context.Context, instructorID string) (*auth.Instructor, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req := &auth.GetInstructorByIdRequest{
		InstructorId: instructorID,
	}

	resp, err := ac.client.GetInstructorById(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get instructor: %w", err)
	}

	return resp.Instructor, nil
}

func (ac *AuthClient) GetInstructorsByIds(ctx context.Context, instructorIDs []string) ([]*auth.Instructor, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req := &auth.GetInstructorsByIdsRequest{
		InstructorIds: instructorIDs,
	}

	resp, err := ac.client.GetInstructorsByIds(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get instructors: %w", err)
	}

	return resp.Instructors, nil
}

func (ac *AuthClient) Close() error {
	return ac.conn.Close()
}
