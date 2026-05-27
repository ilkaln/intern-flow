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

// CREATED COURSES

type GetCreatedCoursesReq struct {
	SessionToken string `json:"session_token"`
}

type GetCreatedCoursesResp struct {
	CreatedCourses []CourseProgress `json:"created_courses"`
}
