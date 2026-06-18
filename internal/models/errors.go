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
		finalMessage = fmt.Sprintf("%s: %s", e.Message, subMessage)
	}

	return &AppError{
		Code:    fmt.Sprintf("%s: %s", e.Code, subCode),
		Message: finalMessage,
	}
}

func (e *AppError) WrapWithComment(subErr error, comment string) error {
	if subErr == nil {
		return &AppError{
			Code:    fmt.Sprintf("%s (%s)", e.Code, comment),
			Message: e.Message,
		}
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
		finalMessage = fmt.Sprintf("%s: %s", e.Message, subMessage)
	}

	return &AppError{
		Code:    fmt.Sprintf("%s (%s): %s", e.Code, comment, subCode),
		Message: finalMessage,
	}
}

// GLOBAL

var (
	ErrFailedMarshal = &AppError{
		Code: "failed to marshal object",
	}

	ErrFailedUnmarshal = &AppError{
		Code: "failed to unmarshal object",
	}

	ErrFailedMarshalAttachments = &AppError{
		Code: "failed to marshal attachments",
	}

	ErrFailedUnmarshalAttachments = &AppError{
		Code: "failed to unmarshal attachments",
	}

	ErrFailedMarshalAnswerData = &AppError{
		Code: "failed to marshal answer data",
	}

	ErrFailedUnmarshalAnswerData = &AppError{
		Code: "failed to unmarshal answer data",
	}
)
