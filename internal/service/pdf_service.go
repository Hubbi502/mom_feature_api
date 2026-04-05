package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jung-kurt/gofpdf"
	"mom_feature/internal/config"
)

// PDFService handles PDF generation from MOM content
type PDFService struct {
	cfg *config.Config
}

// NewPDFService creates a new PDF service
func NewPDFService(cfg *config.Config) *PDFService {
	return &PDFService{cfg: cfg}
}

// GenerateMOMPDF creates a PDF from MOM markdown content
func (s *PDFService) GenerateMOMPDF(momMarkdown string, jobID string) (string, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	// Header
	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(0, 10, "MINUTES OF MEETING")
	pdf.Ln(12)

	// Timestamp
	pdf.SetFont("Arial", "I", 10)
	pdf.Cell(0, 5, fmt.Sprintf("Generated: %s", time.Now().Format("2006-01-02 15:04:05")))
	pdf.Ln(10)

	// Content - Parse markdown to simple text
	pdf.SetFont("Arial", "", 11)
	lines := strings.Split(momMarkdown, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			pdf.Ln(5)
			continue
		}

		// Handle headers
		if strings.HasPrefix(line, "# ") {
			pdf.SetFont("Arial", "B", 14)
			pdf.MultiCell(0, 7, strings.TrimPrefix(line, "# "), "", "", false)
			pdf.Ln(3)
			pdf.SetFont("Arial", "", 11)
		} else if strings.HasPrefix(line, "## ") {
			pdf.SetFont("Arial", "B", 12)
			pdf.MultiCell(0, 6, strings.TrimPrefix(line, "## "), "", "", false)
			pdf.Ln(2)
			pdf.SetFont("Arial", "", 11)
		} else if strings.HasPrefix(line, "### ") {
			pdf.SetFont("Arial", "B", 11)
			pdf.MultiCell(0, 6, strings.TrimPrefix(line, "### "), "", "", false)
			pdf.Ln(2)
			pdf.SetFont("Arial", "", 11)
		} else if strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") {
			// Bullet points
			pdf.SetFont("Arial", "", 11)
			pdf.Cell(5, 6, "")
			pdf.MultiCell(0, 6, "• "+strings.TrimPrefix(strings.TrimPrefix(line, "- "), "* "), "", "", false)
		} else if len(line) > 0 && line[0] >= '0' && line[0] <= '9' && strings.Contains(line, ".") {
			// Numbered lists
			pdf.MultiCell(0, 6, line, "", "", false)
		} else {
			// Regular text
			pdf.MultiCell(0, 6, line, "", "", false)
		}
	}

	// Save to file
	filename := fmt.Sprintf("mom_%s_%d.pdf", jobID, time.Now().Unix())
	pdfPath := filepath.Join(s.cfg.UploadDir, filename)

	if err := pdf.OutputFileAndClose(pdfPath); err != nil {
		return "", fmt.Errorf("failed to create PDF: %w", err)
	}

	// Verify file was created
	if _, err := os.Stat(pdfPath); os.IsNotExist(err) {
		return "", fmt.Errorf("PDF file was not created")
	}

	return pdfPath, nil
}
