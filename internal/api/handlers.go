package api

import (
	"go-backend/internal/auth"
	"go-backend/internal/config"
	"go-backend/internal/db"
	"go-backend/internal/store"
	"go-backend/internal/util"
	"github.com/gin-gonic/gin"
)

// Server holds all dependencies for API handlers
type Server struct {
	Store  *store.Store
	Config *config.Config
}

// NewServer creates a new Server instance
func NewServer(store *store.Store, cfg *config.Config) *Server {
	return &Server{
		Store:  store,
		Config: cfg,
	}
}

type RegisterRequest struct {
	Email   string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

func (s *Server) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	hashedPassword, err := util.HashPassword(req.Password)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to hash password"})
		return
	}
	user, err := s.Store.CreateUser(c, db.CreateUserParams{
		Email:        req.Email,
		PasswordHash: hashedPassword,
	})
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to create user"})
	return
	}

	token, err := auth.GenerateToken(user.ID.String(), user.Email, s.Config.JWTSecret)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(201, gin.H{
		"user": user,
		"token": token,
	})
}


//login
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

func (s *Server) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	user, err := s.Store.GetUserByEmail(c, req.Email)
	if err != nil {
		c.JSON(401, gin.H{"error": "Invalid Email or Password"})
		return
	}

	if err := util.CheckPassword(user.PasswordHash, req.Password); err != nil {
		c.JSON(401, gin.H{"error": "Invalid Email or Password"})
		return
	}

	token, err := auth.GenerateToken(user.ID.String(), user.Email, s.Config.JWTSecret)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(200, gin.H{
		"user": user,
		"token": token,
	})
}