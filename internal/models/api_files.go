package models

type GetFileMetadataReq struct {
	SessionToken string `json:"session_token"`
	FileID       int64  `json:"file_id"`
}

type GetFileMetadataResp struct {
	FileMetadata FileMetadata `json:"file_metadata"`
}

type GetMyFilesMetadataReq struct {
	SessionToken string `json:"session_token"`
}

type GetMyFilesMetadataResp struct {
	FilesMetadata []FileMetadata `json:"files_metadata"`
}
