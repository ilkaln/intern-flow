package models

// GLOBAL

var (
	ErrReadFile = &AppError{
		Code: "failed to read SQL file",
	}
	ErrExecScript = &AppError{
		Code: "failed to execute SQL script",
	}
	ErrConnectPrimaryPostgresInstance = &AppError{
		Code: "failed to connect to the primary postgres instance for verification",
	}
	ErrExecExistenceQuery = &AppError{
		Code: "error executing database existence query",
	}
	ErrAlreadyExists = &AppError{
		Code: "database already exists. Operation aborted to protect active records",
	}
	ErrCreationDatabase = &AppError{
		Code: "database creation failed",
	}
)

var (
	ErrDropSchema = &AppError{
		Code: "failed to drop public schema",
	}
	ErrRecreateSchema = &AppError{
		Code: "failed to recreate public schema",
	}
)

var (
	ErrOpenConnection = &AppError{
		Code: "failed to open database connection",
	}

	ErrPing = &AppError{
		Code: "failed database ping",
	}

	ErrCreateMigrationSourceDriver = &AppError{
		Code: "failed to create migration source driver",
	}

	ErrCreateMigrationDatabaseDriver = &AppError{
		Code: "failed to create migration database driver",
	}

	ErrInitMigrations = &AppError{
		Code: "failed to initialize migrations",
	}

	ErrRunMigrations = &AppError{
		Code: "failed to run migrations",
	}
)

var (
	ErrDatabaseRequest = &AppError{
		Code:    "failed request to database",
		Message: "Ошибка получения данных",
	}

	ErrScanObject = &AppError{
		Code: "failed to scan object from database",
	}

	ErrRowsIteration = &AppError{
		Code: "rows iteration error",
	}
	ErrObjectNotFound = &AppError{
		Code: "object did not find",
	}
)

var (
	ErrStartTransaction = &AppError{
		Code: "failed to start transaction",
	}

	ErrCommitTransaction = &AppError{
		Code: "failed to commit transaction",
	}
)

var (
	ErrTaskNotBelongToCourse = &AppError{
		Code: "task do not belong to course",
	}
)

// INVITES

var (
	ErrAlreadyActivated = &AppError{
		Code: "invite code already activated",
	}
)

var (
	ErrLogInviteActivation = &AppError{
		Code: "failed to log incite code activation",
	}

	ErrDeleteInvite = &AppError{
		Code: "failed to delete invite code",
	}
)

// USERS

var (
	ErrUpdateRole = &AppError{
		Code: "failed to update user role",
	}
	ErrRowsAffected = &AppError{
		Code: "failed to get database changes",
	}
	ErrNoChanges = &AppError{
		Code: "no database changes after request",
	}
)

// FILES

var (
	ErrFileNorFound = &AppError{
		Code: "fine not found",
	}
)

// ANSWERS

var (
	ErrCheckAndExpireAnswer = &AppError{
		Code: "failed to check and expire answer",
	}
)

// DEADLINES

var (
	ErrDeadlineNotFound = &AppError{
		Code: "deadline did not find",
	}

	ErrMismatchedSliceLength = &AppError{
		Code: "got slices has different lenght",
	}
)
