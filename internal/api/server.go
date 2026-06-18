package api

import (
	"fmt"
	"intern-flow/internal/engine"
	"intern-flow/internal/models"
	"net/http"
	"reflect"
	"strings"
	"time"
)

type Server struct {
	engine        *engine.Engine
	router        http.Handler
	allowedOrigin string
}

func NewServer(eng *engine.Engine, allowedOrigin string) *Server {
	s := &Server{
		engine:        eng,
		allowedOrigin: allowedOrigin,
	}
	s.router = s.InitRoutes()
	return s
}

func (s *Server) Start(addr string) error {

	httpServer := &http.Server{
		Addr:    addr,
		Handler: s.router,

		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	if err := httpServer.ListenAndServe(); err != nil {
		return models.ErrListenAndServe.Wrap(err)
	}

	return nil
}

func (s *Server) InitRoutes() http.Handler {

	mux := http.NewServeMux()

	// ADMIN
	mux.HandleFunc("/api/v1/admin/set", s.SetAdmin)
	mux.HandleFunc("/api/v1/admin/unset", s.UnsetAdmin)

	// AUTH & USER
	mux.HandleFunc("/api/v1/users/auth/register", s.RegisterHandler)
	mux.HandleFunc("/api/v1/users/auth/login", s.LoginHandler)
	mux.HandleFunc("/api/v1/users/profile/get-id", s.GetMyUserIDHeandler)
	mux.HandleFunc("/api/v1/users/profile/get", s.GetUserProfileHeandler)
	mux.HandleFunc("/api/v1/users/profile/update", s.UpdateUserProfileHeandler)
	mux.HandleFunc("/api/v1/users/profile/update-password", s.UpdateUserPasswordHeandler)
	mux.HandleFunc("/api/v1/users/auth/delete", s.DeleteUserHeandler)
	mux.HandleFunc("/api/v1/users/get/role-status", s.GetRolesStatusHandler)

	// FILES
	mux.HandleFunc("POST /api/v1/files/upload", s.UploadFileHandler)
	mux.HandleFunc("GET /api/v1/files/download/{id}", s.DownloadFileHandler)
	mux.HandleFunc("/api/v1/files/get/metadata", s.GetFileMetadataHandler)
	mux.HandleFunc("/api/v1/files/get/my-metadata", s.GetMyFilesMetadataHandler)

	// INVITE CODES
	mux.HandleFunc("/api/v1/invites/create", s.InviteCodeGenerationHandler)
	mux.HandleFunc("/api/v1/invites/validate", s.InviteCodeValidationHandler)
	mux.HandleFunc("/api/v1/invites/get-created", s.GetUserInviteCodesHandler)
	mux.HandleFunc("/api/v1/invites/get-course", s.GetCourseInviteCodesHandler)
	mux.HandleFunc("/api/v1/invites/delete", s.DeleteInviteCodeHandler)

	// TASK
	mux.HandleFunc("/api/v1/edu/tasks/create", s.CreateTaskHandler)
	mux.HandleFunc("/api/v1/edu/tasks/update", s.UpdateTaskHandler)
	mux.HandleFunc("/api/v1/edu/tasks/get", s.GetTaskHandler)
	mux.HandleFunc("/api/v1/edu/tasks/get-info", s.GetTaskInfoHandler)
	mux.HandleFunc("/api/v1/edu/tasks/delete", s.DeleteTaskHandler)

	// TRACK
	mux.HandleFunc("/api/v1/edu/tracks/create", s.CreateTrackHandler)
	mux.HandleFunc("/api/v1/edu/tracks/update", s.UpdateTrackHandler)
	mux.HandleFunc("/api/v1/edu/tracks/get", s.GetTrackHandler)
	mux.HandleFunc("/api/v1/edu/tracks/delete", s.DeleteTrackHandler)

	// COURSE
	mux.HandleFunc("/api/v1/edu/course/create", s.CreateCourseHandler)
	mux.HandleFunc("/api/v1/edu/course/update", s.UpdateCourseHandler)
	mux.HandleFunc("/api/v1/edu/course/get", s.GetCourseHandler)
	mux.HandleFunc("/api/v1/edu/course/delete", s.DeleteCourseHandler)

	// EDU ATTACH / DETACH
	mux.HandleFunc("/api/v1/edu/attach/task-track", s.AddTaskToTrackHandler)
	mux.HandleFunc("/api/v1/edu/attach/track-course", s.AddTrackToCourseHandler)

	mux.HandleFunc("/api/v1/edu/detach/task-track/id", s.RemoveTaskFromTrackByIDHandler)
	mux.HandleFunc("/api/v1/edu/detach/track-course/id", s.RemoveTrackFromCourseByIDHandler)

	mux.HandleFunc("/api/v1/edu/detach/task-track/position", s.RemoveTaskFromTrackByPositionHandler)
	mux.HandleFunc("/api/v1/edu/detach/track-course/position", s.RemoveTrackFromCourseByPositionHandler)

	// DEADLINES
	mux.HandleFunc("/api/v1/edu/deadlines/create", s.AddDeadlinesHandler)
	mux.HandleFunc("/api/v1/edu/deadlines/update", s.UpdateDeadlinesHandler)
	mux.HandleFunc("/api/v1/edu/deadlines/delete", s.DeleteDeadlinesHandler)
	mux.HandleFunc("/api/v1/edu/deadlines/get/task-ids", s.GetDeadlinesHandler)
	mux.HandleFunc("/api/v1/edu/deadlines/get/course-id", s.GetCourseDeadlinesHandler)

	// USERS-EDU
	mux.HandleFunc("/api/v1/users-edu/get/intern/courses", s.GetInternCoursesHandler)
	mux.HandleFunc("/api/v1/users-edu/get/intern/tracks/course-id", s.GetInternCourseTracksHandler)
	mux.HandleFunc("/api/v1/users-edu/get/intern/tasks/track-id", s.GetInternTrackTasksHandler)

	mux.HandleFunc("/api/v1/users-edu/get/mentor/courses", s.GetMentoringCoursesHandler)
	mux.HandleFunc("/api/v1/users-edu/get/spectator/courses", s.GetSpectatingCoursesHandler)
	mux.HandleFunc("/api/v1/users-edu/get/admin/courses", s.GetCreatingCoursesHandler)

	mux.HandleFunc("/api/v1/users-edu/get/created-tracks", s.GetCreatedTracksHandler)
	mux.HandleFunc("/api/v1/users-edu/get/created-tasks", s.GetCreatedTasksHandler)

	mux.HandleFunc("/api/v1/users-edu/get/course/tracks", s.GetCourseTracksStatsHandler)
	mux.HandleFunc("/api/v1/users-edu/get/track/tasks", s.GetTrackTasksStatsHandler)

	mux.HandleFunc("/api/v1/users-edu/get/course/interns", s.GetCourseInternsHeandler)
	mux.HandleFunc("/api/v1/users-edu/get/course/mentors", s.GetCourseMentorsHeandler)
	mux.HandleFunc("/api/v1/users-edu/get/course/spectators", s.GetCourseSpectatorsHeandler)

	mux.HandleFunc("/api/v1/users-edu/set/user/role", s.SetCourseRoleHandler)
	mux.HandleFunc("/api/v1/users-edu/unset/user/role", s.RemoveCourseRoleHandler)
	mux.HandleFunc("/api/v1/users-edu/become-intern/course", s.BecomeCourseInternHandler)
	mux.HandleFunc("/api/v1/users-edu/leave/course", s.LeaveCourseRoleHandler)

	mux.HandleFunc("/api/v1/users-edu/attach/interns-mentor/intern-ids/mentor-id", s.AttachInternsToMentorHandler)
	mux.HandleFunc("/api/v1/users-edu/attach/interns-mentor/intern-ids/self", s.AttachInternsToSelfHandler)
	mux.HandleFunc("/api/v1/users-edu/attach/interns-mentor/course-id/mentor-id", s.AttachAllInternsToMentorHandler)
	mux.HandleFunc("/api/v1/users-edu/attach/interns-mentor/course-id/self", s.AttachAllInternsToSelfHandler)

	mux.HandleFunc("/api/v1/users-edu/detach/interns-mentor/intern-ids/mentor-id", s.DetachInternsFromMentorHandler)
	mux.HandleFunc("/api/v1/users-edu/detach/interns-mentor/intern-ids/self", s.DetachInternsFromSelfHandler)
	mux.HandleFunc("/api/v1/users-edu/detach/interns-mentor/course-id/mentor-id", s.DetachAllInternsFromMentorHandler)
	mux.HandleFunc("/api/v1/users-edu/detach/interns-mentor/course-id/self", s.DetachAllInternsFromSelfHandler)

	mux.HandleFunc("/api/v1/users-edu/get/attached-interns/self", s.GetMentorInternsHandler)

	// ANSWERS / REVIEWS
	mux.HandleFunc("/api/v1/answers/begin", s.BeginTaskAnswerHandler)
	mux.HandleFunc("/api/v1/answers/submit", s.SubmitTaskAnswerHandler)
	mux.HandleFunc("/api/v1/answers/review", s.ReviewTaskHandler)
	mux.HandleFunc("/api/v1/answers/get/last-answer", s.GetLastTaskAnswerHandler)
	mux.HandleFunc("/api/v1/answers/get/last-review", s.GetLastMentorReviewHandler)
	mux.HandleFunc("/api/v1/answers/get/all-tasks-for-review", s.GetTasksForReviewHandler)
	mux.HandleFunc("/api/v1/answers/get/task-for-review", s.GetInternAnswerForReviewHandler)

	mux.HandleFunc("/api/v1/answers/history/intern-tasks", s.GetInternHistoryTasksHandler)
	mux.HandleFunc("/api/v1/answers/history/mentor-tasks", s.GetMentorHistoryTasksHandler)
	mux.HandleFunc("/api/v1/answers/history/task", s.GetTaskHistoryHandler)

	var handler http.Handler = mux

	handler = s.loggingMiddleware(handler)
	handler = s.recoveryMiddleware(handler)
	handler = s.corsMiddleware(handler)

	return handler
}

func GetExpectedFields(input interface{}) []string {
	t := reflect.TypeOf(input)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil
	}

	var expected []string
	for i := 0; i < t.NumField(); i++ {
		rawTag := t.Field(i).Tag.Get("json")
		if rawTag == "-" {
			continue
		}
		jsonTag := strings.Split(rawTag, ",")[0]
		if jsonTag == "" {
			jsonTag = t.Field(i).Name
		}
		expected = append(expected, jsonTag)
	}
	return expected
}

func GetExtraField(errStr string) []string {
	if strings.HasPrefix(errStr, "json: unknown field") {
		return []string{strings.Trim(strings.Split(errStr, "\"")[1], "\"")}
	}
	return nil
}

func ValidateMissingFields(input interface{}) []string {
	var missing []string

	val := reflect.ValueOf(input)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	if val.Kind() != reflect.Struct {
		return nil
	}

	typ := val.Type()

	for i := 0; i < val.NumField(); i++ {
		fieldVal := val.Field(i)
		fieldType := typ.Field(i)

		rawTag := fieldType.Tag.Get("json")
		if rawTag == "-" {
			continue
		}

		tagParts := strings.Split(rawTag, ",")
		jsonTag := tagParts[0]
		if jsonTag == "" {
			jsonTag = fieldType.Name
		}

		isOptional := false
		for _, part := range tagParts[1:] {
			if part == "omitempty" {
				isOptional = true
				break
			}
		}

		if reflect.DeepEqual(fieldVal.Interface(), reflect.Zero(fieldVal.Type()).Interface()) {
			if !isOptional {
				missing = append(missing, jsonTag)
			}
		}
	}

	return missing
}

func BuildFieldsComment(expected, missing, extra []string) string {
	var parts []string

	if len(expected) > 0 {
		parts = append(parts, fmt.Sprintf("Ожидаемые поля: [%s]", strings.Join(expected, ", ")))
	}
	if len(missing) > 0 {
		parts = append(parts, fmt.Sprintf("Недостающие поля: [%s]", strings.Join(missing, ", ")))
	}
	if len(extra) > 0 {
		parts = append(parts, fmt.Sprintf("Лишние поля: [%s]", strings.Join(extra, ", ")))
	}

	return strings.Join(parts, "; ")
}
