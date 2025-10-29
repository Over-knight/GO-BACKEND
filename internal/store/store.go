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


func (s *Store) CreateUser(ctx context.Context, arg db.CreateUserParams) (db.User, error) {
	return s.queries.CreateUser(ctx, arg)
}


func (s *Store) GetUserByEmail(ctx context.Context, email string) (db.User, error) {
	return s.queries.GetUserByEmail(ctx, email)
}


func (s *Store) GetUserByID(ctx context.Context, id string) (db.User, error) {
	userID, err := uuid.Parse(id)
	if err != nil {
		return db.User{}, err
	}
	return s.queries.GetUserByID(ctx, userID)
}


func (s *Store) CreateNINVerification(ctx context.Context, arg db.CreateNINVerificationParams) (db.NinVerification, error) {
	return s.queries.CreateNINVerification(ctx, arg)
}


func (s *Store) GetNINVerificationByUserID(ctx context.Context, userID uuid.UUID) (db.NinVerification, error) {
	return s.queries.GetNINVerificationByUserID(ctx, userID)
}


func (s *Store) GetNINVerificationByID(ctx context.Context, id uuid.UUID) (db.NinVerification, error) {
	return s.queries.GetNINVerificationByID(ctx, id)
}


func (s *Store) ListNINVerifications(ctx context.Context, userID uuid.UUID) ([]db.NinVerification, error) {
	return s.queries.ListNINVerifications(ctx, userID)
}


func (s *Store) UpdateNINVerificationStatus(ctx context.Context, arg db.UpdateNINVerificationStatusParams) error {
	return s.queries.UpdateNINVerificationStatus(ctx, arg)
}


func (s *Store) CreateBVNVerification(ctx context.Context, arg db.CreateBVNVerificationParams) (db.BvnVerification, error) {
	return s.queries.CreateBVNVerification(ctx, arg)
}


func (s *Store) GetBVNVerificationByUserID(ctx context.Context, userID uuid.UUID) (db.BvnVerification, error) {
	return s.queries.GetBVNVerificationByUserID(ctx, userID)
}


func (s *Store) GetBVNVerificationByID(ctx context.Context, id uuid.UUID) (db.BvnVerification, error) {
	return s.queries.GetBVNVerificationByID(ctx, id)
}


func (s *Store) ListBVNVerifications(ctx context.Context, userID uuid.UUID) ([]db.BvnVerification, error) {
	return s.queries.ListBVNVerifications(ctx, userID)
}


func (s *Store) UpdateBVNVerificationStatus(ctx context.Context, arg db.UpdateBVNVerificationStatusParams) error {
	return s.queries.UpdateBVNVerificationStatus(ctx, arg)
}


func (s *Store) CreateDocument(ctx context.Context, arg db.CreateDocumentParams) (db.Document, error) {
	return s.queries.CreateDocument(ctx, arg)
}


func (s *Store) GetDocumentByID(ctx context.Context, id uuid.UUID) (db.Document, error) {
	return s.queries.GetDocumentByID(ctx, id)
}


func (s *Store) ListUserDocuments(ctx context.Context, userID uuid.UUID) ([]db.Document, error) {
	return s.queries.ListUserDocuments(ctx, userID)
}


func (s *Store) UpdateDocumentStatus(ctx context.Context, arg db.UpdateDocumentStatusParams) error {
	return s.queries.UpdateDocumentStatus(ctx, arg)
}
