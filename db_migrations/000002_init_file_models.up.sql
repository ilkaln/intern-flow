CREATE TABLE IF NOT EXISTS files (
    file_id BIGINT PRIMARY KEY,
    creator_id BIGINT NOT NULL,
    name VARCHAR(255) NOT NULL,         
    description TEXT,                   
    size_bytes BIGINT NOT NULL,         
    storage_path VARCHAR(512) NOT NULL, 
    uploaded_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_files_creator FOREIGN KEY (creator_id) REFERENCES users(user_id) ON DELETE RESTRICT
);