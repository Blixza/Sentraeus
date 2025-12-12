package grpcclient

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gitlab.crja72.ru/11-go/sentraeus/shared/contract"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type ExistsUserInProjectRequest struct {
	ProjectID uuid.UUID
	UserID    uuid.UUID
}

type ExistsUserInProjectResponse struct {
	Exists bool
	Role   string
}

type ProjectMonitoringGRPC interface {
	ExistsUserInProject(ctx context.Context, req ExistsUserInProjectRequest) (ExistsUserInProjectResponse, error)
}

type ProjectMonitoringServiceClient struct {
	conn   *grpc.ClientConn
	client contract.ProjectMonitoringServiceClient
}

func NewProjectMonitoringServiceClient(addr string) (*ProjectMonitoringServiceClient, error) {
	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create grpc connection: %w", err)
	}

	client := contract.NewProjectMonitoringServiceClient(conn)

	return &ProjectMonitoringServiceClient{
		conn:   conn,
		client: client,
	}, nil
}

func (c *ProjectMonitoringServiceClient) ExistsUserInProjectRequest(ctx context.Context, req ExistsUserInProjectRequest) (ExistsUserInProjectResponse, error) {
	res, err := c.client.ExistsUserInProject(ctx, &contract.ExistsUserInProjectRequest{
		UserId:    req.UserID.String(),
		ProjectId: req.UserID.String(),
	})
	if err != nil {
		return ExistsUserInProjectResponse{}, fmt.Errorf("failed to exists user in project: %w", err)
	}

	return ExistsUserInProjectResponse{
		Exists: res.Exists,
		Role:   res.Role,
	}, nil
}

func (c *ProjectMonitoringServiceClient) Shutdown(ctx context.Context) error {
	if c.conn == nil {
		return nil
	}

	return c.conn.Close()
}
