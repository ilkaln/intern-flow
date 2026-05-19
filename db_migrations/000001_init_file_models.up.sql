CREATE TABLE IF NOT EXISTS files (
    file_id BIGINT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,         
    description TEXT,                   
    size_bytes BIGINT NOT NULL,         
    storage_path VARCHAR(512) NOT NULL, 
    uploaded_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);