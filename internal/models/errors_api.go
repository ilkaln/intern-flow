package models

// Global

var ErrListenAndServe = &AppError{
	Code: "failed to begin listen and serve",
}

var (
	ErrInternalServer = &AppError{
		Code: "internal server panic caught",
	}
	ErrBadRequest = &AppError{
		Code:    "bad_request",
		Message: "get invalid JSON format",
	}
	ErrFieldsMismatch = &AppError{
		Code: "bad_request_fields_mismatch",
	}
)

// Registration & Login and Authentication

var (
	ErrFailedReg = &AppError{
		Code: "failed_registration",
	}

	ErrFailedLog = &AppError{
		Code: "failed_logining",
	}

	ErrGetMyUserID = &AppError{
		Code: "failed_getting_user_id",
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

var (
	ErrGetUserInviteCodes = &AppError{
		Code:    "failed to get user invite codes",
		Message: "Ошибка получения инвайт-кодов",
	}
	ErrGetCourseInviteCodes = &AppError{
		Code:    "failed to get course invite codes",
		Message: "Ошибка получения инвайт-кодов",
	}
)

var (
	ErrDeleteInviteCode = &AppError{
		Code:    "failed to delete invite code",
		Message: "Ошибка удаления инвайт-кода",
	}
)

// ROLES

var (
	ErrSetRole = &AppError{
		Code:    "failed to set role",
		Message: "Ошибка назначения роли на курсе",
	}
	ErrBecomeIntern = &AppError{
		Code:    "failed to bacame intern on course",
		Message: "Ошибка назначения роли стажера на курсе",
	}
	ErrLeaveCourseRole = &AppError{
		Code:    "failed to leave course by role",
		Message: "Ошибка отзыва роли на курсе",
	}
	ErrRemoveRole = &AppError{
		Code:    "failed to remove role",
		Message: "Ошибка отзыва роли на курсе",
	}
	ErrGetRolesStatus = &AppError{
		Code:    "failed to get roles stuses",
		Message: "Ошибка отзыва роли на курсе",
	}
)

var (
	ErrSetAdmin = &AppError{
		Code: "failed to set admin",
	}
	ErrUnsetAdmin = &AppError{
		Code: "failed to unset admin",
	}
)

// ATTACH / DETACH MENTOR INTERN

var (
	ErrAttachInternsToMentor = &AppError{
		Code: "failed to attach interns to mentor",
	}
	ErrAttachAllInternssToMentor = &AppError{
		Code: "failed to attach all interns to mentor",
	}
	ErrDetachInternsFromMentor = &AppError{
		Code: "failed to detach interns from mentor",
	}
	ErrDetachAllInternsFromMentor = &AppError{
		Code: "failed to detach all interns from mentor",
	}
	ErrGetMentorInterns = &AppError{
		Code: "failed to get mentor interns",
	}
)

var (
	MessageSucessAttachInternsToMentor   string = "Стажеры успешно прикреплены к ментору"
	MessageSucessDetachInternsFromMentor string = "Стажеры успешно откреплены от ментора"
)

// EDU

var (
	ErrCreateTask = &AppError{
		Code:    "failed to create task",
		Message: "Ошибка сохранения задачи",
	}

	ErrCreateTrack = &AppError{
		Code:    "failed to create track",
		Message: "Ошибка сохранения трека",
	}

	ErrCreateCourse = &AppError{
		Code:    "failed to create course",
		Message: "Ошибка сохранения трека",
	}
)

var (
	ErrUpdateTask = &AppError{
		Code:    "failed to update task",
		Message: "Ошибка сохранения задачи",
	}

	ErrUpdateTrack = &AppError{
		Code:    "failed to update track",
		Message: "Ошибка сохранения трека",
	}

	ErrUpdateCourse = &AppError{
		Code:    "failed to update course",
		Message: "Ошибка сохранения курса",
	}
)

var (
	ErrGetTask = &AppError{
		Code:    "failed to get task",
		Message: "Ошибка получения задачи",
	}

	ErrGetTrack = &AppError{
		Code:    "failed to get track",
		Message: "Ошибка получения трека",
	}

	ErrGetCourse = &AppError{
		Code:    "failed to get course",
		Message: "Ошибка получения курса",
	}
)

var (
	ErrDeleteTask = &AppError{
		Code:    "failed_deleting_task",
		Message: "Ошибка удаления задачи",
	}
	ErrDeleteTrack = &AppError{
		Code:    "failed_deleting_track",
		Message: "Ошибка удаления трека",
	}
	ErrDeleteCourse = &AppError{
		Code:    "failed_deleting_course",
		Message: "Ошибка удаления курса",
	}
)

var (
	ErrTaskAttach = &AppError{
		Code:    "task_attach_error",
		Message: "Ошибка прикрепления задачи",
	}
	ErrTrackAttach = &AppError{
		Code:    "track_attach_error",
		Message: "Ошибка прикрепления трека",
	}
)

var (
	ErrTaskDetach = &AppError{
		Code:    "task_detach_error",
		Message: "Ошибка открепления задачи",
	}
	ErrTrackDetach = &AppError{
		Code:    "track_detach_error",
		Message: "Ошибка открепления трека",
	}
)

// Getting EDU

var (
	ErrGetCreatedTasks = &AppError{
		Code: "failed to get created tasks",
	}
	ErrGetCreatedTracks = &AppError{
		Code: "failed to get created tracks",
	}
)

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

var (
	ErrGetCourseInterns = &AppError{
		Code: "failed_getting_course_interns",
	}

	ErrGetCourseMentors = &AppError{
		Code: "failed_getting_course_mentors",
	}

	ErrGetCourseSpectators = &AppError{
		Code: "failed_getting_course_spectators",
	}
)

// Getting USERS

var (
	ErrGetUserProfile = &AppError{
		Code: "failed_getting_user_profile",
	}
)
var (
	ErrUpdateUserProfile = &AppError{
		Code: "failed_updating_user_profile",
	}

	ErrUpdateUserPassword = &AppError{
		Code: "failed_updating_user_password",
	}

	ErrDeleteUser = &AppError{
		Code: "failed to delete user",
	}
)

// ANSWERS

var (
	ErrSubmitTaskAnswer = &AppError{
		Code: "failed to submit task answer",
	}
	ErrSaveTaskAnswer = &AppError{
		Code: "failed to save task answer",
	}
	ErrSaveBeginTask = &AppError{
		Code: "failed to save task begin",
	}
)

var (
	ErrGetLastAnswer = &AppError{
		Code: "failed to get task last answer",
	}
	ErrGetMentorTasksForReview = &AppError{
		Code: "failed to get mentor tasks for review",
	}
	ErrGetInternAnswerForReview = &AppError{
		Code: "failed to get intern answer for review",
	}
	ErrSaveMentorReview = &AppError{
		Code: "failed to save mentor review",
	}
	ErrGetLastMentorReview = &AppError{
		Code: "failed to get last mentor review",
	}
	ErrGetInternHistoryTasks = &AppError{
		Code: "failed to get intern tasks history",
	}
	ErrGetMentorHistoryTasks = &AppError{
		Code: "failed to get mentor tasks history",
	}
	ErrGetTaskHistory = &AppError{
		Code: "failed to get task history",
	}
)

// DEADLINES

var (
	ErrAddDeadlines = &AppError{
		Code: "failed to add deadlines",
	}
	ErrUpdateDeadlines = &AppError{
		Code: "failed to update deadlines",
	}
	ErrRemoveDeadlines = &AppError{
		Code: "failed to reamove deadlines",
	}
	ErrGetDeadlines = &AppError{
		Code: "failed to get deadlines",
	}
	ErrGetCourseDeadlines = &AppError{
		Code: "failed to get course deadlines",
	}
)
