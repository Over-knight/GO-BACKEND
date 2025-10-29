package server

import (
	"go-backend/internal/api"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(server *api.Server) *gin.Engine {
	r := gin.Default()

	// Public routes
	r.POST("/register", server.Register)
	r.POST("/login", server.Login)


	authorized := r.Group("/")
	authorized.Use(api.AuthMiddleware(server.Config.JWTSecret))
	{
	
		authorized.POST("/verify/nin", server.VerifyNIN)
		authorized.POST("/verify/bvn", server.VerifyBVN)
		authorized.POST("/verify/document", server.UploadDocument)
		
		
		authorized.GET("/verify/my-verifications", server.GetMyVerifications)
		
		
		authorized.GET("/verify/status/:id", server.GetVerificationStatus)
	}

	return r
}