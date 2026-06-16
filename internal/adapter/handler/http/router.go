package handler

import "github.com/gin-gonic/gin"

func SetupRouter(h *UserHandler, jwtSecret string) *gin.Engine {
	r := gin.New()
	r.Use(LoggingMiddleware(), gin.Recovery())

	auth := r.Group("/auth")
	{
		auth.POST("/register", h.Register)
		auth.POST("/login", h.Login)
	}

	users := r.Group("/users")
	users.Use(JWTMiddleware(jwtSecret))
	{
		users.POST("", h.CreateUser)
		users.POST("/bulk", h.CreateUsers)
		users.GET("", h.ListUsers)
		users.GET("/:id", h.GetUser)
		users.PUT("/:id", h.UpdateUser)
		users.DELETE("/:id", h.DeleteUser)
	}

	return r
}
