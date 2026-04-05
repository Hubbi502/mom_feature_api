package domain

import (
	"time"

	"github.com/google/uuid"
)

// JobStatus represents the status of a video processing job
type JobStatus string

const (
	JobStatusPending      JobStatus = "pending"
	JobStatusExtracting   JobStatus = "extracting_audio"
	JobStatusTranscribing JobStatus = "transcribing"
	JobStatusGenerating   JobStatus = "generating_mom"
	JobStatusCreatingPDF  JobStatus = "creating_pdf"
	JobStatusCompleted    JobStatus = "completed"
	JobStatusFailed       JobStatus = "failed"
)

// VideoUploadJob represents a video processing job
type VideoUploadJob struct {
	ID            uuid.UUID       `json:"id"`
	VideoFileName string          `json:"video_file_name"`
	VideoFilePath string          `json:"video_file_path"`
	AudioFilePath string          `json:"audio_file_path,omitempty"`
	Status        JobStatus       `json:"status"`
	Progress      int             `json:"progress"` // 0-100
	Error         string          `json:"error,omitempty"`
	Result        *ProcessResult  `json:"result,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
	CompletedAt   *time.Time      `json:"completed_at,omitempty"`
}

// ProcessResult contains the final results of video processing
type ProcessResult struct {
	Transcription string          `json:"transcription"`
	MOMMarkdown   string          `json:"mom_markdown"`
	ExtractedTasks []TaskItem     `json:"extracted_tasks"`
	PDFFileName   string          `json:"pdf_file_name"`
	PDFFilePath   string          `json:"pdf_file_path"`
	PDFURL        string          `json:"pdf_url"`
}

// TaskItem represents an extracted action item from the meeting
type TaskItem struct {
	Title        string `json:"title"`
	AssigneeHint string `json:"assignee_hint,omitempty"`
	DueDateHint  string `json:"due_date_hint,omitempty"`
	Priority     string `json:"priority"` // low, medium, high
	Description  string `json:"description,omitempty"`
}

// TranscriptionResult represents the result from Groq Whisper API
type TranscriptionResult struct {
	Text     string  `json:"text"`
	Duration float64 `json:"duration,omitempty"`
	Language string  `json:"language,omitempty"`
}

// MOMGenerationResult represents the result from Groq Llama API
type MOMGenerationResult struct {
	MOMMarkdown    string     `json:"mom_markdown"`
	ExtractedTasks []TaskItem `json:"extracted_tasks"`
}
