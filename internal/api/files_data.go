package api

import (
	"encoding/json"
	"intern-flow/internal/models"
	"net/http"
	"strconv"
	"strings"
)

const (
	maxMultipartSize = 21 * 1024 * 1024
	maxFileSize      = 20 * 1024 * 1024
)

func (s *Server) UploadFileHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	r.Body = http.MaxBytesReader(w, r.Body, maxMultipartSize)

	if err := r.ParseMultipartForm(maxMultipartSize); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrFileTooLarge.Wrap(err))
		return
	}

	defer r.MultipartForm.RemoveAll()

	token := r.FormValue("session_token")
	fileName := r.FormValue("file_name")
	fileDescription := r.FormValue("file_description")
	file, header, err := r.FormFile("file")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetFileData.Wrap(err))
		return
	}
	defer file.Close()

	if header.Size > maxFileSize {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrFileTooLarge)
		return
	}

	if fileName == "" {
		fileName = header.Filename
	}

	fileMetadata := models.FileMetadata{
		Name:        fileName,
		Description: fileDescription,
		SizeBytes:   header.Size,
	}

	fileID, err := s.engine.UploadFile(r.Context(), token, &fileMetadata, file)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrUploadingFile.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.UploadFileResp{FileID: fileID})
}

func (s *Server) DownloadFileHandler(w http.ResponseWriter, r *http.Request) {

	token := r.Header.Get("X-Session-Token")
	if token == "" {
		authHeader := r.Header.Get("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			token = strings.TrimPrefix(authHeader, "Bearer ")
		}
	}

	fileID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	fileMetadata, err := s.engine.GetFileMetadata(r.Context(), token, fileID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetFileMetadata.Wrap(err))
		return
	}

	w.Header().Set("Content-Disposition", "attachment; filename=\""+fileMetadata.Name+"\"")
	w.Header().Set("Content-Type", "application/octet-stream")

	http.ServeFile(w, r, fileMetadata.StoragePath)
}

func (s *Server) GetFileMetadataHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.GetFileMetadataReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	fileMetadata, err := s.engine.GetFileMetadata(r.Context(), req.SessionToken, req.FileID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetFileMetadata.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetFileMetadataResp{FileMetadata: *fileMetadata})
}

func (s *Server) GetMyFilesMetadataHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.GetMyFilesMetadataReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	filesMetadata, err := s.engine.GetMyFilesMetadata(r.Context(), req.SessionToken)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetFileMetadata.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetMyFilesMetadataResp{FilesMetadata: filesMetadata})
}
