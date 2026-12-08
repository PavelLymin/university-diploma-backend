package usererrors

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	httperrors "github.com/PavelLymin/university-diploma-backend/pkg/transport/http"
	usecase "github.com/PavelLymin/university-diploma-backend/services/users/internal/application/use_case"
	"github.com/PavelLymin/university-diploma-backend/services/users/internal/domain"
	"github.com/gin-gonic/gin"
)

func MapUserError(err error) (int, httperrors.ErrorResponse) {
	if err == nil {
		return http.StatusInternalServerError, httperrors.ErrorResponse{
			Code:    "internal_server_error",
			Message: "internal server error",
		}
	}

	switch {
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		return http.StatusBadRequest, httperrors.ErrorResponse{
			Code:    "invalid_request_body",
			Message: "invalid request body",
			Details: errorDetails("", "provide a valid JSON request body"),
		}

	case isJSONDecodeError(err):
		return http.StatusBadRequest, httperrors.ErrorResponse{
			Code:    "invalid_request_body",
			Message: "invalid request body",
			Details: jsonErrorDetails(err),
		}

	case errors.Is(err, domain.ErrUserNotFound):
		return http.StatusNotFound, httperrors.ErrorResponse{
			Code:    "user_not_found",
			Message: "user not found",
		}

	case errors.Is(err, domain.ErrUserAlreadyExists):
		return http.StatusConflict, httperrors.ErrorResponse{
			Code:    "user_already_exists",
			Message: "user already exists",
			Details: errorDetails("phone_number", "a user with this phone number already exists"),
		}

	case errors.Is(err, domain.ErrInvalidUserPhoneNumber):
		return http.StatusUnprocessableEntity, httperrors.ErrorResponse{
			Code:    "invalid_phone_number",
			Message: "invalid phone number",
			Details: errorDetails("phone_number", "must be a valid phone number in E.164 format"),
		}

	case errors.Is(err, domain.ErrInvalidUserFullName):
		return http.StatusUnprocessableEntity, httperrors.ErrorResponse{
			Code:    "invalid_full_name",
			Message: "invalid full name",
			Details: errorDetails("full_name", "must be non-empty, contain no control characters, and be at most 255 characters"),
		}

	case errors.Is(err, domain.ErrUserFullNameRequired):
		return http.StatusUnprocessableEntity, httperrors.ErrorResponse{
			Code:    "invalid_full_name",
			Message: "invalid full name",
			Details: errorDetails("full_name", "must not be null"),
		}

	case errors.Is(err, domain.ErrInvalidUserPhotoURL):
		return http.StatusUnprocessableEntity, httperrors.ErrorResponse{
			Code:    "invalid_photo_url",
			Message: "invalid photo URL",
			Details: errorDetails("photo_url", "must be an absolute HTTP or HTTPS URL"),
		}

	case errors.Is(err, domain.ErrInvalidUserID):
		return http.StatusBadRequest, httperrors.ErrorResponse{
			Code:    "invalid_user_id",
			Message: "invalid user ID",
			Details: errorDetails("id", "must be a valid UUID"),
		}

	case errors.Is(err, domain.ErrEmptyUserID),
		errors.Is(err, usecase.ErrUserIDRequired):
		return http.StatusBadRequest, httperrors.ErrorResponse{
			Code:    "user_id_required",
			Message: "user ID is required",
			Details: errorDetails("id", "must not be empty"),
		}

	case errors.Is(err, domain.ErrInvalidUserStatus):
		return http.StatusUnprocessableEntity, httperrors.ErrorResponse{
			Code:    "invalid_user_status",
			Message: "invalid user status",
			Details: errorDetails("status", "must be active or blocked"),
		}

	case errors.Is(err, domain.ErrInvalidUserRole):
		return http.StatusUnprocessableEntity, httperrors.ErrorResponse{
			Code:    "invalid_user_role",
			Message: "invalid user role",
			Details: errorDetails("role", "must be admin, manager, or worker"),
		}

	case errors.Is(err, domain.ErrUserBlocked):
		return http.StatusForbidden, httperrors.ErrorResponse{
			Code:    "user_blocked",
			Message: "user is blocked",
			Details: errorDetails("status", "blocked users cannot perform this action"),
		}

	case errors.Is(err, usecase.ErrEmptyPatch):
		return http.StatusBadRequest, httperrors.ErrorResponse{
			Code:    "empty_patch",
			Message: "at least one field must be provided",
			Details: errorDetails("", "provide at least one of full_name or photo_url"),
		}

	default:
		status, response := httperrors.MapError(err)
		return status, response
	}
}

func isJSONDecodeError(err error) bool {
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	return errors.As(err, &syntaxErr) || errors.As(err, &typeErr)
}

func jsonErrorDetails(err error) *httperrors.Details {
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) && typeErr.Field != "" {
		return errorDetails(typeErr.Field, "has an invalid JSON value type")
	}
	return errorDetails("", "provide a valid JSON request body with the expected field types")
}

func errorDetails(field, message string) *httperrors.Details {
	return &httperrors.Details{
		Field:   field,
		Message: message,
	}
}

func WriteError(c *gin.Context, err error) {
	status, response := MapUserError(err)
	c.AbortWithStatusJSON(status, response)
}

func WriteUnauthorized(c *gin.Context) {
	c.AbortWithStatusJSON(
		http.StatusUnauthorized,
		httperrors.ErrorResponse{
			Code:    "unauthorized",
			Message: "authentication required",
		},
	)
}
