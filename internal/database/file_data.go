package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"intern-flow/internal/models"
)

const (
	addFileMetadataQuery string = `
		INSERT INTO files (file_id, creator_id, name, description, size_bytes, storage_path)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING file_id;
	`

	getFileMetadataQuery string = `
		SELECT file_id, creator_id, name, description, size_bytes, storage_path, uploaded_at
		FROM files 
		WHERE file_id = $1;
	`
)

func (s *Storage) AddFileMetadata(ctx context.Context, file *models.FileMetadata) error {
	_, err := s.db.ExecContext(ctx, addFileMetadataQuery, file.FileID, file.CreatorID, file.Name, file.Description, file.SizeBytes, file.StoragePath)
	if err != nil {
		return fmt.Errorf("Failed request to database: %w", err)
	}

	return nil
}

func (s *Storage) GetFileMetadata(ctx context.Context, fileID int64) (*models.FileMetadata, error) {
	var fileMetadata models.FileMetadata

	err := s.db.QueryRowContext(ctx, getFileMetadataQuery, fileID).Scan(
		&fileMetadata.FileID,
		&fileMetadata.CreatorID,
		&fileMetadata.Name,
		&fileMetadata.Description,
		&fileMetadata.SizeBytes,
		&fileMetadata.StoragePath,
		&fileMetadata.UploadedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("file not found: %w", err)
		}
		return nil, fmt.Errorf("Failed request to database: %w", err)
	}

	return &fileMetadata, nil
}
