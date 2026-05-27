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

// Generation and Validation Invite Code

var (
	ErrFailedCreation = &AppError{
		Code: "failed_invite_code_creation",
	}

	ErrFaledValidation = &AppError{
		Code: "failed_invite_code__validation",
	}
)

// Getting EDU

var (
	ErrGetInternCourses = &AppError{
		Code: "failed_getting_intern_courses",
	}

	ErrGetMentoringCourses = &AppError{
		Code: "failed_getting_mentoring_courses",
	}

	ErrGetSpectatingCourses = &AppError{
		Code: "failed_getting_spectating_courses",
	}

	ErrGetCreatedCourses = &AppError{
		Code: "failed_getting_created_courses",
	}
)

var (
	ErrUserNotEnrolledAsIntern = &AppError{
		Code:    "user_not_enrolled_as_intern",
		Message: "Пользователь не прикреплен к курсу",
	}
)

var (
	ErrGetInternCourseTracks = &AppError{
		Code: "failed_getting_intern_course_tracks",
	}

	ErrGetInternTrackTasks = &AppError{
		Code: "failed_getting_intern_track_tasks",
	}
)

var (
	ErrGetCourseTracksStats = &AppError{
		Code: "failed_getting_course_tracks_stats",
	}

	ErrGetTrackTasksStats = &AppError{
		Code: "failed_getting_track_tasks_stats",
	}
)
