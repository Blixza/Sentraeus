package grpcclient

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gitlab.crja72.ru/11-go/sentraeus/shared/contract"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type MonitoringServiceClient struct {
	conn   *grpc.ClientConn
	client contract.MonitoringServiceClient
}

type Service struct {
	ID             string
	Name           string
	URL            string
	Method         string
	ExpectedStatus int
	Interval       int
	RetryCount     int
	Timeout        int
	Active         bool
}

type ListServicesInProjectResponse struct {
	Services []Service
}

type MonitoringGRPC interface {
	ListServicesInProject(ctx context.Context, projectID uuid.UUID) ([]Service, error)
}

func NewMonitoringServiceClient(addr string) (*MonitoringServiceClient, error) {
	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create grpc connection: %w", err)
	}

	client := contract.NewMonitoringServiceClient(conn)

	return &MonitoringServiceClient{
		conn:   conn,
		client: client,
	}, nil
}

func (c *MonitoringServiceClient) ListServicesInProject(ctx context.Context, projectID uuid.UUID) ([]Service, error) {
	res, err := c.client.ListServicesInProject(ctx, &contract.ListServicesInProjectRequest{ProjectId: projectID.String()})
	if err != nil {
		return nil, fmt.Errorf("failed to list services in project: %w", err)
	}

	var services []Service
	for _, s := range res.GetServices() {
		services = append(services, Service{
			ID:             s.GetId(),
			Name:           s.GetName(),
			URL:            s.GetUrl(),
			Method:         s.GetMethod(),
			ExpectedStatus: int(s.GetExpectedStatus()),
			Interval:       int(s.GetInterval()),
			RetryCount:     int(s.GetRetryCount()),
			Timeout:        int(s.GetTimeout()),
			Active:         s.GetActive(),
		})
	}

	return services, nil
}

func (c *MonitoringServiceClient) Shutdown(ctx context.Context) error {
	if c.conn == nil {
		return nil
	}

	return c.conn.Close()
}
