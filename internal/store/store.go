package store

import (
	"context"
	"database/sql"

	"go-backend/internal/db"
	"github.com/google/uuid"
)

type Store struct {
	queries *db.Queries
	db      *sql.DB
}

func New(database *sql.DB) *Store {
	return &Store{
		db:      database,
		queries: db.New(database),
	}
}

// CreateUser creates a new user in the database
func (s *Store) CreateUser(ctx context.Context, arg db.CreateUserParams) (db.User, error) {
	return s.queries.CreateUser(ctx, arg)
}

// GetUserByEmail retrieves a user by email
func (s *Store) GetUserByEmail(ctx context.Context, email string) (db.User, error) {
	return s.queries.GetUserByEmail(ctx, email)
}

// GetUserByID retrieves a user by ID
func (s *Store) GetUserByID(ctx context.Context, id string) (db.User, error) {
	userID, err := uuid.Parse(id)
	if err != nil {
		return db.User{}, err
	}
	return s.queries.GetUserByID(ctx, userID)
}

// === NIN Verification Methods ===

// CreateNINVerification creates a new NIN verification record
func (s *Store) CreateNINVerification(ctx context.Context, arg db.CreateNINVerificationParams) (db.NinVerification, error) {
	return s.queries.CreateNINVerification(ctx, arg)
}

// GetNINVerificationByUserID gets the latest NIN verification for a user
func (s *Store) GetNINVerificationByUserID(ctx context.Context, userID uuid.UUID) (db.NinVerification, error) {
	return s.queries.GetNINVerificationByUserID(ctx, userID)
}

// UpdateNINVerificationStatus updates the status of a NIN verification
func (s *Store) UpdateNINVerificationStatus(ctx context.Context, arg db.UpdateNINVerificationStatusParams) error {
	return s.queries.UpdateNINVerificationStatus(ctx, arg)
}

// === BVN Verification Methods ===

// CreateBVNVerification creates a new BVN verification record
func (s *Store) CreateBVNVerification(ctx context.Context, arg db.CreateBVNVerificationParams) (db.BvnVerification, error) {
	return s.queries.CreateBVNVerification(ctx, arg)
}

// GetBVNVerificationByUserID gets the latest BVN verification for a user
func (s *Store) GetBVNVerificationByUserID(ctx context.Context, userID uuid.UUID) (db.BvnVerification, error) {
	return s.queries.GetBVNVerificationByUserID(ctx, userID)
}

// UpdateBVNVerificationStatus updates the status of a BVN verification
func (s *Store) UpdateBVNVerificationStatus(ctx context.Context, arg db.UpdateBVNVerificationStatusParams) error {
	return s.queries.UpdateBVNVerificationStatus(ctx, arg)
}

// === Document Methods ===

// CreateDocument creates a new document record
func (s *Store) CreateDocument(ctx context.Context, arg db.CreateDocumentParams) (db.Document, error) {
	return s.queries.CreateDocument(ctx, arg)
}

// ListUserDocuments lists all documents for a user
func (s *Store) ListUserDocuments(ctx context.Context, userID uuid.UUID) ([]db.Document, error) {
	return s.queries.ListUserDocuments(ctx, userID)
}

// UpdateDocumentStatus updates the status of a document
func (s *Store) UpdateDocumentStatus(ctx context.Context, arg db.UpdateDocumentStatusParams) error {
	return s.queries.UpdateDocumentStatus(ctx, arg)
}
