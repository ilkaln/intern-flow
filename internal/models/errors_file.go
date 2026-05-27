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
		Code: "failed_getting_file",
	}
)
