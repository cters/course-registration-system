package client

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type CourseClient struct {
	conn   *grpc.ClientConn
	client course.CourseServiceClient
}

func NewCourseClient(authServiceURL string) (*CourseClient, error) {
	conn, err := grpc.Dial(authServiceURL, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to auth service: %w", err)
	}

	client := course.NewCourseServiceClient(conn)
	
	return &CourseClient{
		conn:   conn,
		client: client,
	}, nil
}

func (cc *CourseClient) GetFullCourseInfoById(ctx context.Context, req *course.GetCourseByIdRequest, opts ...grpc.CallOption) (*course.GetCourseByIdResponse, error) {
	panic("implement me")
}

func (cc *CourseClient) GetClassDetails(ctx context.Context, req *course.GetClassDetailsRequest, opts ...grpc.CallOption) (*course.GetClassDetailsResponse, error) {
	panic("implement me")
}

func (cc *CourseClient) GetSchedulesByClassIDs(ctx context.Context, req *course.GetSchedulesByClassIDsRequest, opts ...grpc.CallOption) (*course.GetSchedulesByClassIDsResponse, error) {
	return cc.client.GetSchedulesByClassIDs(ctx, req, opts...)
}

func (cc *CourseClient) Close() error {
	return cc.conn.Close()
}
