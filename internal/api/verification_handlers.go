package api

import (
	"database/sql"
	"net/http"
	"time"

	"go-backend/internal/db"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)


type NINVerificationRequest struct {
	NIN         string `json:"nin" binding:"required"`
	FirstName   string `json:"first_name" binding:"required"`
	LastName    string `json:"last_name" binding:"required"`
	DateOfBirth string `json:"date_of_birth" binding:"required"`
}


type BVNVerificationRequest struct {
	BVN         string `json:"bvn" binding:"required"`
	FirstName   string `json:"first_name" binding:"required"`
	LastName    string `json:"last_name" binding:"required"`
	DateOfBirth string `json:"date_of_birth" binding:"required"`
	PhoneNumber string `json:"phone_number"`
}


type DocumentUploadRequest struct {
	DocumentType   string `json:"document_type" binding:"required"`
	DocumentNumber string `json:"document_number"`
	FileURL        string `json:"file_url" binding:"required"`
}


func (s *Server) VerifyNIN(c *gin.Context) {
	var req NINVerificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}


	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	userUUID, err := uuid.Parse(userID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}


	dob, err := time.Parse("2006-01-02", req.DateOfBirth)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format, use YYYY-MM-DD"})
		return
	}


	verification, err := s.Store.CreateNINVerification(c.Request.Context(), db.CreateNINVerificationParams{
		UserID:      userUUID,
		Nin:         req.NIN,
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		DateOfBirth: sql.NullTime{Time: dob, Valid: true},
		Status:      "pending",
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create verification"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "NIN verification submitted successfully",
		"verification": verification,
	})
}


func (s *Server) VerifyBVN(c *gin.Context) {
	var req BVNVerificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}


	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	userUUID, err := uuid.Parse(userID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	
	dob, err := time.Parse("2006-01-02", req.DateOfBirth)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format, use YYYY-MM-DD"})
		return
	}


	verification, err := s.Store.CreateBVNVerification(c.Request.Context(), db.CreateBVNVerificationParams{
		UserID:      userUUID,
		Bvn:         req.BVN,
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		DateOfBirth: sql.NullTime{Time: dob, Valid: true},
		PhoneNumber: sql.NullString{String: req.PhoneNumber, Valid: req.PhoneNumber != ""},
		Status:      "pending",
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create verification"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "BVN verification submitted successfully",
		"verification": verification,
	})
}


func (s *Server) UploadDocument(c *gin.Context) {
	var req DocumentUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	userUUID, err := uuid.Parse(userID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	document, err := s.Store.CreateDocument(c.Request.Context(), db.CreateDocumentParams{
		UserID:         userUUID,
		DocumentType:   req.DocumentType,
		DocumentNumber: sql.NullString{String: req.DocumentNumber, Valid: req.DocumentNumber != ""},
		FileUrl:        req.FileURL,
		Status:         "pending",
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to upload document"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Document uploaded successfully",
		"document": document,
	})
}


func (s *Server) GetMyVerifications(c *gin.Context) {
	
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	userUUID, err := uuid.Parse(userID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	
	ninVerifications, err := s.Store.ListNINVerifications(c.Request.Context(), userUUID)
	if err != nil && err != sql.ErrNoRows {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch NIN verifications"})
		return
	}


	bvnVerifications, err := s.Store.ListBVNVerifications(c.Request.Context(), userUUID)
	if err != nil && err != sql.ErrNoRows {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch BVN verifications"})
		return
	}

	documents, err := s.Store.ListUserDocuments(c.Request.Context(), userUUID)
	if err != nil && err != sql.ErrNoRows {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch documents"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"nin_verifications": ninVerifications,
		"bvn_verifications": bvnVerifications,
		"documents": documents,
	})
}

func (s *Server) GetVerificationStatus(c *gin.Context) {
	verificationID := c.Param("id")
	verificationType := c.Query("type") // "nin", "bvn", or "document"

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	verificationUUID, err := uuid.Parse(verificationID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid verification ID"})
		return
	}

	userUUID, err := uuid.Parse(userID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	switch verificationType {
	case "nin":
		verification, err := s.Store.GetNINVerificationByID(c.Request.Context(), verificationUUID)
		if err != nil {
			if err == sql.ErrNoRows {
				c.JSON(http.StatusNotFound, gin.H{"error": "verification not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch verification"})
			return
		}
		
		if verification.UserID != userUUID {
			c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
			return
		}
		c.JSON(http.StatusOK, verification)

	case "bvn":
		verification, err := s.Store.GetBVNVerificationByID(c.Request.Context(), verificationUUID)
		if err != nil {
			if err == sql.ErrNoRows {
				c.JSON(http.StatusNotFound, gin.H{"error": "verification not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch verification"})
			return
		}
		
		if verification.UserID != userUUID {
			c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
			return
		}
		c.JSON(http.StatusOK, verification)

	case "document":
		document, err := s.Store.GetDocumentByID(c.Request.Context(), verificationUUID)
		if err != nil {
			if err == sql.ErrNoRows {
				c.JSON(http.StatusNotFound, gin.H{"error": "document not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch document"})
			return
		}
		
		if document.UserID != userUUID {
			c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
			return
		}
		c.JSON(http.StatusOK, document)

	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid verification type, use 'nin', 'bvn', or 'document'"})
	}
}
