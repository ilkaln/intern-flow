package models

import "time"

// EDU MODELS

type CreateTaskReq struct {
	SessionToken    string       `json:"session_token"`
	TaskName        string       `json:"task_name"`
	TaskDescription string       `json:"task_description"`
	Type            TaskType     `json:"type"`
	TimeLimit       int64        `json:"time_limit"`
	Title           string       `json:"title"`
	Content         string       `json:"content"`
	Condition       string       `json:"condition"`
	AnswerData      *QuizOptions `json:"answer_data"`
	Attachments     []int64      `json:"attachments_file_ids"`
}

type CreateTaskResp struct {
	TaskID int64 `json:"task_id"`
}

type UpdateTaskReq struct {
	SessionToken       string       `json:"session_token"`
	TaskID             int64        `json:"task_id"`
	NewTaskName        string       `json:"new_task_name"`
	NewTaskDescription string       `json:"new_task_description"`
	NewType            TaskType     `json:"new_type"`
	NewTimeLimit       int64        `json:"new_time_limit"`
	NewTitle           string       `json:"new_title"`
	NewContent         string       `json:"new_content"`
	NewCondition       string       `json:"new_condition"`
	NewAnswerData      *QuizOptions `json:"new_answer_data"`
	NewAttachments     []int64      `json:"new_attaching_files_ids"`
}

type UpdateTaskResp struct {
	TaskID int64 `json:"task_id"`
}

type DeleteTaskReq struct {
	SessionToken string `json:"session_token"`
	TaskID       int64  `json:"task_id"`
}

type DeleteTaskResp struct {
	Message string `json:"message"`
}

type CreateTrackReq struct {
	SessionToken         string  `json:"session_token"`
	Name                 string  `json:"name"`
	Description          string  `json:"description"`
	Attachments          []int64 `json:"attachments"`
	AttachedOrderedTasks []int64 `json:"attached_ordered_tasks"`
}

type CreateTrackResp struct {
	TrackID int64  `json:"track_id"`
	Warning string `json:"warning,omitempty"`
}

type UpdateTrackReq struct {
	SessionToken            string  `json:"session_token"`
	TrackID                 int64   `json:"track_id"`
	NewName                 string  `json:"new_name"`
	NewDescription          string  `json:"new_description"`
	NewAttachments          []int64 `json:"new_attachments"`
	NewAttachedOrderedTasks []int64 `json:"new_attached_ordered_tasks"`
}

type UpdateTrackResp struct {
	TrackID int64  `json:"track_id"`
	Warning string `json:"warning,omitempty"`
}

type DeleteTrackReq struct {
	SessionToken string `json:"session_token"`
	TrackID      int64  `json:"track_id"`
}

type DeleteTrackResp struct {
	Message string `json:"message"`
}

type CreateCourseReq struct {
	SessionToken          string  `json:"session_token"`
	Name                  string  `json:"name"`
	Description           string  `json:"description"`
	Attachments           []int64 `json:"attachments"`
	AttachedOrderedTracks []int64 `json:"attached_ordered_tracks"`
}

type CreateCourseResp struct {
	CourseID int64  `json:"course_id"`
	Warning  string `json:"warning,omitempty"`
}

type UpdateCourseReq struct {
	SessionToken             string  `json:"session_token"`
	CourseID                 int64   `json:"course_id"`
	NewName                  string  `json:"new_name"`
	NewDescription           string  `json:"new_description"`
	NewAttachments           []int64 `json:"new_attachments"`
	NewAttachedOrderedTracks []int64 `json:"new_attached_ordered_tracks"`
}

type UpdateCourseResp struct {
	CourseID int64  `json:"course_id"`
	Warning  string `json:"warning,omitempty"`
}

type DeleteCourseReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_id"`
}

type DeleteCourseResp struct {
	Message string `json:"message"`
}

var (
	MessageSucessDeleteTask   string = "Задача успешно удалена!"
	MessageSucessDeleteTrack  string = "Трек успешно удален!"
	MessageSucessDeleteCourse string = "Курс успешно удален!"
)

// EDU ATTACH

type AddTaskToTrackReq struct {
	SessionToken string `json:"session_token"`
	TaskID       int64  `json:"task_id"`
	TrackID      int64  `json:"track_id"`
	Position     int    `json:"position"`
}

type AddTaskToTrackResp struct {
	Message string `json:"message"`
}

type AddTrackToCourseReq struct {
	SessionToken string `json:"session_token"`
	TrackID      int64  `json:"track_id"`
	CourseID     int64  `json:"course_id"`
	Position     int    `json:"position"`
}

type AddTrackToCourseResp struct {
	Message string `json:"message"`
}

type RemoveTaskFromTrackByIDReq struct {
	SessionToken string `json:"session_token"`
	TrackID      int64  `json:"track_id"`
	TaskID       int64  `json:"task_id"`
}

type RemoveTaskFromTrackByPositionReq struct {
	SessionToken string `json:"session_token"`
	TrackID      int64  `json:"track_id"`
	Position     int    `json:"position"`
}

type RemoveTrackFromCourseByIDReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_id"`
	TrackID      int64  `json:"track_id"`
}

type RemoveTrackFromCourseByPositionReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_id"`
	Position     int    `json:"position"`
}

type RemoveResponse struct {
	Message string `json:"message"`
}

// INTERN COURSES

type GetInternCoursesReq struct {
	SessionToken string `json:"session_token"`
}

type GetInternCoursesResp struct {
	StudyingCourses []InternCourseProgress `json:"studying_courses"`
}

// INTERN TRACKS

type GetInternCourseTracksReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_id"`
}

type GetInternCourseTracksResp struct {
	CourseID int64           `json:"course_id"`
	Tracks   []TrackProgress `json:"tracks"`
}

// INTERN TASKS

type GetInternTrackTasksReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_id"`
	TrackID      int64  `json:"track_id"`
}

type GetInternTrackTasksResp struct {
	CourseID int64          `json:"course_id"`
	TrackID  int64          `json:"track_id"`
	Tasks    []TaskProgress `json:"tasks"`
}

// MENTOR COURSES

type GetMentoringCoursesReq struct {
	SessionToken string `json:"session_token"`
}

type GetMentoringCoursesResp struct {
	MentoringCourses []CourseProgress `json:"mentoring_courses"`
}

// SPECTATOR COURSES

type GetSpectatingCoursesReq struct {
	SessionToken string `json:"session_token"`
}

type GetSpectatingCoursesResp struct {
	SpectatingCourses []CourseProgress `json:"spectating_courses"`
}

// MENTOR / SPECTATOR TRACKS

type GetCourseTracksStatsReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_id"`
}

type GetCourseTracksStatsResp struct {
	CourseID int64                `json:"course_id"`
	Tracks   []TrackStatsProgress `json:"tracks"`
}

// MENTOR / SPECTATOR TASKS

type GetTrackTasksStatsReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_id"`
	TrackID      int64  `json:"track_id"`
}

type GetTrackTasksStatsResp struct {
	CourseID int64               `json:"course_id"`
	TrackID  int64               `json:"track_id"`
	Tasks    []TaskStatsProgress `json:"tasks"`
}

// CREATED COURSES

type GetCreatedCoursesReq struct {
	SessionToken string `json:"session_token"`
}

type GetCreatedCoursesResp struct {
	CreatedCourses []CourseProgress `json:"created_courses"`
}

// CREATED TASKS

type GetCreatedTasksReq struct {
	SessionToken string `json:"session_token"`
}

type GetCreatedTasksResp struct {
	CreatedTasks []TaskInfo `json:"created_tasks"`
}

// CREATED TRACKS

type GetCreatedTracksReq struct {
	SessionToken string `json:"session_token"`
}

type GetCreatedTracksResp struct {
	CreatedTracks []TrackInfo `json:"created_tracks"`
}

// ROLES SET / REMOVE

type SetUserCourseRoleReq struct {
	SessionToken string   `json:"session_token"`
	CourseID     int64    `json:"course_id"`
	UserID       int64    `json:"user_id"`
	TargetRole   RoleType `json:"target_role"`
}

type RemoveCourseRoleReq struct {
	SessionToken string   `json:"session_token"`
	CourseID     int64    `json:"course_id"`
	UserID       int64    `json:"user_id"`
	Role         RoleType `json:"role"`
}

type BecomeCourseInternReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_id"`
}

type BecomeCourseInternResp struct {
	Message string `json:"message"`
}

type LeaveCourseRoleReq struct {
	SessionToken string   `json:"session_token"`
	CourseID     int64    `json:"course_id"`
	Role         RoleType `json:"role"`
}

type ChangeCourseRoleResp struct {
	Message string `json:"message"`
}

var (
	MessageSucessSetRole    string = "Роль на курсе успешно выдана!"
	MessageSucessRemoveRole string = "Роль на курсе успешно отозвана!"
)

// ATTACH / DETACH MENTOR INTERNS

type AttachInternsToMentorReq struct {
	SessionToken string  `json:"session_token"`
	CourseID     int64   `json:"course_id"`
	MentorID     int64   `json:"mentor_id"`
	InternIDs    []int64 `json:"intern_ids"`
}

type AttachInternsToSelfReq struct {
	SessionToken string  `json:"session_token"`
	CourseID     int64   `json:"course_id"`
	InternIDs    []int64 `json:"intern_ids"`
}

type AttachAllInternsToMentorReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_id"`
	MentorID     int64  `json:"mentor_id"`
}

type AttachAllInternsToSelfReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_id"`
}

type AttachInternsToMentorResp struct {
	Message string `json:"message"`
}

type DetachInternsFromMentorReq struct {
	SessionToken string  `json:"session_token"`
	CourseID     int64   `json:"course_id"`
	MentorID     int64   `json:"mentor_id"`
	InternIDs    []int64 `json:"intern_ids"`
}

type DetachInternsFromSelfReq struct {
	SessionToken string  `json:"session_token"`
	CourseID     int64   `json:"course_id"`
	InternIDs    []int64 `json:"intern_ids"`
}

type DetachAllInternsFromMentorReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_id"`
	MentorID     int64  `json:"mentor_id"`
}

type DetachAllInternsFromSelfReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_id"`
}

type DetachInternsFromMentorResp struct {
	Message string `json:"message"`
}

type GetMentorInternsReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_ID"`
}

type GetMentorInternsResp struct {
	Interns []MentorInternItem `json:"interns"`
}

// EDU MODULES

type GetEDUReq struct {
	SessionToken string `json:"session_token"`
	ObjectID     int64  `json:"object_id"`
}

type GetTaskResp struct {
	TaskID            int64        `json:"task_id"`
	CreatorID         int64        `json:"creator_id"`
	TaskName          string       `json:"task_name"`
	TaskDescription   string       `json:"task_description"`
	Type              TaskType     `json:"type"`
	TimeLimit         int64        `json:"time_limit"`
	Title             string       `json:"title"`
	Content           string       `json:"content"`
	Condition         string       `json:"condition"`
	AnswerData        *QuizOptions `json:"answer_data,omitempty"`
	AttachingFilesIDs []int64      `json:"attaching_files_ids"`
}

type GetTaskInfoResp struct {
	TaskID          int64    `json:"task_id"`
	CreatorID       int64    `json:"creator_id"`
	TaskName        string   `json:"task_name"`
	TaskDescription string   `json:"task_description"`
	Type            TaskType `json:"type"`
	TimeLimit       int64    `json:"time_limit"`
}

type GetTrackResp struct {
	TrackID           int64   `json:"track_id"`
	Name              string  `json:"name"`
	Description       string  `json:"description"`
	AttachingFilesIDs []int64 `json:"attaching_files_ids"`
}

type GetCourseResp struct {
	CourseID          int64   `json:"course_id"`
	Name              string  `json:"name"`
	Description       string  `json:"description"`
	AttachingFilesIDs []int64 `json:"attaching_files_ids"`
}

// COURSE USERS

type GetCourseUsersReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_id"`
}

type GetCourseInternsResp struct {
	CourseID int64  `json:"course_id"`
	Users    []User `json:"users"`
}

type GetCourseMentorsResp struct {
	CourseID int64  `json:"course_id"`
	Mentors  []User `json:"mentors"`
}

type GetCourseSpectatorsResp struct {
	CourseID   int64  `json:"course_id"`
	Spectators []User `json:"spectstors"`
}

// DEADLINES

type SaveDeadlinesReq struct {
	SessionToken string      `json:"session_token"`
	CourseID     int64       `json:"course_id"`
	TaskIDs      []int64     `json:"task_ids"`
	Deadlines    []time.Time `json:"deadlines"`
}

type RemoveDeadlinesReq struct {
	SessionToken string  `json:"session_token"`
	CourseID     int64   `json:"course_id"`
	TaskIDs      []int64 `json:"task_ids"`
}

type ChangeDeadlinesResp struct {
	Message string `json:"message"`
}

var (
	MessageSucessSaveDeadlines   string = "Дедлайны успешно сохранены!"
	MessageSucessRemoveDeadlines string = "Дедлайны успешно удалены!"
)

type GetDeadlinesReq struct {
	SessionToken string  `json:"session_token"`
	CourseID     int64   `json:"course_id"`
	TaskIDs      []int64 `json:"task_ids"`
}

type GetCourseDeadlinesReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_id"`
}

type GetDeadlinesResp struct {
	Deadlines []TaskDeadline `json:"deadlines"`
}
