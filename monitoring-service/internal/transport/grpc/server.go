package grpctransport

import (
	"context"
	"fmt"
	"monitoring_service/internal/domain/service"
	"net"

	"github.com/google/uuid"
	"gitlab.crja72.ru/11-go/sentraeus/shared/contract"
	"gitlab.crja72.ru/11-go/sentraeus/shared/logger"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Server is a grpc server.
type Server struct {
	contract.UnimplementedMonitoringServiceServer

	monitoringService service.ServicesRepository
	grpcServer        *grpc.Server
}

// ListServicesInProject implements [contract.MonitoringServiceServer].
func (s *Server) ListServicesInProject(ctx context.Context, req *contract.ListServicesInProjectRequest) (*contract.ListServicesInProjectResponse, error) {
	projectID, err := uuid.Parse(req.GetProjectId())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid project id: %s", err.Error())
	}

	services, err := s.monitoringService.GetAllServicesInProject(ctx, projectID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get services: %s", err.Error())
	}

	res := make([]*contract.Service, len(services))
	for i, s := range services {
		res[i] = &contract.Service{
			Id:             s.ID.String(),
			Name:           s.Name,
			Url:            s.URL,
			Method:         s.Method,
			ExpectedStatus: int32(s.ExpectedStatus),
			Interval:       int32(s.Interval),
			RetryCount:     int32(s.RetryCount),
			Timeout:        int32(s.Timeout),
			Active:         s.Active,
		}
	}

	return &contract.ListServicesInProjectResponse{
		Services: res,
	}, nil
}

// NewServer creates a new grpc server.
func NewServer(monitoringService service.ServicesRepository) *Server {
	//nolint:exhaustruct
	return &Server{
		monitoringService: monitoringService,
	}
}

// Run runs the grpc server.
func (s *Server) Run(ctx context.Context, addr string) error {
	log := logger.FromCtx(ctx)

	//nolint:exhaustruct
	listenerConfig := net.ListenConfig{
		KeepAlive: 0,
	}

	lis, err := listenerConfig.Listen(ctx, "tcp", addr)
	if err != nil {
		log.Error("failed to listen", zap.Error(err))

		return fmt.Errorf("failed to listen: %w", err)
	}

	grpcServer := grpc.NewServer()
	s.grpcServer = grpcServer
	contract.RegisterMonitoringServiceServer(grpcServer, s)

	go func() {
		err = grpcServer.Serve(lis)
		if err != nil {
			log.Error("failed to serve", zap.Error(err))
		}
	}()

	log.Info("grpc server started", zap.String("addr", addr))

	return nil
}

// Shutdown gracefully shuts down the grpc server.
func (s *Server) Shutdown(ctx context.Context) error {
	log := logger.FromCtx(ctx)

	log.Info("shutting down grpc server gracefully")

	s.grpcServer.GracefulStop()

	log.Info("grpc server stopped")

	return nil
}
