package models

type InternCourseProgress struct {
	CourseID                   int64   `json:"course_id"`
	Title                      string  `json:"title"`
	Description                string  `json:"description"`
	PersonalPercentageProgress float64 `json:"personal_percentage_progress"`
}

type GetInternCoursesReq struct {
	SessionToken string `json:"session_token"`
}

type GetInternCoursesResp struct {
	StudyingCourses []InternCourseProgress `json:"studying_courses"`
}
