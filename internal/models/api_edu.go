package models

// INTERN COURSES

type InternCourseProgress struct {
	CourseID                   int64   `json:"course_id"`
	Title                      string  `json:"title"`
	ShortDescription           string  `json:"short_description"`
	PersonalPercentageProgress float64 `json:"personal_percentage_progress"`
}

type GetInternCoursesReq struct {
	SessionToken string `json:"session_token"`
}

type GetInternCoursesResp struct {
	StudyingCourses []InternCourseProgress `json:"studying_courses"`
}

// INTERN TRACKS

type TrackProgress struct {
	TrackID                    int64   `json:"track_id"`
	Title                      string  `json:"title"`
	ShortDescription           string  `json:"short_description"`
	PersonalPercentageProgress float64 `json:"personal_percentage_progress"`
}

type GetInternCourseTracksReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_id"`
}

type GetInternCourseTracksResp struct {
	CourseID int64           `json:"course_id"`
	Tracks   []TrackProgress `json:"tracks"`
}

// INTERN TASKS

type TaskProgress struct {
	TaskID             int64  `json:"task_id"`
	Title              string `json:"title"`
	ShortDescription   string `json:"short_description"`
	PersonalTaskStatus string `json:"personal_task_status"`
}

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

type CourseProgress struct {
	CourseID                 int64   `json:"course_id"`
	Title                    string  `json:"title"`
	ShortDescription         string  `json:"short_description"`
	CoursePercentageProgress float64 `json:"course_percentage_progress"`
}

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

type TrackStatsProgress struct {
	TrackID                 int64   `json:"track_id"`
	Title                   string  `json:"title"`
	ShortDescription        string  `json:"short_description"`
	TrackPercentageProgress float64 `json:"track_percentage_progress"`
}

type GetCourseTracksStatsReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_id"`
}

type GetCourseTracksStatsResp struct {
	CourseID int64                `json:"course_id"`
	Tracks   []TrackStatsProgress `json:"tracks"`
}

// MENTOR / SPECTATOR TASKS

type TaskStatsProgress struct {
	TaskID                 int64   `json:"task_id"`
	Title                  string  `json:"title"`
	ShortDescription       string  `json:"short_description"`
	TaskPercentageProgress float64 `json:"task_percentage_progress"`
}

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

// EDU MODULES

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

// USER PROFILE

type GetUserProfileReq struct {
	SessionToken  string `json:"session_token"`
	RequestUserID int64  `json:"request_user_ID"`
}

type GetUserProfileResp struct {
	RequestUserID int64  `json:"request_user_ID"`
	Name          string `json:"name"`
	Surname       string `json:"surname"`
	Username      string `json:"username"`
	Email         string `json:"email"`
}

type UpdateUserProfileReq struct {
	SessionToken string `json:"session_token"`
	NewName      string `json:"new_name"`
	NewSurname   string `json:"new_surname"`
	NewUsername  string `json:"new_username"`
	NewEmail     string `json:"new_email"`
}

type UpdateUserPasswordReq struct {
	SessionToken string `json:"session_token"`
	Password     string `json:"password"`
	NewPassword  string `json:"new_password"`
}

type UpdateUserResp struct {
	Message string `json:"message"`
}

var (
	MessageSucessUpdateUserData string = "Данные пользователя успешно обновлены!"
)
