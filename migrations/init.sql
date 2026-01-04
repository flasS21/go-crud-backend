-- Database Initialization Script
-- This creates our tables when PostgreSQL starts for the first time

-- ============================================
-- USERS TABLE (for authentication)
-- ============================================
CREATE TABLE IF NOT EXISTS users (
    -- id: Unique number for each user (auto-generated)
    id SERIAL PRIMARY KEY,
    
    -- email: User's email address (must be unique)
    email VARCHAR(255) UNIQUE NOT NULL,
    
    -- password_hash: Encrypted password (we never store plain passwords!)
    password_hash VARCHAR(255) NOT NULL,
    
    -- created_at: When user registered
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    -- updated_at: When user info was last updated
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ============================================
-- PROFILES TABLE (for user details)
-- ============================================
CREATE TABLE IF NOT EXISTS profiles (
    -- id: Unique number for each profile
    id SERIAL PRIMARY KEY,
    
    -- user_id: Links this profile to a user (one user = one profile)
    user_id INTEGER UNIQUE NOT NULL,
    
    -- name: User's full name
    name VARCHAR(255) NOT NULL,
    
    -- mobile: Phone number
    mobile VARCHAR(20),
    
    -- pincode: Postal code
    pincode VARCHAR(10),
    
    -- Timestamps
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    -- Foreign key: Connect profile to user
    -- ON DELETE CASCADE: If user is deleted, delete their profile too
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- ============================================
-- INDEXES (makes searching faster)
-- ============================================
-- Index on email: Speeds up login queries
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);

-- Index on user_id: Speeds up profile lookups
CREATE INDEX IF NOT EXISTS idx_profiles_user_id ON profiles(user_id);

-- ============================================
-- AUTOMATIC TIMESTAMP UPDATES
-- ============================================
-- Function: Updates the updated_at field automatically
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Trigger for users table
CREATE TRIGGER update_users_updated_at 
    BEFORE UPDATE ON users
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();

-- Trigger for profiles table
CREATE TRIGGER update_profiles_updated_at 
    BEFORE UPDATE ON profiles
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();

-- ============================================
-- VERIFICATION
-- ============================================
-- Let's verify everything was created successfully
SELECT 'Tables created successfully!' AS status;