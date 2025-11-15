package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/m1ll3r1337/AvitoPRService/config"
	"github.com/m1ll3r1337/AvitoPRService/internal/http/handler"
	"go.uber.org/zap"
)

type Store interface {
}
type Server struct {
	httpServer    *http.Server
	config        config.Config
	logger        *zap.Logger
	router        *gin.Engine
	healthHandler *handler.HealthHandler
}

func NewServer(
	config config.Config,
	logger *zap.Logger,
	healthHandler *handler.HealthHandler,
) *Server {
	server := &Server{
		config:        config,
		logger:        logger,
		healthHandler: healthHandler,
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
	s.router.GET("/health", s.healthHandler.Check)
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
