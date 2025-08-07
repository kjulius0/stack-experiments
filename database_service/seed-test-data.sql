-- Test database schema and seed data
-- This file is automatically loaded when the test database container starts

-- Create tables (matching Prisma schema)
CREATE TABLE IF NOT EXISTS "User" (
    "id" TEXT PRIMARY KEY,
    "email" TEXT UNIQUE NOT NULL,
    "createdAt" TIMESTAMP(3) DEFAULT CURRENT_TIMESTAMP,
    "isCustomer" BOOLEAN DEFAULT FALSE
);

CREATE TABLE IF NOT EXISTS "Message" (
    "id" TEXT PRIMARY KEY,
    "content" TEXT NOT NULL,
    "userId" TEXT NOT NULL,
    "createdAt" TIMESTAMP(3) DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY ("userId") REFERENCES "User"("id") ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS "AuthSession" (
    "id" TEXT PRIMARY KEY,
    "userId" TEXT NOT NULL,
    "token" TEXT UNIQUE NOT NULL,
    "expiresAt" TIMESTAMP(3) NOT NULL,
    "createdAt" TIMESTAMP(3) DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY ("userId") REFERENCES "User"("id") ON DELETE CASCADE
);

-- Create indexes
CREATE UNIQUE INDEX IF NOT EXISTS "User_email_key" ON "User"("email");
CREATE UNIQUE INDEX IF NOT EXISTS "AuthSession_token_key" ON "AuthSession"("token");

-- Insert test users
INSERT INTO "User" ("id", "email", "isCustomer", "createdAt") VALUES 
    ('user-123', 'test@example.com', true, NOW()),
    ('test-user-123', 'test123@example.com', true, NOW()),
    ('user-456', 'user456@example.com', false, NOW()),
    ('stream-user', 'stream@example.com', true, NOW()),
    ('empty-content-user', 'empty@example.com', false, NOW()),
    ('long-content-user', 'long@example.com', true, NOW()),
    ('any-user', 'any@example.com', false, NOW())
ON CONFLICT ("id") DO NOTHING;