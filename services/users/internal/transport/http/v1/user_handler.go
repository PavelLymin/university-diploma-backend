package v1

import (
	"context"
	"errors"
	"net/http"
	"time"

	usecase "github.com/PavelLymin/university-diploma-backend/services/users/internal/application/use_case"
	"github.com/PavelLymin/university-diploma-backend/services/users/internal/domain"
	usererrors "github.com/PavelLymin/university-diploma-backend/services/users/internal/transport/http"
	"github.com/PavelLymin/university-diploma-backend/services/users/internal/transport/http/v1/request"
	"github.com/PavelLymin/university-diploma-backend/services/users/internal/transport/http/v1/response"

	httpmiddleware "github.com/PavelLymin/university-diploma-backend/pkg/transport/http/middleware"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var (
	ErrUserUseCaseRequired = errors.New("user use case is required")
	ErrInvalidRequestTTL   = errors.New("request TTL must be positive")
)

type UserHandler struct {
	userUseCase    *usecase.UserUseCase
	requestTimeout time.Duration
}

func NewUserHandler(
	uc *usecase.UserUseCase,
	ttl time.Duration,
) (*UserHandler, error) {
	if uc == nil {
		return nil, ErrUserUseCaseRequired
	}

	if ttl <= 0 {
		return nil, ErrInvalidRequestTTL
	}

	return &UserHandler{
		userUseCase:    uc,
		requestTimeout: ttl,
	}, nil
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var req request.CreateUserDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		usererrors.WriteError(c, err)
		return
	}

	ctx, cancel := h.requestContext(c)
	defer cancel()

	result, err := h.userUseCase.CreateUser(ctx, domain.CreateUserRequest{
		PhoneNumber: req.PhoneNumber,
		FullName:    req.FullName,
		PhotoURL:    req.PhotoURL,
	})
	if err != nil {
		usererrors.WriteError(c, err)
		return
	}

	c.JSON(http.StatusCreated, response.NewUserDTO(result))
}

func (h *UserHandler) GetUserByID(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		usererrors.WriteError(c, domain.ErrInvalidUserID)
		return
	}

	ctx, cancel := h.requestContext(c)
	defer cancel()

	result, err := h.userUseCase.GetUserByID(ctx, userID)
	if err != nil {
		usererrors.WriteError(c, err)
		return
	}

	c.JSON(http.StatusOK, response.NewUserDTO(result))
}

func (h *UserHandler) GetUserByPhoneNumber(c *gin.Context) {
	phoneNumber := c.Query("phone_number")

	ctx, cancel := h.requestContext(c)
	defer cancel()

	result, err := h.userUseCase.GetUserByPhoneNumber(
		ctx,
		phoneNumber,
	)
	if err != nil {
		usererrors.WriteError(c, err)
		return
	}

	c.JSON(http.StatusOK, response.NewUserDTO(result))
}
func (h *UserHandler) GetMe(c *gin.Context) {
	userID, ok := httpmiddleware.GetUserID(c)
	if !ok {
		usererrors.WriteUnauthorized(c)
		return
	}

	ctx, cancel := h.requestContext(c)
	defer cancel()

	result, err := h.userUseCase.GetUserByID(ctx, userID)
	if err != nil {
		usererrors.WriteError(c, err)
		return
	}

	c.JSON(http.StatusOK, response.NewUserDTO(result))
}

func (h *UserHandler) PatchMe(c *gin.Context) {
	userID, ok := httpmiddleware.GetUserID(c)
	if !ok {
		usererrors.WriteUnauthorized(c)
		return
	}

	var req request.PatchUserDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		usererrors.WriteError(c, err)
		return
	}

	input := domain.PatchUserRequest{
		FullName: req.FullName,
		PhotoURL: req.PhotoURL,
	}

	ctx, cancel := h.requestContext(c)
	defer cancel()

	result, err := h.userUseCase.PatchUser(
		ctx,
		userID,
		input,
	)
	if err != nil {
		usererrors.WriteError(c, err)
		return
	}

	c.JSON(http.StatusOK, response.NewUserDTO(result))
}

func (h *UserHandler) requestContext(
	c *gin.Context,
) (context.Context, context.CancelFunc) {
	return context.WithTimeout(
		c.Request.Context(),
		h.requestTimeout,
	)
}
