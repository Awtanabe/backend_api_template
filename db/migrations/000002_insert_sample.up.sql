-- Sample users data
-- Note: This should be run after all table structure migrations
INSERT INTO users (email, username, password, first_name, last_name, is_active, email_verified) VALUES
('admin@example.com', 'admin', 'admin123', 'Admin', 'User', TRUE, TRUE),
('john@example.com', 'john_doe', 'password123', 'John', 'Doe', TRUE, TRUE),
('jane@example.com', 'jane_smith', 'password123', 'Jane', 'Smith', TRUE, FALSE);