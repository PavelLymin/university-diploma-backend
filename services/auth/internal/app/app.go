package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/PavelLymin/university-diploma-backend/pkg/authn"
	"github.com/PavelLymin/university-diploma-backend/pkg/postgres"
	"github.com/PavelLymin/university-diploma-backend/pkg/rdb"
	httpserver "github.com/PavelLymin/university-diploma-backend/pkg/server/http"
	"github.com/PavelLymin/university-diploma-backend/pkg/transport/http/middleware"

	usecase "github.com/PavelLymin/university-diploma-backend/services/auth/internal/application/use_case"
	"github.com/PavelLymin/university-diploma-backend/services/auth/internal/infrastructure/repository"
	postgressession "github.com/PavelLymin/university-diploma-backend/services/auth/internal/infrastructure/repository/postgres"
	redisotp "github.com/PavelLymin/university-diploma-backend/services/auth/internal/infrastructure/repository/redis"
	"github.com/PavelLymin/university-diploma-backend/services/auth/internal/infrastructure/security"
	"github.com/PavelLymin/university-diploma-backend/services/auth/internal/infrastructure/sms"
	"github.com/PavelLymin/university-diploma-backend/services/auth/internal/infrastructure/token"
	v1 "github.com/PavelLymin/university-diploma-backend/services/auth/internal/transport/http/v1"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

var (
	ErrAppNotInitialized = errors.New("application is not initialized")
)

type App struct {
	server       *httpserver.Server
	redisClient  *redis.Client
	postgresPool *pgxpool.Pool
	httpClient   *http.Client
	logger       *slog.Logger
}

func New() (*App, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	logger := slog.Default()

	// --------------------------------------------------
	// Infrastructure
	// --------------------------------------------------

	redisClient, err := initRedis(ctx)
	if err != nil {
		return nil, fmt.Errorf("initialize Redis: %w", err)
	}

	var pool *pgxpool.Pool
	resourcesTransferred := false

	// Закрываем уже созданные ресурсы при ошибке
	// на любом последующем этапе инициализации.
	defer func() {
		if resourcesTransferred {
			return
		}

		if pool != nil {
			pool.Close()
		}

		if redisClient != nil {
			if err := redisClient.Close(); err != nil {
				logger.Error(
					"failed to close Redis",
					slog.String("error", err.Error()),
				)
			}
		}
	}()

	pool, err = initPostgres(ctx)
	if err != nil {
		return nil, fmt.Errorf("initialize PostgreSQL: %w", err)
	}

	httpClient := &http.Client{
		Timeout: 10 * time.Second,
	}

	// --------------------------------------------------
	// Repositories
	// --------------------------------------------------

	otpRepository, err := redisotp.New(redisClient)
	if err != nil {
		return nil, fmt.Errorf("initialize OTP repository: %w", err)
	}

	sessionRepository, err := postgressession.New(pool)
	if err != nil {
		return nil, fmt.Errorf("initialize session repository: %w", err)
	}

	// --------------------------------------------------
	// OTP infrastructure
	// --------------------------------------------------

	otpDelivery, err := initOTPDelivery()
	if err != nil {
		return nil, fmt.Errorf("initialize OTP delivery: %w", err)
	}

	otpCrypto, err := initSecurity()
	if err != nil {
		return nil, fmt.Errorf("initialize OTP security: %w", err)
	}

	// --------------------------------------------------
	// OTP UseCase
	// --------------------------------------------------

	otpUseCase, err := initOTPUseCase(
		otpRepository,
		otpCrypto,
		otpDelivery,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("initialize OTP use case: %w", err)
	}

	// --------------------------------------------------
	// JWT + Token Service
	// --------------------------------------------------

	tokenService, jwtVerifier, err := initTokenDependencies()
	if err != nil {
		return nil, fmt.Errorf("initialize token dependencies: %w", err)
	}

	// --------------------------------------------------
	// Auth UseCase
	// --------------------------------------------------

	authUseCase, err := initAuthUseCase(
		otpUseCase,
		sessionRepository,
		tokenService,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("initialize auth use case: %w", err)
	}

	// --------------------------------------------------
	// HTTP Handler
	// --------------------------------------------------

	authHandler, err := v1.NewAuthHandler(
		authUseCase,
		otpUseCase,
		10*time.Second,
	)
	if err != nil {
		return nil, fmt.Errorf("initialize auth handler: %w", err)
	}

	// --------------------------------------------------
	// HTTP Server
	// --------------------------------------------------

	httpServer, err := initServer(
		authHandler,
		jwtVerifier,
		logger,
	)
	if err != nil {
		return nil, fmt.Errorf("initialize HTTP server: %w", err)
	}

	resourcesTransferred = true

	return &App{
		server:       httpServer,
		redisClient:  redisClient,
		postgresPool: pool,
		httpClient:   httpClient,
		logger:       logger,
	}, nil
}

// --------------------------------------------------
// Infrastructure initialization
// --------------------------------------------------

func initRedis(ctx context.Context) (*redis.Client, error) {
	cfg, err := rdb.NewConfig()
	if err != nil {
		return nil, fmt.Errorf("load Redis config: %w", err)
	}

	client, err := rdb.NewClient(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create Redis client: %w", err)
	}

	return client, nil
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

func initSecurity() (*security.Crypto, error) {
	cfg, err := security.NewConfig()
	if err != nil {
		return nil, fmt.Errorf("load security config: %w", err)
	}

	crypto, err := security.NewCrypto(cfg)
	if err != nil {
		return nil, fmt.Errorf("create OTP crypto: %w", err)
	}

	return crypto, nil
}

func initOTPDelivery() (sms.IOTPDelivery, error) {
	return &sms.OTPDelivery{}, nil
}

// --------------------------------------------------
// UseCase initialization
// --------------------------------------------------

func initOTPUseCase(
	r repository.IOTPRepository,
	crypt *security.Crypto,
	delivery sms.IOTPDelivery,
	clock usecase.Clock,
) (*usecase.OTPUseCase, error) {
	cfg, err := usecase.NewOTPConfig()
	if err != nil {
		return nil, fmt.Errorf("load OTP config: %w", err)
	}

	uc, err := usecase.NewOTPUseCase(
		r,
		crypt,
		delivery,
		clock,
		cfg,
	)
	if err != nil {
		return nil, fmt.Errorf("create OTP use case: %w", err)
	}

	return uc, nil
}

func initAuthUseCase(
	otpUC *usecase.OTPUseCase,
	sessionRepo repository.ISessionRepository,
	tokenService token.IService,
	clock usecase.Clock,
) (*usecase.AuthUseCase, error) {
	if otpUC == nil {
		return nil, errors.New("OTP use case is required")
	}

	cfg, err := usecase.NewAuthConfig()
	if err != nil {
		return nil, fmt.Errorf("load auth config: %w", err)
	}

	uc, err := usecase.NewAuthUseCase(
		*otpUC,
		sessionRepo,
		tokenService,
		clock,
		cfg,
	)
	if err != nil {
		return nil, fmt.Errorf("create auth use case: %w", err)
	}

	return uc, nil
}

// --------------------------------------------------
// Token initialization
// --------------------------------------------------

func initTokenDependencies() (
	token.IService,
	authn.AccessTokenVerifier,
	error,
) {
	signer, err := initJWTSigner()
	if err != nil {
		return nil, nil, fmt.Errorf("initialize JWT signer: %w", err)
	}

	verifier, err := initJWTVerifier()
	if err != nil {
		return nil, nil, fmt.Errorf("initialize JWT verifier: %w", err)
	}

	tokenService, err := token.NewService(signer)
	if err != nil {
		return nil, nil, fmt.Errorf("create token service: %w", err)
	}

	return tokenService, verifier, nil
}

// --------------------------------------------------
// HTTP initialization
// --------------------------------------------------

func initServer(
	authHandler *v1.AuthHandler,
	verifier authn.AccessTokenVerifier,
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
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	jwtAuth := middleware.JWTAuth(verifier)

	v1.NewRouter(
		router,
		authHandler,
		jwtAuth,
	)

	server, err := httpserver.New(cfg, router, logger)
	if err != nil {
		return nil, fmt.Errorf("create HTTP server: %w", err)
	}

	return server, nil
}

// --------------------------------------------------
// Application lifecycle
// --------------------------------------------------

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

	if a.httpClient != nil {
		a.httpClient.CloseIdleConnections()
	}

	if a.postgresPool != nil {
		a.postgresPool.Close()

		if a.logger != nil {
			a.logger.Info("PostgreSQL connection pool closed")
		}
	}

	if a.redisClient != nil {
		if err := a.redisClient.Close(); err != nil {
			if a.logger != nil {
				a.logger.Error(
					"failed to close Redis",
					slog.String("error", err.Error()),
				)
			}
		} else if a.logger != nil {
			a.logger.Info("Redis connection closed")
		}
	}
}
