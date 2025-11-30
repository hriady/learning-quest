
-- Drop function
DROP FUNCTION IF EXISTS get_next_url_id();

-- Drop sequence
DROP SEQUENCE IF EXISTS url_id_seq;

-- Drop indexes for click_analytics
DROP INDEX IF EXISTS idx_click_analytics_short_code_clicked_at;
DROP INDEX IF EXISTS idx_click_analytics_clicked_at;
DROP INDEX IF EXISTS idx_click_analytics_short_code;

-- Drop click_analytics table
DROP TABLE IF EXISTS click_analytics;

-- Drop indexes for url_mappings
DROP INDEX IF EXISTS idx_url_mappings_expires_at;
DROP INDEX IF EXISTS idx_url_mappings_created_at;
DROP INDEX IF EXISTS idx_url_mappings_short_code;
DROP INDEX IF EXISTS idx_url_mappings_user_id;

-- Drop url_mappings table
DROP TABLE IF EXISTS url_mappings;

-- Drop users table
DROP TABLE IF EXISTS users;
