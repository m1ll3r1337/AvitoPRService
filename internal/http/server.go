package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/m1ll3r1337/AvitoPRService/config"
	"github.com/m1ll3r1337/AvitoPRService/internal/http/handler"
	"github.com/m1ll3r1337/AvitoPRService/internal/http/middleware"
	"go.uber.org/zap"
)

type Server struct {
	httpServer    *http.Server
	config        config.Config
	logger        *zap.Logger
	router        *gin.Engine
	healthHandler *handler.HealthHandler
	teamHandler   *handler.TeamHandler
	userHandler   *handler.UserHandler
	prHandler     *handler.PullRequestHandler
}

func NewServer(
	config config.Config,
	logger *zap.Logger,
	healthHandler *handler.HealthHandler,
	teamHandler *handler.TeamHandler,
	userHandler *handler.UserHandler,
	prHandler *handler.PullRequestHandler,
) *Server {
	server := &Server{
		config:        config,
		logger:        logger,
		healthHandler: healthHandler,
		teamHandler:   teamHandler,
		userHandler:   userHandler,
		prHandler:     prHandler,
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

	s.router.POST("/team/add", s.teamHandler.CreateTeam)
	s.router.GET("/team/get", s.teamHandler.GetTeamWithMembers)

	s.router.POST("/users/setIsActive", s.userHandler.SetUserIsActive)
	s.router.GET("/users/getReview", s.userHandler.GetUserPRs)

	s.router.POST("/pullRequest/create", s.prHandler.CreatePRWithAutoAssign)
	s.router.POST("/pullRequest/merge", s.prHandler.MergePR)
	s.router.POST("/pullRequest/reassign", s.prHandler.ReassignPR)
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
