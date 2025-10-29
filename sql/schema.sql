CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- NIN (National Identity Number) Verification Table
CREATE TABLE nin_verifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    nin TEXT NOT NULL,
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    date_of_birth DATE,
    status TEXT NOT NULL DEFAULT 'pending', -- pending, verified, failed
    verified_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- BVN (Bank Verification Number) Verification Table
CREATE TABLE bvn_verifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    bvn TEXT NOT NULL,
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    date_of_birth DATE,
    phone_number TEXT,
    status TEXT NOT NULL DEFAULT 'pending', -- pending, verified, failed
    verified_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- Documents Table (for ID cards, passports, etc.)
CREATE TABLE documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    document_type TEXT NOT NULL, -- passport, drivers_license, national_id, etc.
    document_number TEXT,
    file_url TEXT NOT NULL, -- URL/path to uploaded document
    status TEXT NOT NULL DEFAULT 'pending', -- pending, approved, rejected
    verified_at TIMESTAMP WITH TIME ZONE,
    rejection_reason TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- Indexes for better query performance
CREATE INDEX idx_nin_user_id ON nin_verifications(user_id);
CREATE INDEX idx_bvn_user_id ON bvn_verifications(user_id);
CREATE INDEX idx_documents_user_id ON documents(user_id);
CREATE INDEX idx_nin_status ON nin_verifications(status);
CREATE INDEX idx_bvn_status ON bvn_verifications(status);
CREATE INDEX idx_documents_status ON documents(status);