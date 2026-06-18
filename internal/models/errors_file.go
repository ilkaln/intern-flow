package models

var (
	ErrFileTooLarge = &AppError{
		Code:    "file_too_large",
		Message: "Размер файла превышает лимит 20MB",
	}
	ErrGetFileData = &AppError{
		Code:    "failed_getting_file_data",
		Message: "Ошибка получения данных файла",
	}
	ErrSaveFileMetadata = &AppError{
		Code:    "failed_saving_file_metadata",
		Message: "Ошибка сохранения сопутствующих файлу данных",
	}

	ErrUploadingFile = &AppError{
		Code: "failed_uploading_file",
	}

	ErrGetFileMetadata = &AppError{
		Code: "failed to get file metadata",
	}

	ErrGetFileNamesByIDs = &AppError{
		Code: "failed to get file names by IDs",
	}
)

var (
	ErrCreateStorageDir = &AppError{
		Code: "failed to create storage directory",
	}

	ErrCreateFile = &AppError{
		Code: "failed to create target file to disk",
	}

	ErrWriteFile = &AppError{
		Code: "failed to write file on disk",
	}
)
