package v1

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/PavelLymin/university-diploma-backend/pkg/transport/http/middleware"
	usecase "github.com/PavelLymin/university-diploma-backend/services/auth/internal/application/use_case"
	"github.com/PavelLymin/university-diploma-backend/services/auth/internal/domain"
	autherrors "github.com/PavelLymin/university-diploma-backend/services/auth/internal/transport/http"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var (
	ErrAuthUseCaseRequired = errors.New("Auth use case is required")
	ErrOTPUseCaseRequired  = errors.New("OTP use case is required")
	ErrInvalidRequestTTL   = errors.New("request TTL must be positive")
)

type AuthHandler struct {
	AuthUseCase    *usecase.AuthUseCase
	OTPUseCase     *usecase.OTPUseCase
	requestTimeout time.Duration
}

func NewAuthHandler(
	auc *usecase.AuthUseCase,
	ouc *usecase.OTPUseCase,
	ttl time.Duration,
) (*AuthHandler, error) {
	if auc == nil {
		return nil, ErrAuthUseCaseRequired
	}
	if ouc == nil {
		return nil, ErrOTPUseCaseRequired
	}
	if ttl <= 0 {
		return nil, ErrInvalidRequestTTL
	}

	return &AuthHandler{
		AuthUseCase:    auc,
		OTPUseCase:     ouc,
		requestTimeout: ttl,
	}, nil
}

func (h *AuthHandler) CreateChallenge(c *gin.Context) {
	var req domain.CreateChallengeRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		autherrors.WriteError(c, err)
		return
	}

	ctx, cancel := h.requestContext(c)
	defer cancel()

	result, err := h.OTPUseCase.CreateChallenges(ctx, req)
	if err != nil {
		autherrors.WriteError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}

func (h *AuthHandler) VerifyAndConsume(c *gin.Context) {
	var req domain.VerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		autherrors.WriteError(c, err)
		return
	}
	challangeID, err := uuid.Parse(c.Param("challenge_id"))
	if err != nil {
		autherrors.WriteError(c, err)
		return
	}

	ctx, cancel := h.requestContext(c)
	defer cancel()

	result, err := h.AuthUseCase.Authenticate(ctx, challangeID, req)
	if err != nil {
		autherrors.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *AuthHandler) ResendChallenge(c *gin.Context) {
	var req domain.ResendChallengeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		autherrors.WriteError(c, err)
		return
	}

	ctx, cancel := h.requestContext(c)
	defer cancel()

	result, err := h.OTPUseCase.ResendChallenge(ctx, req)
	if err != nil {
		autherrors.WriteError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req domain.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		autherrors.WriteError(c, err)
		return
	}

	ctx, cancel := h.requestContext(c)
	defer cancel()

	result, err := h.AuthUseCase.Refresh(ctx, req)
	if err != nil {
		autherrors.WriteError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	sessionID, ok := middleware.GetSessionID(c)
	if !ok {
		autherrors.WriteError(c, domain.ErrSessionRequired)
		return
	}

	ctx, cancel := h.requestContext(c)
	defer cancel()

	err := h.AuthUseCase.Logout(ctx, sessionID)
	if err != nil {
		autherrors.WriteError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) requestContext(
	c *gin.Context,
) (context.Context, context.CancelFunc) {
	return context.WithTimeout(
		c.Request.Context(),
		h.requestTimeout,
	)
}
