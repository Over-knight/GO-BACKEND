-- Down migration: drop all tables

DROP TABLE IF EXISTS documents;
DROP TABLE IF EXISTS bvn_verifications;
DROP TABLE IF EXISTS nin_verifications;
DROP TABLE IF EXISTS users;
DROP EXTENSION IF EXISTS "uuid-ossp";
