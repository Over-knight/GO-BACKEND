-- NIN Verification Queries

-- name: CreateNINVerification :one
INSERT INTO nin_verifications (user_id, nin, first_name, last_name, date_of_birth, status)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetNINVerificationByUserID :one
SELECT * FROM nin_verifications WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1;

-- name: GetNINVerificationByID :one
SELECT * FROM nin_verifications WHERE id = $1;

-- name: UpdateNINVerificationStatus :exec
UPDATE nin_verifications 
SET status = $2, verified_at = $3, updated_at = now()
WHERE id = $1;

-- name: ListNINVerifications :many
SELECT * FROM nin_verifications 
WHERE user_id = $1 
ORDER BY created_at DESC;

-- BVN Verification Queries

-- name: CreateBVNVerification :one
INSERT INTO bvn_verifications (user_id, bvn, first_name, last_name, date_of_birth, phone_number, status)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetBVNVerificationByUserID :one
SELECT * FROM bvn_verifications WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1;

-- name: GetBVNVerificationByID :one
SELECT * FROM bvn_verifications WHERE id = $1;

-- name: UpdateBVNVerificationStatus :exec
UPDATE bvn_verifications 
SET status = $2, verified_at = $3, updated_at = now()
WHERE id = $1;

-- name: ListBVNVerifications :many
SELECT * FROM bvn_verifications 
WHERE user_id = $1 
ORDER BY created_at DESC;

-- Document Queries

-- name: CreateDocument :one
INSERT INTO documents (user_id, document_type, document_number, file_url, status)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetDocumentByID :one
SELECT * FROM documents WHERE id = $1;

-- name: ListUserDocuments :many
SELECT * FROM documents 
WHERE user_id = $1 
ORDER BY created_at DESC;

-- name: UpdateDocumentStatus :exec
UPDATE documents 
SET status = $2, verified_at = $3, rejection_reason = $4, updated_at = now()
WHERE id = $1;

-- name: DeleteDocument :exec
DELETE FROM documents WHERE id = $1;