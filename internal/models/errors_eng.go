package models

// GLOBAL

var (
	ErrGenerationID = &AppError{
		Code: "failed generation unique ID",
	}
)

// AUTHORIZATION

var (
	ErrAccessDenied = &AppError{
		Code:    "access denied",
		Message: "Недостаточно прав",
	}

	ErrUnauthorized = &AppError{ // sub error of next
		Code: "invalid or expired session token",
	}

	ErrInactiveSession = &AppError{
		Code:    "inactive_session",
		Message: "Эта сессия не существует",
	}
)

// CRYPTO METHODS

var (
	ErrHashPassword = &AppError{
		Code: "failed to secure password by hash",
	}

	ErrComparePassword = &AppError{
		Code: "failed to compare password",
	}

	ErrGenerateSecureToken = &AppError{
		Code: "failed to generate secure token",
	}

	ErrGenerateInviteToken = &AppError{
		Code:    "failed to generate invite token",
		Message: "Ошибка генерации и сохранения токена",
	}

	ErrGenerateID = &AppError{
		Code: "failed to generate unique ID",
	}
)

// INVITE

var (
	ErrAddInviteToken = &AppError{
		Code: "failed to add incite token",
	}

	ErrUseInviteToken = &AppError{
		Code:    "failed to use invite token",
		Message: "Ошибка валидации токена",
	}

	ErrFindInviteToken = &AppError{
		Code: "failed to find invite token",
	}

	ErrInviteNotExists = &AppError{
		Code:    "invite not found",
		Message: "Передан несуществующий инвайт-код",
	}

	ErrGetInviteCodesByCode = &AppError{
		Code:    "failed to get invite codes from database",
		Message: "Ошибка получения инвайт-кодов",
	}

	ErrGetInviteCodesByCreatorID = &AppError{
		Code:    "failed to get invite codes from database",
		Message: "Ошибка получения инвайт-кодов",
	}

	ErrGetInviteCodesByCourseID = &AppError{
		Code:    "failed to get invite codes from database",
		Message: "Ошибка получения инвайт-кодов",
	}

	ErrDBDeleteInviteCode = &AppError{
		Code:    "failed to delete invite code from database",
		Message: "Ошибка удаления инвайт-кода",
	}
)

// USER HELPERS

var (
	ErrEmptyString = &AppError{
		Code:    "empty_string",
		Message: "Строка не должна быть пустой",
	}

	ErrTooLongString = &AppError{
		Code:    "too_long_string",
		Message: "Превышена максимальная длина строки",
	}

	ErrInvalidLengthString = &AppError{
		Code:    "invalid_string_length",
		Message: "Некорректная длина строки",
	}

	ErrInvalidChar = &AppError{
		Code:    "invalid_char",
		Message: "Строка содержит недопустимые символы",
	}

	ErrMissingNecessaryChars = &AppError{
		Code:    "missing_necessary_chars",
		Message: "В строке отсутствуют обязательные символы",
	}
)

// REGISTRATION

var (
	ErrInvalidName = &AppError{
		Code:    "invalid_name",
		Message: "Переданы некорректные Имя или фамилия",
	}
	ErrInvalidUsername = &AppError{
		Code:    "invalid_username",
		Message: "Передан некорректный Username",
	}
	ErrInvalidEmail = &AppError{
		Code:    "invalid_email",
		Message: "Передан некорректный Email",
	}
	ErrInvalidPassword = &AppError{
		Code:    "invalid_password",
		Message: "Передан некорректный Password",
	}
)

var (
	ErrInvalidInputData = &AppError{
		Code: "get invalid data",
	}

	ErrUserDuplicateUsername = &AppError{
		Code:    "user_already_exists",
		Message: "Пользователь с указанным username уже существует",
	}

	ErrUserDuplicateEmail = &AppError{
		Code:    "user_already_exists",
		Message: "Пользователь с указанным email уже существует",
	}
)

// LOGIN

var (
	ErrEmptyIdentifier = &AppError{
		Code:    "get empty identifier",
		Message: "Передан пустой Identifier",
	}
	ErrEmptyPassword = &AppError{
		Code:    "get empty password",
		Message: "Передан пустой Password",
	}
)

var (
	ErrIdentifierNotExists = &AppError{
		Code:    "identifier_not_found",
		Message: "Передан несуществующий Identifier",
	}
	ErrInvalidPasswordContent = &AppError{
		Code:    "invalid_password_format",
		Message: "Некорректное содержимое Password",
	}
	ErrDuplicateUser = &AppError{
		Code: "found more than one user by identifier",
	}
	ErrWrongPassword = &AppError{
		Code:    "wrong_password",
		Message: "Неверный пароль",
	}
)

// USERS

var (
	ErrDBAddUser = &AppError{
		Code: "failed to add user to database",
	}

	ErrDBUpdateUserProfile = &AppError{
		Code: "failed to update user profile in database",
	}

	ErrDBUpdateUserPassword = &AppError{
		Code: "failed to update user password in database",
	}

	ErrDBDeleteUser = &AppError{
		Code: "failed to delete user from database",
	}
)

var (
	ErrDBGetUserByUsername = &AppError{
		Code: "failed to get user by username",
	}

	ErrDBGetUserByEmail = &AppError{
		Code: "failed to get user by email",
	}

	ErrDBGetUserByID = &AppError{
		Code: "failed to get user by email",
	}
)

// EDU
var (
	ErrAddTask = &AppError{
		Code:    "failed to add task",
		Message: "Ошибка сохранения задачи",
	}
	ErrAddTrack = &AppError{
		Code:    "failed to add track",
		Message: "Ошибка сохранения трека",
	}
	ErrAddCourse = &AppError{
		Code:    "failed to add course",
		Message: "Ошибка сохранения курса",
	}
)

var (
	ErrGetTaskByID = &AppError{
		Code: "failed to get task by ID",
	}

	ErrGetTrackByID = &AppError{
		Code: "failed to get track by ID",
	}

	ErrGetCourseByID = &AppError{
		Code: "failed to get course by ID",
	}
)

var (
	ErrDBDeleteTask = &AppError{
		Code:    "failed to delete task from database",
		Message: "Ошибка удаления задачи",
	}
	ErrDBDeleteTrack = &AppError{
		Code:    "failed to delete track from database",
		Message: "Ошибка удаления трека",
	}
	ErrDBDeleteCourse = &AppError{
		Code:    "failed to delete course from database",
		Message: "Ошибка удаления курса",
	}
)

var (
	ErrAddTaskToTrack = &AppError{
		Code:    "failed to add task to track",
		Message: "Ошибка прикрепления задачи",
	}

	ErrAddTasksToTrack = &AppError{
		Code:    "failed to add tasks to track",
		Message: "Ошибка прикрепления задач",
	}

	ErrAddTrackToCourse = &AppError{
		Code:    "failed to add track to course",
		Message: "Ошибка прикрепления трека",
	}

	ErrAddTracksToCourse = &AppError{
		Code:    "failed to add tracks to course",
		Message: "Ошибка прикрепления треков",
	}
)

var (
	ErrrRemoveTaskFormTrack = &AppError{
		Code:    "failed to remove task from track",
		Message: "Ошибка открепления задачи",
	}

	ErrRemoveTrackFromCourse = &AppError{
		Code:    "failed to remove track from course",
		Message: "Ошибка открепления трека",
	}
)

var (
	ErrDBCheckAllTasksBelongToCourse = &AppError{
		Code: "failed to check all task to belong to course in database",
	}
	ErrDBCheckAllInternsAttachToMentor = &AppError{
		Code: "failed to check all interns to attach to mentor in database",
	}
)

// EDU-USERS

var (
	ErrUserNotEnrolledAsIntern = &AppError{
		Code:    "user_not_enrolled_as_intern",
		Message: "Пользователь не прикреплен к курсу",
	}
	ErrUserNotEnrolled = &AppError{
		Code:    "user_not_enrolled_in_course",
		Message: "Пользователь не прикреплен к курсу",
	}
	ErrUserAlreadyEnrolled = &AppError{
		Code:    "user already enrolled to course",
		Message: "Пользователь уже прикреплен к курсу",
	}
)

var (
	ErrDBGetCreatedTasks = &AppError{
		Code: "failed to get created tasks from database",
	}
	ErrDBGetCreatedTracks = &AppError{
		Code: "failed to get created tracks from database",
	}
)

var (
	ErrGetCourseUsersByRole = &AppError{
		Code: "failed to get users from course by role",
	}
)

// ROLES
var (
	ErrGetUserRoleCourse = &AppError{
		Code: "failed to get user role on course",
	}

	ErrFindUserOnCourseByRole = &AppError{ // bool method
		Code: "failed to find user on course by role",
	}

	ErrGetCourseCreator = &AppError{
		Code: "failed to get course crator",
	}

	ErrCheckAdmin = &AppError{
		Code: "failed to check user admin role",
	}

	ErrCheckRole = &AppError{
		Code: "failed to check user role",
	}

	ErrDBGetMentorInterns = &AppError{
		Code: "failed to get mentot's interns",
	}
)

var (
	ErrDBSetRoleOnCourse = &AppError{
		Code:    "failed to set role in database",
		Message: "Ошибка назначения роли на курсе",
	}
	ErrDBRemoveRoleFromCourse = &AppError{
		Code:    "failed to remove role from database",
		Message: "Ошибка отзыва роли на курсе",
	}
)

var (
	ErrUserIsNotCourseMentor = &AppError{
		Code:    "user isn't a course mentor",
		Message: "Ошибка назначения роли на курсе",
	}
	ErrNotInternOnCourse = &AppError{
		Code:    "some users isn't a course interns",
		Message: "Ошибка назначения роли на курсе",
	}
	ErrDBAttachInternsToMentor = &AppError{
		Code:    "failed to attach interns to mentor in database",
		Message: "Ошибка назначения роли на курсе",
	}
	ErrDBDetachInternsFromMentor = &AppError{
		Code:    "failed to detach interns from mentor in database",
		Message: "Ошибка назначения роли на курсе",
	}
	ErrInternNotAttachedToMentor = &AppError{
		Code: "intern_not_attached_to_mentor",
	}
)

var (
	ErrDBSetAdmin = &AppError{
		Code: "failed to set admin in database",
	}
	ErrDBRemoveAdmin = &AppError{
		Code: "failed to remove admin from database",
	}
)

// WITH STATISTIC

var (
	ErrGetInternCoursesProgress = &AppError{
		Code: "failed to get intern's courses with progress",
	}

	ErrGetMentorCoursesProgress = &AppError{
		Code: "failed to get mentor's courses with progress",
	}

	ErrGetSpectatorCoursesProgress = &AppError{
		Code: "failed to get spectator's courses with progress",
	}

	ErrGetCreatedCoursesProgress = &AppError{
		Code: "failed to get created courses with progress",
	}
)

var (
	ErrGetInternCourseTracksProgress = &AppError{
		Code: "failed to get intern course's tracks with progress",
	}

	ErrGetInternTrackTasksProgress = &AppError{
		Code: "failed to get intern track's tasks with progress",
	}

	ErrGetCourseTracksStatsProgress = &AppError{
		Code: "failed to get course's tracks with statistic",
	}

	ErrGetTrackTasksStatsProgress = &AppError{
		Code: "failed to get track's tasks with statistic",
	}
)

// ANSWERS

var (
	ErrMismatchedAnsType = &AppError{
		Code: "mismatched answer type for task type",
	}
	ErrAnswerData = &AppError{
		Code: "task with invalid answer data",
	}
	ErrUnrealAnswer = &AppError{
		Code:    "got unreal answer",
		Message: "невозможный ответ: индекс ответа вне допустимого диапазона",
	}
)

var (
	ErrDBGetAnsState = &AppError{
		Code: "failed to get answer status",
	}
	ErrDBSaveBeginAnswer = &AppError{
		Code: "failed to save user answer begining",
	}
	ErrDBSaveAnswer = &AppError{
		Code: "failed to save user answer",
	}
	ErrDuplicateAnsSubmit = &AppError{
		Code: "task is already competed",
	}
	ErrUnknownTaskType = &AppError{
		Code: "unknown task type",
	}
)

var (
	ErrTaskAlreadySubmited = &AppError{
		Code: "task already submited",
	}
	ErrDeadlinePassed = &AppError{
		Code: "deadline has already passed",
	}
	ErrTaskUnderReview = &AppError{
		Code: "task is under review",
	}
	ErrTaskNotStarted = &AppError{
		Code: "task did not started",
	}
)

var (
	ErrDBGetMentorTasksForReview = &AppError{
		Code: "failed to get tasks for review from database",
	}
)

var (
	ErrDBGetLastAnswer = &AppError{
		Code: "failed to get last task answer",
	}
	ErrDBSaveMentorReview = &AppError{
		Code: "failed to save mentor review",
	}
	ErrDBGetLastMentorReview = &AppError{
		Code: "failed to get last mentor review",
	}
	ErrDBGetInternHistoryTasks = &AppError{
		Code: "failed to get intern history tasks",
	}
	ErrDBGetMentorHistoryTasks = &AppError{
		Code: "failed to get mentor history tasks",
	}
	ErrDBGetTaskHistory = &AppError{
		Code: "failed to get task history",
	}
)

var (
	ErrInvalidReviewStatus = &AppError{
		Code:    "invalid_review_status",
		Message: "Ментор может перевести задачу только в статус completed или needs_updates",
	}
	ErrIncorrectTaskType = &AppError{
		Code: "incorrect task type",
	}
)

// DEADLINES

var (
	ErrDBAddDeadlines = &AppError{
		Code: "failed to add deadline(s) to database",
	}
	ErrDBUpdateDeadlines = &AppError{
		Code: "failed to update deadline(s) in database",
	}
	ErrDBRemoveDeadlines = &AppError{
		Code: "failed to remove deadline(s) from database",
	}
	ErrDBHasDeadlines = &AppError{
		Code: "failed to check deadline existence in database",
	}
	ErrDBGetDeadlines = &AppError{
		Code: "failed to get deadlines from database",
	}
	ErrDBGetDeadlinesByCourseID = &AppError{
		Code: "failed to get deadlines by course id from database",
	}
)
