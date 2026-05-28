package models

var (
	ErrReadBytes = &AppError{
		Code: "failed to read random bytes",
	}
	ErrGenerateRandIDTail = &AppError{
		Code: "failed to generate random ID tail",
	}
	ErrGenerateRandNumber = &AppError{
		Code: "failed to generate crypto random number",
	}
	ErrGenerateHash = &AppError{
		Code: "failed to generate hash",
	}
	ErrBcryptCompare = &AppError{
		Code: "failed to bcrypt compare password and hash",
	}
)
