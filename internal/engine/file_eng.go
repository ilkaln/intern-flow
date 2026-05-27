package engine

import (
	"context"
	"fmt"
	"intern-flow/internal/crypto"
	"intern-flow/internal/models"
	"io"
	"os"
	"path/filepath"
)

func (e *Engine) UploadFile(ctx context.Context, token string, fileMetadata *models.FileMetadata, fileStream io.Reader) (int64, error) {

	var err error

	fileMetadata.CreatorID, err = e.ValidateSession(token)
	if err != nil {
		return 0, fmt.Errorf("Unauthorized user: %w", err)
	}

	fileMetadata.FileID, err = crypto.GenerateUniqueID()
	if err != nil {
		return 0, fmt.Errorf("Failed generation ID: %w", err)
	}

	if err := os.MkdirAll(e.fileStoragePath, os.ModePerm); err != nil {
		return 0, fmt.Errorf("failed to create file storage dir: %w", err)
	}

	fileMetadata.StoragePath = filepath.Join(
		e.fileStoragePath, 
		fmt.Sprintf("%d%s", fileMetadata.FileID, filepath.Ext(fileMetadata.Name)),
	)

	dst, err := os.Create(fileMetadata.StoragePath)
	if err != nil {
		return 0, fmt.Errorf("failed to create target file on disk: %w", err)
	}
	defer dst.Close()

	_, err = io.Copy(dst, fileStream)
	if err != nil {
		return 0, fmt.Errorf("failed to write file to disk: %w", err)
	}

	err = e.store.AddFileMetadata(ctx, fileMetadata)
	if err != nil {
		os.Remove(fileMetadata.StoragePath)
		return 0, models.ErrSaveFileMetadata.Wrap(err)
	}

	return fileMetadata.FileID, nil
}

func (e *Engine) GetFileMetadata(ctx context.Context, token string, fileID int64) (*models.FileMetadata, error) {

	_, err := e.ValidateSession(token)
	if err != nil {
		return nil, fmt.Errorf("Unauthorized user: %w", err)
	}

	fileMetadata, err := e.store.GetFileMetadata(ctx, fileID)
	if err != nil {
		return nil, models.ErrGetFileData.Wrap(err) 
	}

	return fileMetadata, nil
}