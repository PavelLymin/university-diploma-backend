package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/PavelLymin/university-diploma-backend/pkg/postgres"
	httpserver "github.com/PavelLymin/university-diploma-backend/pkg/server/http"
	"github.com/PavelLymin/university-diploma-backend/pkg/transport/http/middleware"

	usecase "github.com/PavelLymin/university-diploma-backend/services/users/internal/application/use_case"
	userspostgres "github.com/PavelLymin/university-diploma-backend/services/users/internal/infrastructure/repository/postgres"
	v1 "github.com/PavelLymin/university-diploma-backend/services/users/internal/transport/http/v1"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrAppNotInitialized = errors.New("application is not initialized")

type App struct {
	server       *httpserver.Server
	postgresPool *pgxpool.Pool
	logger       *slog.Logger
}

func New() (*App, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	logger := slog.Default()

	pool, err := initPostgres(ctx)
	if err != nil {
		return nil, fmt.Errorf("initialize PostgreSQL: %w", err)
	}

	resourcesTransferred := false
	defer func() {
		if !resourcesTransferred {
			pool.Close()
		}
	}()

	userRepository, err := userspostgres.New(pool)
	if err != nil {
		return nil, fmt.Errorf("initialize users repository: %w", err)
	}

	userUseCase, err := usecase.NewUserUseCase(userRepository, nil)
	if err != nil {
		return nil, fmt.Errorf("initialize users use case: %w", err)
	}

	userHandler, err := v1.NewUserHandler(userUseCase, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("initialize users handler: %w", err)
	}

	server, err := initServer(userHandler, logger)
	if err != nil {
		return nil, fmt.Errorf("initialize HTTP server: %w", err)
	}

	resourcesTransferred = true
	return &App{
		server:       server,
		postgresPool: pool,
		logger:       logger,
	}, nil
}

func initPostgres(ctx context.Context) (*pgxpool.Pool, error) {
	cfg, err := postgres.NewConfig()
	if err != nil {
		return nil, fmt.Errorf("load PostgreSQL config: %w", err)
	}

	pool, err := postgres.New(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create PostgreSQL pool: %w", err)
	}

	return pool, nil
}

func initServer(
	userHandler *v1.UserHandler,
	logger *slog.Logger,
) (*httpserver.Server, error) {
	cfg, err := httpserver.NewConfig()
	if err != nil {
		return nil, fmt.Errorf("load HTTP config: %w", err)
	}

	router := gin.New()
	router.Use(
		gin.Recovery(),
		middleware.RequestID(),
		middleware.SecurityHeaders(),
		middleware.Logger(logger),
	)
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	v1.NewRouter(router, userHandler, nil)

	server, err := httpserver.New(cfg, router, logger)
	if err != nil {
		return nil, fmt.Errorf("create HTTP server: %w", err)
	}

	return server, nil
}

func (a *App) Run() error {
	if a == nil || a.server == nil {
		return ErrAppNotInitialized
	}
	return a.server.Run()
}

func (a *App) Stop() {
	if a == nil {
		return
	}
	if a.logger != nil {
		a.logger.Info("closing application resources")
	}
	if a.postgresPool != nil {
		a.postgresPool.Close()
		if a.logger != nil {
			a.logger.Info("PostgreSQL connection pool closed")
		}
	}
}
