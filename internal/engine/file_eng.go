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
		return 0, models.ErrInactiveSession.Wrap(err)
	}

	fileMetadata.FileID, err = crypto.GenerateUniqueID()
	if err != nil {
		return 0, models.ErrGenerateID.Wrap(err)
	}

	if err := os.MkdirAll(e.fileStoragePath, os.ModePerm); err != nil {
		return 0, models.ErrCreateStorageDir.Wrap(err)
	}

	fileMetadata.StoragePath = filepath.Join(
		e.fileStoragePath,
		fmt.Sprintf("%d%s", fileMetadata.FileID, filepath.Ext(fileMetadata.Name)),
	)

	dst, err := os.Create(fileMetadata.StoragePath)
	if err != nil {
		return 0, models.ErrCreateFile.Wrap(err)
	}
	defer dst.Close()

	if _, err = io.Copy(dst, fileStream); err != nil {
		return 0, models.ErrWriteFile.Wrap(err)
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
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	fileMetadata, err := e.store.GetFileMetadata(ctx, fileID)
	if err != nil {
		return nil, models.ErrGetFileData.Wrap(err)
	}

	return fileMetadata, nil
}

func (e *Engine) GetMyFilesMetadata(ctx context.Context, token string) ([]models.FileMetadata, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	filesMD, err := e.store.GetUserFilesMetadata(ctx, userID)
	if err != nil {
		return nil, models.ErrGetFileData.Wrap(err)
	}

	return filesMD, nil
}

func (e *Engine) GetFileNamesByIDs(ctx context.Context, token string, fileIDs []int64) ([]models.Attachment, error) {

	_, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	attachments, err := e.store.GetFileNamesByIDs(ctx, fileIDs)
	if err != nil {
		return nil, models.ErrGetFileData.Wrap(err)
	}

	return attachments, nil
}
