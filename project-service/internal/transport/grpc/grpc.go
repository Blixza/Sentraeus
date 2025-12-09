// Package grpctransport provides grpc transport for the project service.
package grpctransport

import (
	"context"
	"fmt"
	"net"

	"github.com/google/uuid"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/service"
	"gitlab.crja72.ru/11-go/sentraeus/shared/contract"
	"gitlab.crja72.ru/11-go/sentraeus/shared/logger"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Server is a grpc server.
type Server struct {
	contract.UnimplementedProjectMonitoringServiceServer

	projectService service.ProjectService
	grpcServer     *grpc.Server
}

// NewServer creates a new grpc server.
func NewServer(projectService service.ProjectService) *Server {
	//nolint:exhaustruct
	return &Server{
		projectService: projectService,
	}
}

// ExistsUserInProject checks if a user is a member of a project.
func (s *Server) ExistsUserInProject(
	ctx context.Context,
	req *contract.ExistsUserInProjectRequest,
) (*contract.ExistsUserInProjectResponse, error) {
	projectID, err := uuid.Parse(req.GetProjectId())
	if err != nil {
		return nil, status.Errorf(
			codes.InvalidArgument,
			"invalid project id: %s",
			err.Error(),
		)
	}

	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Errorf(
			codes.InvalidArgument,
			"invalid user id: %s",
			err.Error(),
		)
	}

	member, err := s.projectService.GetMember(ctx, projectID, userID)
	if err != nil {
		return nil, status.Errorf(
			codes.Internal,
			"failed to get member: %s",
			err.Error(),
		)
	}

	return &contract.ExistsUserInProjectResponse{
		Exists: member.UserID != uuid.Nil,
		Role:   member.Role,
	}, nil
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
	contract.RegisterProjectMonitoringServiceServer(grpcServer, s)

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
