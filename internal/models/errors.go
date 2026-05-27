package models

import (
	"errors"
	"fmt"
)

type AppError struct {
	Code    string `json:"error"`
	Message string `json:"message,omitempty"`
}

func (e *AppError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("[%s] %s", e.Code, e.Message)
	}
	return fmt.Sprintf("[%s]", e.Code)
}

func (e *AppError) Wrap(subErr error) error {
	if subErr == nil {
		return e
	}

	var subCode string
	var subMessage string

	var appErr *AppError
	if errors.As(subErr, &appErr) {
		subCode = appErr.Code
		subMessage = appErr.Message
	} else {
		subCode = subErr.Error()
	}

	finalMessage := e.Message
	if subMessage != "" {
		finalMessage = subMessage
	}

	return &AppError{
		Code:    fmt.Sprintf("%s: %s", e.Code, subCode),
		Message: finalMessage,
	}
}
