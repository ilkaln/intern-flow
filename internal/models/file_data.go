package models

import (
	"time"
)

type FileMetadata struct {
	FileID      int64     `json:"file_id"`
	CreatorID   int64     `json:"creator_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	SizeBytes   int64     `json:"size_bytes"`
	StoragePath string    `json:"storage_path"`
	UploadedAt  time.Time `json:"uploaded_at"`
}

type UploadFileResp struct {
	FileID int64 `json:"file_id"`
}
