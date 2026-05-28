package api

import (
	"encoding/json"
	"errors"
	"intern-flow/internal/models"
	"net/http"
)

func (s *Server) CreateTaskHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var createTaskReq models.CreateTaskReq
	if err := json.NewDecoder(r.Body).Decode(&createTaskReq); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	var attachments []models.Attachment
	var err error
	if len(createTaskReq.Attachments) > 0 {
		attachments, err = s.engine.GetFileNamesByIDs(r.Context(), createTaskReq.SessionToken, createTaskReq.Attachments)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(models.ErrGetFileNamesByIDs.Wrap(err))
			return
		}
	} else {
		attachments = []models.Attachment{}
	}

	task := models.Task{
		Name:        createTaskReq.TaskName,
		Description: createTaskReq.TaskDescription,
		Type:        models.TaskType(createTaskReq.Type),
		Title:       createTaskReq.Title,
		Content:     createTaskReq.Content,
		Condition:   createTaskReq.Condition,
		AnswerData:  createTaskReq.AnswerData,
		Attachments: attachments,
	}

	taskID, err := s.engine.CreateTask(r.Context(), createTaskReq.SessionToken, &task)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrCreateTask.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.CreateTaskResp{TaskID: taskID})
}

func (s *Server) UpdateTaskHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var updateTaskReq models.UpdateTaskReq
	if err := json.NewDecoder(r.Body).Decode(&updateTaskReq); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	var attachments []models.Attachment
	var err error
	if len(updateTaskReq.NewAttachments) > 0 {
		attachments, err = s.engine.GetFileNamesByIDs(r.Context(), updateTaskReq.SessionToken, updateTaskReq.NewAttachments)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(models.ErrGetFileNamesByIDs.Wrap(err))
			return
		}
	} else {
		attachments = []models.Attachment{}
	}

	task := models.Task{
		TaskID:      updateTaskReq.TaskID,
		Name:        updateTaskReq.NewTaskName,
		Description: updateTaskReq.NewTaskDescription,
		Type:        models.TaskType(updateTaskReq.NewType),
		Title:       updateTaskReq.NewTitle,
		Content:     updateTaskReq.NewContent,
		Condition:   updateTaskReq.NewCondition,
		AnswerData:  updateTaskReq.NewAnswerData,
		Attachments: attachments,
	}

	taskID, err := s.engine.UpdateTask(r.Context(), updateTaskReq.SessionToken, &task)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrUpdateTask.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.UpdateTaskResp{TaskID: taskID})
}

func (s *Server) CreateTrackHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var createTrackReq models.CreateTrackReq
	if err := json.NewDecoder(r.Body).Decode(&createTrackReq); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	var attachments []models.Attachment
	var err error
	if len(createTrackReq.Attachments) > 0 {
		attachments, err = s.engine.GetFileNamesByIDs(r.Context(), createTrackReq.SessionToken, createTrackReq.Attachments)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(models.ErrGetFileNamesByIDs.Wrap(err))
			return
		}
	} else {
		attachments = []models.Attachment{}
	}

	track := models.Track{
		Name:        createTrackReq.Name,
		Description: createTrackReq.Description,
		Attachments: attachments,
	}

	trackID, err := s.engine.CreateTrack(r.Context(), createTrackReq.SessionToken, &track, createTrackReq.AttachedOrderedTasks)
	if err != nil {
		if errors.Is(err, models.ErrAddTasksToTrack) {
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(models.CreateTrackResp{
				TrackID: trackID,
				Warning: "Трек успешно создан, но возникла ошибка при привязке задач. Пожалуйста, отредактируйте трек вручную.",
			})
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrCreateTrack.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.CreateTrackResp{TrackID: trackID})
}

func (s *Server) UpdateTrackHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var updateTrackReq models.UpdateTrackReq
	if err := json.NewDecoder(r.Body).Decode(&updateTrackReq); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	var attachments []models.Attachment
	var err error
	if len(updateTrackReq.NewAttachments) > 0 {
		attachments, err = s.engine.GetFileNamesByIDs(r.Context(), updateTrackReq.SessionToken, updateTrackReq.NewAttachments)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(models.ErrGetFileNamesByIDs.Wrap(err))
			return
		}
	} else {
		attachments = []models.Attachment{}
	}

	track := models.Track{
		TrackID:     updateTrackReq.TrackID,
		Name:        updateTrackReq.NewName,
		Description: updateTrackReq.NewDescription,
		Attachments: attachments,
	}

	trackID, err := s.engine.UpdateTrack(r.Context(), updateTrackReq.SessionToken, &track, updateTrackReq.NewAttachedOrderedTasks)

	if err != nil {
		if errors.Is(err, models.ErrAddTasksToTrack) {
			w.WriteHeader(http.StatusMultiStatus)
			json.NewEncoder(w).Encode(models.UpdateTrackResp{
				TrackID: trackID,
				Warning: "Данные трека успешно изменены, но возникла ошибка при обновлении списка задач. Пожалуйста, попробуйте перепривязать их позже.",
			})
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrUpdateTrack.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.UpdateTrackResp{TrackID: trackID})
}

func (s *Server) CreateCourseHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var createCourseReq models.CreateCourseReq
	if err := json.NewDecoder(r.Body).Decode(&createCourseReq); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	var attachments []models.Attachment
	var err error
	if len(createCourseReq.Attachments) > 0 {
		attachments, err = s.engine.GetFileNamesByIDs(r.Context(), createCourseReq.SessionToken, createCourseReq.Attachments)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(models.ErrGetFileNamesByIDs.Wrap(err))
			return
		}
	} else {
		attachments = []models.Attachment{}
	}

	course := models.Course{
		Name:        createCourseReq.Name,
		Description: createCourseReq.Description,
		Attachments: attachments,
	}

	courseID, err := s.engine.CreateCourse(r.Context(), createCourseReq.SessionToken, &course, createCourseReq.AttachedOrderedTracks)

	if err != nil {
		if errors.Is(err, models.ErrAddTracksToCourse) {
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(models.CreateCourseResp{
				CourseID: courseID,
				Warning:  "Курс успешно создан, но возникла ошибка при привязке треков. Пожалуйста, добавьте их позже через редактирование.",
			})
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrCreateCourse.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.CreateCourseResp{CourseID: courseID})
}

func (s *Server) UpdateCourseHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var updateCourseReq models.UpdateCourseReq
	if err := json.NewDecoder(r.Body).Decode(&updateCourseReq); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	var attachments []models.Attachment
	var err error
	if len(updateCourseReq.NewAttachments) > 0 {
		attachments, err = s.engine.GetFileNamesByIDs(r.Context(), updateCourseReq.SessionToken, updateCourseReq.NewAttachments)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(models.ErrGetFileNamesByIDs.Wrap(err))
			return
		}
	} else {
		attachments = []models.Attachment{}
	}

	course := models.Course{
		Name:        updateCourseReq.NewName,
		Description: updateCourseReq.NewDescription,
		Attachments: attachments,
	}


	courseID, err := s.engine.UpdateCourse(r.Context(), updateCourseReq.SessionToken, &course, updateCourseReq.NewAttachedOrderedTracks)
	
	if err != nil {
		if errors.Is(err, models.ErrAddTracksToCourse) {
			w.WriteHeader(http.StatusMultiStatus)
			json.NewEncoder(w).Encode(models.UpdateCourseResp{
				CourseID: courseID,
				Warning:  "Данные курса успешно изменены, но возникла ошибка при обновлении списка входящих в него треков. Пожалуйста, попробуйте обновить их позже.",
			})
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrUpdateCourse.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.UpdateCourseResp{CourseID: courseID})
}