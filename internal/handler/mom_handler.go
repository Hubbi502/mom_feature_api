package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"mom_feature/internal/config"
	"mom_feature/internal/dto"
	"mom_feature/internal/service"
)

// MOMHandler handles MOM-related HTTP requests
type MOMHandler struct {
	cfg           *config.Config
	jobProcessor  *service.JobProcessor
	ffmpegService *service.FFmpegService
}

// NewMOMHandler creates a new MOM handler
func NewMOMHandler(cfg *config.Config, jobProcessor *service.JobProcessor, ffmpegService *service.FFmpegService) *MOMHandler {
	return &MOMHandler{
		cfg:           cfg,
		jobProcessor:  jobProcessor,
		ffmpegService: ffmpegService,
	}
}

// UploadVideo handles video file upload
func (h *MOMHandler) UploadVideo(w http.ResponseWriter, r *http.Request) {
	// Parse multipart form (limit to configured max size)
	maxSize := h.cfg.MaxVideoSizeMB * 1024 * 1024
	if err := r.ParseMultipartForm(maxSize); err != nil {
		respondError(w, http.StatusBadRequest, "file too large or invalid form")
		return
	}

	file, header, err := r.FormFile("video")
	if err != nil {
		respondError(w, http.StatusBadRequest, "video file is required")
		return
	}
	defer file.Close()

	// Validate file extension
	ext := strings.ToLower(filepath.Ext(header.Filename))
	allowedExts := map[string]bool{".mp4": true, ".mov": true, ".avi": true, ".mkv": true, ".webm": true}
	if !allowedExts[ext] {
		respondError(w, http.StatusBadRequest, "unsupported video format. Allowed: mp4, mov, avi, mkv, webm")
		return
	}

	// Create upload directory if not exists
	if err := os.MkdirAll(h.cfg.UploadDir, 0755); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to create upload directory")
		return
	}

	// Generate unique filename
	filename := fmt.Sprintf("%d_%s%s", time.Now().Unix(), uuid.New().String()[:8], ext)
	filePath := filepath.Join(h.cfg.UploadDir, filename)

	// Save file
	dst, err := os.Create(filePath)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to save file")
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		os.Remove(filePath)
		respondError(w, http.StatusInternalServerError, "failed to save file")
		return
	}

	// Create processing job
	job := h.jobProcessor.CreateJob(filename, filePath)

	// Start processing in background
	h.jobProcessor.StartProcessing(job.ID.String())

	respondJSON(w, http.StatusCreated, dto.UploadVideoResponse{
		Success: true,
		JobID:   job.ID.String(),
		Message: "Video uploaded successfully. Processing started.",
	})
}

// GetJobStatus returns the status of a processing job
func (h *MOMHandler) GetJobStatus(w http.ResponseWriter, r *http.Request) {
	jobID := chi.URLParam(r, "id")
	if jobID == "" {
		respondError(w, http.StatusBadRequest, "job ID is required")
		return
	}

	job, err := h.jobProcessor.GetJob(jobID)
	if err != nil {
		respondError(w, http.StatusNotFound, "job not found")
		return
	}

	respondJSON(w, http.StatusOK, dto.JobStatusResponse{
		Success: true,
		Job:     job,
	})
}

// ServePDF serves the generated PDF file
func (h *MOMHandler) ServePDF(w http.ResponseWriter, r *http.Request) {
	filename := chi.URLParam(r, "filename")
	if filename == "" {
		respondError(w, http.StatusBadRequest, "filename is required")
		return
	}

	// Security: prevent directory traversal
	if strings.Contains(filename, "..") || strings.Contains(filename, "/") || strings.Contains(filename, "\\") {
		respondError(w, http.StatusBadRequest, "invalid filename")
		return
	}

	filePath := filepath.Join(h.cfg.UploadDir, filename)

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		respondError(w, http.StatusNotFound, "file not found")
		return
	}

	// Serve the file
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	http.ServeFile(w, r, filePath)
}

// HealthCheck returns the health status of the service
func (h *MOMHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	// Check FFmpeg availability
	ffmpegOK := h.ffmpegService.IsInstalled()

	status := map[string]interface{}{
		"status":        "ok",
		"ffmpeg_status": ffmpegOK,
		"timestamp":     time.Now().Unix(),
	}

	if !ffmpegOK {
		status["status"] = "degraded"
		status["warning"] = "FFmpeg not available"
	}

	respondJSON(w, http.StatusOK, status)
}

// Helper functions
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Failed to encode JSON response: %v", err)
	}
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, dto.ErrorResponse{
		Success: false,
		Error:   message,
	})
}
