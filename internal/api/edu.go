package api

import (
	"encoding/json"
	"errors"
	"intern-flow/internal/models"
	"net/http"
	"time"
)

// 23

// TASK

func (s *Server) CreateTaskHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var createTaskReq models.CreateTaskReq

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&createTaskReq); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if field := GetExtraField(err.Error()); field != nil {
			json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(nil, BuildFieldsComment(GetExpectedFields(createTaskReq), nil, field)))
			return
		}
		json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(err, BuildFieldsComment(GetExpectedFields(createTaskReq), nil, nil)))
		return
	}

	missing := ValidateMissingFields(createTaskReq)
	if len(missing) > 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(models.ErrFieldsMismatch, BuildFieldsComment(GetExpectedFields(createTaskReq), missing, nil)))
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
		TimeLimit:   time.Duration(createTaskReq.TimeLimit),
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
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&updateTaskReq); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if field := GetExtraField(err.Error()); field != nil {
			json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(nil, BuildFieldsComment(GetExpectedFields(updateTaskReq), nil, field)))
			return
		}
		json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(err, BuildFieldsComment(GetExpectedFields(updateTaskReq), nil, nil)))
		return
	}

	missing := ValidateMissingFields(updateTaskReq)
	if len(missing) > 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(models.ErrFieldsMismatch, BuildFieldsComment(GetExpectedFields(updateTaskReq), missing, nil)))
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
		TimeLimit:   time.Duration(updateTaskReq.NewTimeLimit),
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

func (s *Server) GetTaskHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.GetEDUReq

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if field := GetExtraField(err.Error()); field != nil {
			json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(nil, BuildFieldsComment(GetExpectedFields(req), nil, field)))
			return
		}
		json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(err, BuildFieldsComment(GetExpectedFields(req), nil, nil)))
		return
	}

	missing := ValidateMissingFields(req)
	if len(missing) > 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(models.ErrFieldsMismatch, BuildFieldsComment(GetExpectedFields(req), missing, nil)))
		return
	}

	task, err := s.engine.GetTask(r.Context(), req.SessionToken, req.ObjectID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetTask.Wrap(err))
		return
	}

	fileIDs := make([]int64, 0, len(task.Attachments))
	for _, att := range task.Attachments {
		fileIDs = append(fileIDs, att.FileID)
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetTaskResp{
		TaskID:            task.TaskID,
		TaskName:          task.Name,
		TaskDescription:   task.Description,
		Type:              task.Type,
		TimeLimit:         task.TimeLimit.Nanoseconds(),
		Title:             task.Title,
		Content:           task.Content,
		Condition:         task.Condition,
		AnswerData:        task.AnswerData,
		AttachingFilesIDs: fileIDs,
	})
}

func (s *Server) GetTaskInfoHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.GetEDUReq

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if field := GetExtraField(err.Error()); field != nil {
			json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(nil, BuildFieldsComment(GetExpectedFields(req), nil, field)))
			return
		}
		json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(err, BuildFieldsComment(GetExpectedFields(req), nil, nil)))
		return
	}

	missing := ValidateMissingFields(req)
	if len(missing) > 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(models.ErrFieldsMismatch, BuildFieldsComment(GetExpectedFields(req), missing, nil)))
		return
	}

	taskInfo, err := s.engine.GetTaskInfo(r.Context(), req.SessionToken, req.ObjectID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetTask.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetTaskInfoResp{
		TaskID:          taskInfo.TaskID,
		CreatorID:       taskInfo.CreatorID,
		TaskName:        taskInfo.Name,
		TaskDescription: taskInfo.Description,
		Type:            taskInfo.Type,
		TimeLimit:       taskInfo.TimeLimit.Nanoseconds(),
	})
}

func (s *Server) DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.DeleteTaskReq
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if field := GetExtraField(err.Error()); field != nil {
			json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(nil, BuildFieldsComment(GetExpectedFields(req), nil, field)))
			return
		}
		json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(err, BuildFieldsComment(GetExpectedFields(req), nil, nil)))
		return
	}

	missing := ValidateMissingFields(req)
	if len(missing) > 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(models.ErrFieldsMismatch, BuildFieldsComment(GetExpectedFields(req), missing, nil)))
		return
	}

	if err := s.engine.DeleteTask(r.Context(), req.SessionToken, req.TaskID); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrDeleteTask.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.DeleteTaskResp{Message: models.MessageSucessDeleteTask})
}

// TRACK

func (s *Server) CreateTrackHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var createTrackReq models.CreateTrackReq
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&createTrackReq); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if field := GetExtraField(err.Error()); field != nil {
			json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(nil, BuildFieldsComment(GetExpectedFields(createTrackReq), nil, field)))
			return
		}
		json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(err, BuildFieldsComment(GetExpectedFields(createTrackReq), nil, nil)))
		return
	}

	missing := ValidateMissingFields(createTrackReq)
	if len(missing) > 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(models.ErrFieldsMismatch, BuildFieldsComment(GetExpectedFields(createTrackReq), missing, nil)))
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

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&updateTrackReq); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if field := GetExtraField(err.Error()); field != nil {
			json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(nil, BuildFieldsComment(GetExpectedFields(updateTrackReq), nil, field)))
			return
		}
		json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(err, BuildFieldsComment(GetExpectedFields(updateTrackReq), nil, nil)))
		return
	}

	missing := ValidateMissingFields(updateTrackReq)
	if len(missing) > 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(models.ErrFieldsMismatch, BuildFieldsComment(GetExpectedFields(updateTrackReq), missing, nil)))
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

func (s *Server) GetTrackHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.GetEDUReq

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if field := GetExtraField(err.Error()); field != nil {
			json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(nil, BuildFieldsComment(GetExpectedFields(req), nil, field)))
			return
		}
		json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(err, BuildFieldsComment(GetExpectedFields(req), nil, nil)))
		return
	}

	missing := ValidateMissingFields(req)
	if len(missing) > 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(models.ErrFieldsMismatch, BuildFieldsComment(GetExpectedFields(req), missing, nil)))
		return
	}

	track, err := s.engine.GetTrack(r.Context(), req.SessionToken, req.ObjectID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetTrack.Wrap(err))
		return
	}

	fileIDs := make([]int64, 0, len(track.Attachments))
	for _, att := range track.Attachments {
		fileIDs = append(fileIDs, att.FileID)
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetTrackResp{
		TrackID:           track.TrackID,
		Name:              track.Name,
		Description:       track.Description,
		AttachingFilesIDs: fileIDs,
	})
}

func (s *Server) DeleteTrackHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.DeleteTrackReq

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if field := GetExtraField(err.Error()); field != nil {
			json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(nil, BuildFieldsComment(GetExpectedFields(req), nil, field)))
			return
		}
		json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(err, BuildFieldsComment(GetExpectedFields(req), nil, nil)))
		return
	}

	missing := ValidateMissingFields(req)
	if len(missing) > 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(models.ErrFieldsMismatch, BuildFieldsComment(GetExpectedFields(req), missing, nil)))
		return
	}

	if err := s.engine.DeleteTrack(r.Context(), req.SessionToken, req.TrackID); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrDeleteTrack.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.DeleteTrackResp{Message: models.MessageSucessDeleteTrack})
}

// COURSE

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

func (s *Server) GetCourseHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.GetEDUReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	course, err := s.engine.GetCourse(r.Context(), req.SessionToken, req.ObjectID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetCourse.Wrap(err))
		return
	}

	fileIDs := make([]int64, 0, len(course.Attachments))
	for _, att := range course.Attachments {
		fileIDs = append(fileIDs, att.FileID)
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetCourseResp{
		CourseID:          course.CourseID,
		Name:              course.Name,
		Description:       course.Description,
		AttachingFilesIDs: fileIDs,
	})
}

func (s *Server) DeleteCourseHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.DeleteCourseReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	if err := s.engine.DeleteCourse(r.Context(), req.SessionToken, req.CourseID); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrDeleteCourse.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.DeleteCourseResp{Message: models.MessageSucessDeleteCourse})
}

// ATTACH

func (s *Server) AddTaskToTrackHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var addTaskToTrackReq models.AddTaskToTrackReq
	if err := json.NewDecoder(r.Body).Decode(&addTaskToTrackReq); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	err := s.engine.AddTaskToTrack(r.Context(), addTaskToTrackReq.SessionToken, addTaskToTrackReq.TrackID, addTaskToTrackReq.TaskID, addTaskToTrackReq.Position)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrTaskAttach.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.AddTaskToTrackResp{Message: "Задача успешно добавлена к треку"})
}

func (s *Server) AddTrackToCourseHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var addTrackToCourseReq models.AddTrackToCourseReq
	if err := json.NewDecoder(r.Body).Decode(&addTrackToCourseReq); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	err := s.engine.AddTrackToCourse(r.Context(), addTrackToCourseReq.SessionToken, addTrackToCourseReq.CourseID, addTrackToCourseReq.TrackID, addTrackToCourseReq.Position)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrTrackAttach.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.AddTrackToCourseResp{Message: "Трек успешно добавлен к курсу"})
}

// REMOVE

func (s *Server) RemoveTaskFromTrackByIDHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req models.RemoveTaskFromTrackByIDReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	if err := s.engine.RemoveTaskFromTrackByID(r.Context(), req.SessionToken, req.TrackID, req.TaskID); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrTaskDetach.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.RemoveResponse{Message: "Задача успешно откреплена от трека по ID"})
}

func (s *Server) RemoveTaskFromTrackByPositionHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req models.RemoveTaskFromTrackByPositionReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	if err := s.engine.RemoveTaskFromTrackByPosition(r.Context(), req.SessionToken, req.TrackID, req.Position); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrTaskDetach.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.RemoveResponse{Message: "Задача успешно откреплена от трека по позиции"})
}

func (s *Server) RemoveTrackFromCourseByIDHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req models.RemoveTrackFromCourseByIDReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	if err := s.engine.RemoveTrackFromCourseByID(r.Context(), req.SessionToken, req.CourseID, req.TrackID); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrTrackDetach.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.RemoveResponse{Message: "Трек успешно откреплен от курса по ID"})
}

func (s *Server) RemoveTrackFromCourseByPositionHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req models.RemoveTrackFromCourseByPositionReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	if err := s.engine.RemoveTrackFromCourseByPosition(r.Context(), req.SessionToken, req.CourseID, req.Position); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrTrackDetach.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.RemoveResponse{Message: "Трек успешно откреплен от курса по позиции"})
}

// DEADLINES

func (s *Server) AddDeadlinesHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.SaveDeadlinesReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	err := s.engine.AddDeadlines(r.Context(), req.SessionToken, req.CourseID, req.TaskIDs, req.Deadlines)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrAddDeadlines.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.ChangeDeadlinesResp{Message: models.MessageSucessSaveDeadlines})
}

func (s *Server) UpdateDeadlinesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req models.SaveDeadlinesReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	err := s.engine.UpdateDeadlines(r.Context(), req.SessionToken, req.CourseID, req.TaskIDs, req.Deadlines)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrUpdateDeadlines.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.ChangeDeadlinesResp{Message: models.MessageSucessSaveDeadlines})
}

func (s *Server) DeleteDeadlinesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req models.RemoveDeadlinesReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	err := s.engine.DeleteDeadlines(r.Context(), req.SessionToken, req.CourseID, req.TaskIDs)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrRemoveDeadlines.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.ChangeDeadlinesResp{Message: models.MessageSucessRemoveDeadlines})
}

func (s *Server) GetDeadlinesHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.GetDeadlinesReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	deadlines, err := s.engine.GetDeadlines(r.Context(), req.SessionToken, req.CourseID, req.TaskIDs)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetDeadlines.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetDeadlinesResp{Deadlines: deadlines})
}

func (s *Server) GetCourseDeadlinesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req models.GetCourseDeadlinesReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	deadlines, err := s.engine.GetCourseDeadlines(r.Context(), req.SessionToken, req.CourseID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetCourseDeadlines.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetDeadlinesResp{Deadlines: deadlines})
}
