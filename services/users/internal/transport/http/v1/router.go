package v1

import "github.com/gin-gonic/gin"

func NewRouter(
	engine *gin.Engine,
	h *UserHandler,
	jwtMiddleware gin.HandlerFunc,
) {
	v1Group := engine.Group("/api/v1")
	{
		users := v1Group.Group("/users")
		{
			users.POST("", h.CreateUser)
			users.GET("", h.GetUserByPhoneNumber)
			users.GET("/me", jwtMiddleware, h.GetMe)
			users.PATCH("/me", jwtMiddleware, h.PatchMe)
			users.GET("/:id", h.GetUserByID)
		}
	}
}
