package models

// Global

var (
	ErrBadRequest = &AppError{
		Code:    "bad_request",
		Message: "Get invalid JSON format",
	}
)

// Registration & Login and Authentication

var (
	ErrFailedReg = &AppError{
		Code: "failed_registration",
	}
	ErrFailedLog = &AppError{
		Code: "failed_registration",
	}
)
