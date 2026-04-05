package service

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"mom_feature/internal/domain"
)

// JobProcessor manages background video processing jobs
type JobProcessor struct {
	jobs         map[string]*domain.VideoUploadJob
	mu           sync.RWMutex
	ffmpegSvc    *FFmpegService
	groqSvc      *GroqService
	pdfSvc       *PDFService
	baseURL      string
}

// NewJobProcessor creates a new job processor
func NewJobProcessor(ffmpegSvc *FFmpegService, groqSvc *GroqService, pdfSvc *PDFService, baseURL string) *JobProcessor {
	return &JobProcessor{
		jobs:      make(map[string]*domain.VideoUploadJob),
		ffmpegSvc: ffmpegSvc,
		groqSvc:   groqSvc,
		pdfSvc:    pdfSvc,
		baseURL:   baseURL,
	}
}

// CreateJob creates a new processing job
func (p *JobProcessor) CreateJob(videoFileName, videoFilePath string) *domain.VideoUploadJob {
	job := &domain.VideoUploadJob{
		ID:            uuid.New(),
		VideoFileName: videoFileName,
		VideoFilePath: videoFilePath,
		Status:        domain.JobStatusPending,
		Progress:      0,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	p.mu.Lock()
	p.jobs[job.ID.String()] = job
	p.mu.Unlock()

	return job
}

// GetJob retrieves a job by ID
func (p *JobProcessor) GetJob(jobID string) (*domain.VideoUploadJob, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	job, exists := p.jobs[jobID]
	if !exists {
		return nil, fmt.Errorf("job not found")
	}

	return job, nil
}

// StartProcessing starts background processing of a job
func (p *JobProcessor) StartProcessing(jobID string) {
	go func() {
		if err := p.processJob(jobID); err != nil {
			log.Printf("Job %s failed: %v", jobID, err)
			p.updateJobStatus(jobID, domain.JobStatusFailed, 0, err.Error())
		}
	}()
}

func (p *JobProcessor) processJob(jobID string) error {
	job, err := p.GetJob(jobID)
	if err != nil {
		return err
	}

	// Step 1: Extract audio
	p.updateJobStatus(jobID, domain.JobStatusExtracting, 10, "")
	audioPath, err := p.ffmpegSvc.ExtractAudio(job.VideoFilePath)
	if err != nil {
		return fmt.Errorf("audio extraction failed: %w", err)
	}
	p.updateJobAudioPath(jobID, audioPath)

	// Step 2: Transcribe audio
	p.updateJobStatus(jobID, domain.JobStatusTranscribing, 40, "")
	transcription, err := p.groqSvc.TranscribeAudio(audioPath)
	if err != nil {
		return fmt.Errorf("transcription failed: %w", err)
	}

	// Step 3: Generate MOM
	p.updateJobStatus(jobID, domain.JobStatusGenerating, 60, "")
	momResult, err := p.groqSvc.GenerateMOM(transcription.Text)
	if err != nil {
		return fmt.Errorf("MOM generation failed: %w", err)
	}

	// Step 4: Create PDF
	p.updateJobStatus(jobID, domain.JobStatusCreatingPDF, 80, "")
	pdfPath, err := p.pdfSvc.GenerateMOMPDF(momResult.MOMMarkdown, jobID)
	if err != nil {
		return fmt.Errorf("PDF generation failed: %w", err)
	}

	// Step 5: Complete
	result := &domain.ProcessResult{
		Transcription:  transcription.Text,
		MOMMarkdown:    momResult.MOMMarkdown,
		ExtractedTasks: momResult.ExtractedTasks,
		PDFFilePath:    pdfPath,
		PDFFileName:    pdfPath[len(pdfPath)-40:], // get filename from path
		PDFURL:         fmt.Sprintf("%s/api/v1/mom/pdf/%s", p.baseURL, pdfPath[len(pdfPath)-40:]),
	}

	p.completeJob(jobID, result)
	return nil
}

func (p *JobProcessor) updateJobStatus(jobID string, status domain.JobStatus, progress int, errorMsg string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if job, exists := p.jobs[jobID]; exists {
		job.Status = status
		job.Progress = progress
		job.Error = errorMsg
		job.UpdatedAt = time.Now()
	}
}

func (p *JobProcessor) updateJobAudioPath(jobID string, audioPath string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if job, exists := p.jobs[jobID]; exists {
		job.AudioFilePath = audioPath
		job.UpdatedAt = time.Now()
	}
}

func (p *JobProcessor) completeJob(jobID string, result *domain.ProcessResult) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if job, exists := p.jobs[jobID]; exists {
		now := time.Now()
		job.Status = domain.JobStatusCompleted
		job.Progress = 100
		job.Result = result
		job.UpdatedAt = now
		job.CompletedAt = &now
	}
}
