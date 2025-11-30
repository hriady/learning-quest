
-- Create users table
CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    UUID UUID NOT NULL,
    username VARCHAR UNIQUE NOT NULL,
    email VARCHAR NOT NULL,
    password VARCHAR NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_email ON users(email);


-- Create url_mappings table
CREATE TABLE IF NOT EXISTS url_mappings (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    short_code VARCHAR(10) UNIQUE NOT NULL,
    original_url TEXT NOT NULL,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    click_count BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    
    CONSTRAINT check_url_length CHECK (length(original_url) <= 2048),
    CONSTRAINT check_short_code_length CHECK (length(short_code) >= 1 AND length(short_code) <= 10)
);

CREATE INDEX idx_url_mappings_user_id ON url_mappings(user_id);
CREATE INDEX idx_url_mappings_short_code ON url_mappings(short_code);
CREATE INDEX idx_url_mappings_created_at ON url_mappings(created_at);
CREATE INDEX idx_url_mappings_expires_at ON url_mappings(expires_at) WHERE expires_at IS NOT NULL;

-- Create click_analytics table
CREATE TABLE IF NOT EXISTS click_analytics (
    id BIGSERIAL PRIMARY KEY,
    short_code VARCHAR(10) NOT NULL,
    clicked_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ip_address VARCHAR(45),
    user_agent TEXT,
    referer TEXT
);

CREATE INDEX idx_click_analytics_short_code ON click_analytics(short_code);
CREATE INDEX idx_click_analytics_clicked_at ON click_analytics(clicked_at);
CREATE INDEX idx_click_analytics_short_code_clicked_at ON click_analytics(short_code, clicked_at);

CREATE SEQUENCE IF NOT EXISTS url_id_seq 
    START WITH 1 
    INCREMENT BY 1 
    NO CYCLE;

CREATE OR REPLACE FUNCTION get_next_url_id() 
RETURNS BIGINT AS $$
BEGIN
    RETURN nextval('url_id_seq');
END;
$$ LANGUAGE plpgsql;