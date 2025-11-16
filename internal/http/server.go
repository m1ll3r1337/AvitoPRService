package http

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/m1ll3r1337/AvitoPRService/config"
	"github.com/m1ll3r1337/AvitoPRService/internal/http/handler"
	"github.com/m1ll3r1337/AvitoPRService/internal/http/middleware"
	"github.com/m1ll3r1337/AvitoPRService/internal/token"
	"go.uber.org/zap"
)

type Server struct {
	httpServer    *http.Server
	config        config.Config
	logger        *zap.Logger
	router        *gin.Engine
	tokenMaker    *token.PasetoMaker
	healthHandler *handler.HealthHandler
	teamHandler   *handler.TeamHandler
	userHandler   *handler.UserHandler
	prHandler     *handler.PullRequestHandler
	tokenHandler  *handler.TokenHandler
}

func NewServer(
	config config.Config,
	logger *zap.Logger,
	tokenMaker *token.PasetoMaker,
	healthHandler *handler.HealthHandler,
	teamHandler *handler.TeamHandler,
	userHandler *handler.UserHandler,
	prHandler *handler.PullRequestHandler,
	tokenHandler *handler.TokenHandler,
) *Server {
	server := &Server{
		config:        config,
		logger:        logger,
		healthHandler: healthHandler,
		teamHandler:   teamHandler,
		userHandler:   userHandler,
		prHandler:     prHandler,
		tokenMaker:    tokenMaker,
		tokenHandler:  tokenHandler,
	}

	server.setupRouter()
	server.httpServer = &http.Server{
		Addr:    server.config.ServerAddress,
		Handler: server.router,
	}

	return server
}

func (s *Server) setupRouter() {
	r := gin.Default()
	s.router = r
	s.setupGinMode()
	s.setupRoutes()
}

func (s *Server) setupRoutes() {
	s.router.Use(gin.Recovery(), middleware.ErrorHandler(s.logger))

	s.router.GET("/health", s.healthHandler.Check)
	s.router.GET("/token/admin", s.tokenHandler.CreateAdminToken)
	s.router.POST("/team/add", s.teamHandler.CreateTeam)

	protected := s.router.Group("/")
	protected.Use(middleware.AuthMiddleware(s.tokenMaker))

	protected.GET("/team/get", s.teamHandler.GetTeamWithMembers)

	protected.POST("/users/setIsActive", s.userHandler.SetUserIsActive)
	protected.GET("/users/getReview", s.userHandler.GetUserPRs)

	protected.POST("/pullRequest/create", s.prHandler.CreatePRWithAutoAssign)
	protected.POST("/pullRequest/merge", s.prHandler.MergePR)
	protected.POST("/pullRequest/reassign", s.prHandler.ReassignPR)
}

func (s *Server) setupGinMode() {
	switch s.config.Environment {
	case "production":
		gin.SetMode(gin.ReleaseMode)
	case "staging":
		gin.SetMode(gin.TestMode)
	default:
		gin.SetMode(gin.DebugMode)
	}
}

func (s *Server) Run() error {
	s.logger.Info("Starting server", zap.String("address", s.config.ServerAddress))
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}
