package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"intern-flow/internal/models"

	"github.com/lib/pq"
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

	getFileNamesByIDsQuery string = `
		SELECT file_id, name 
		FROM files 
		WHERE file_id = ANY($1);
	`
)

func (s *Storage) AddFileMetadata(ctx context.Context, file *models.FileMetadata) error {
	_, err := s.db.ExecContext(ctx, addFileMetadataQuery, file.FileID, file.CreatorID, file.Name, file.Description, file.SizeBytes, file.StoragePath)
	if err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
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
			return nil, models.ErrFileNorFound.Wrap(err)
		}
		return nil, models.ErrScanObject.Wrap(err)
	}

	return &fileMetadata, nil
}

func (s *Storage) GetFileNamesByIDs(ctx context.Context, fileIDs []int64) ([]models.Attachment, error) {
	if len(fileIDs) == 0 {
		return []models.Attachment{}, nil
	}

	rows, err := s.db.QueryContext(ctx, getFileNamesByIDsQuery, pq.Array(fileIDs))
	if err != nil {
		return nil, models.ErrBadRequest.Wrap(err)
	}
	defer rows.Close()

	var attachments []models.Attachment
	for rows.Next() {
		var att models.Attachment
		var id int64
		if err := rows.Scan(&id, &att.FileName); err != nil {
			return nil, models.ErrScanObject.Wrap(err)
		}

		att.FileID = fmt.Sprintf("%d", id)
		attachments = append(attachments, att)
	}

	return attachments, nil
}
