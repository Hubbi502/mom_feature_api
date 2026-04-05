package dto

import "mom_feature/internal/domain"

// UploadVideoResponse is returned when a video is successfully uploaded
type UploadVideoResponse struct {
	Success bool   `json:"success"`
	JobID   string `json:"job_id"`
	Message string `json:"message"`
}

// JobStatusResponse returns the current status of a processing job
type JobStatusResponse struct {
	Success bool              `json:"success"`
	Job     *domain.VideoUploadJob `json:"job"`
}

// ErrorResponse is returned when an error occurs
type ErrorResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
}
