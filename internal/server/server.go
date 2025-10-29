package server

import (
	"go-backend/internal/api"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(server *api.Server) *gin.Engine {
	r := gin.Default()

	r.POST("/register", server.Register)
	r.POST("/login", server.Login)

	// Protected routes (TODO: Implement GetProfile/UpdateProfile handlers)
	// authorized := r.Group("/")
	// authorized.Use(api.AuthMiddleware(server.Config.JWTSecret))
	// {
	// 	authorized.GET("/profile", server.GetProfile)
	// 	authorized.PUT("/profile", server.UpdateProfile)
	// }

	return r
}