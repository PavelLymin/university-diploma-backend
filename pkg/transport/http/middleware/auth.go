package middleware

import (
	"net/http"
	"strings"

	"github.com/PavelLymin/university-diploma-backend/pkg/authn"
	httperrors "github.com/PavelLymin/university-diploma-backend/pkg/transport/http"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	userIDContextKey    = "auth_user_id"
	sessionIDContextKey = "auth_session_id"
)

func JWTAuth(verifier authn.AccessTokenVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		if verifier == nil {
			c.AbortWithStatusJSON(
				http.StatusInternalServerError,
				httperrors.ErrorResponse{
					Code:    "auth_middleware_unavailable",
					Message: "authentication service is unavailable",
				},
			)
			return
		}

		parts := strings.Fields(c.GetHeader("Authorization"))

		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			abortUnauthorized(c)
			return
		}
		claims, err := verifier.ParseAccessToken(parts[1])
		if err != nil || !isValidClaims(claims) {
			abortUnauthorized(c)
			return
		}

		c.Set(userIDContextKey, claims.UserID)
		c.Set(sessionIDContextKey, claims.SessionID)

		c.Next()
	}
}

func abortUnauthorized(c *gin.Context) {
	c.AbortWithStatusJSON(
		http.StatusUnauthorized,
		httperrors.ErrorResponse{
			Code:    "unauthorized",
			Message: "missing or invalid access token",
		},
	)
}

func isValidClaims(claims *authn.AccessClaims) bool {
	return claims != nil &&
		claims.UserID != uuid.Nil &&
		claims.SessionID != uuid.Nil
}

func GetUserID(c *gin.Context) (uuid.UUID, bool) {
	if c == nil {
		return uuid.Nil, false
	}

	value, exists := c.Get(userIDContextKey)
	if !exists {
		return uuid.Nil, false
	}

	id, ok := value.(uuid.UUID)
	return id, ok && id != uuid.Nil
}

func GetSessionID(c *gin.Context) (uuid.UUID, bool) {
	if c == nil {
		return uuid.Nil, false
	}

	value, exists := c.Get(sessionIDContextKey)
	if !exists {
		return uuid.Nil, false
	}

	id, ok := value.(uuid.UUID)
	return id, ok && id != uuid.Nil
}
