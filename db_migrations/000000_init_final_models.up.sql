CREATE TABLE IF NOT EXISTS entity_files (
    entity_id BIGINT NOT NULL,            
    file_id BIGINT REFERENCES files(file_id) ON DELETE CASCADE,
    PRIMARY KEY (entity_id, file_id)
);

CREATE INDEX IF NOT EXISTS idx_entity_files_lookup ON entity_files(entity_type, entity_id);