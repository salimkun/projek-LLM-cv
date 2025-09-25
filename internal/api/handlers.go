package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"cv-evaluation-service/internal/models"
	"cv-evaluation-service/internal/queue"
	"cv-evaluation-service/internal/vector"
)

type Handlers struct {
	jobQueue      *queue.JobQueue
	qdrantClient  *vector.QdrantClient
}

func NewHandlers(jobQueue *queue.JobQueue, qdrantClient *vector.QdrantClient) *Handlers {
	return &Handlers{
		jobQueue:     jobQueue,
		qdrantClient: qdrantClient,
	}
}

// UploadHandler handles file uploads (CV and project reports)
func (h *Handlers) UploadHandler(c *gin.Context) {
	// Parse multipart form
	err := c.Request.ParseMultipartForm(32 << 20) // 32 MB max
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse multipart form"})
		return
	}

	// Get files
	cvFile, cvHeader, err := c.Request.FormFile("cv")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "CV file is required"})
		return
	}
	defer cvFile.Close()

	projectFile, projectHeader, err := c.Request.FormFile("project_report")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Project report file is required"})
		return
	}
	defer projectFile.Close()

	// Get job description
	jobDescription := c.PostForm("job_description")
	if jobDescription == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Job description is required"})
		return
	}

	// Create uploads directory if it doesn't exist
	uploadsDir := "uploads"
	if err := os.MkdirAll(uploadsDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create uploads directory"})
		return
	}

	// Generate unique filenames
	jobID := uuid.New().String()
	cvFilename := fmt.Sprintf("%s_cv_%s", jobID, cvHeader.Filename)
	projectFilename := fmt.Sprintf("%s_project_%s", jobID, projectHeader.Filename)

	// Save CV file
	cvPath := filepath.Join(uploadsDir, cvFilename)
	cvDst, err := os.Create(cvPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create CV file"})
		return
	}
	defer cvDst.Close()

	if _, err := io.Copy(cvDst, cvFile); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save CV file"})
		return
	}

	// Save project file
	projectPath := filepath.Join(uploadsDir, projectFilename)
	projectDst, err := os.Create(projectPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create project file"})
		return
	}
	defer projectDst.Close()

	if _, err := io.Copy(projectDst, projectFile); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save project file"})
		return
	}

	// Extract text from files
	cvText, err := h.extractTextFromFile(cvPath, cvHeader.Filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to extract CV text: %v", err)})
		return
	}

	projectText, err := h.extractTextFromFile(projectPath, projectHeader.Filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to extract project text: %v", err)})
		return
	}

	// Create evaluation request
	evalRequest := models.EvaluationRequest{
		JobDescription: jobDescription,
		CVText:         cvText,
		ProjectReport:  projectText,
	}

	// Store the request for later processing
	ctx := context.Background()
	if err := h.jobQueue.StoreRequest(ctx, jobID, evalRequest); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store evaluation request"})
		return
	}

	// Clean up files after processing
	defer func() {
		os.Remove(cvPath)
		os.Remove(projectPath)
	}()

	c.JSON(http.StatusOK, gin.H{
		"message": "Files uploaded successfully",
		"job_id":  jobID,
	})
}

// EvaluateHandler starts the evaluation process
func (h *Handlers) EvaluateHandler(c *gin.Context) {
	var req models.EvaluationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate job ID
	jobID := uuid.New().String()

	// Create job
	job := models.Job{
		ID:             jobID,
		JobDescription: req.JobDescription,
		CVText:         req.CVText,
		ProjectReport:  req.ProjectReport,
		Status:         "queued",
		CreatedAt:      time.Now(),
	}

	// Store job in Redis
	ctx := context.Background()
	if err := h.jobQueue.StoreJob(ctx, job); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store job"})
		return
	}

	// Queue the job for processing
	if err := h.jobQueue.QueueJob(ctx, jobID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to queue job"})
		return
	}

	response := models.EvaluationResponse{
		ID:     jobID,
		Status: "queued",
	}

	c.JSON(http.StatusOK, response)
}

// GetResultHandler retrieves the evaluation result
func (h *Handlers) GetResultHandler(c *gin.Context) {
	jobID := c.Param("id")
	if jobID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Job ID is required"})
		return
	}

	ctx := context.Background()
	job, err := h.jobQueue.GetJob(ctx, jobID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
		return
	}

	// Create response based on job status
	response := models.EvaluationResult{
		ID:     job.ID,
		Status: job.Status,
	}

	if job.Status == "completed" {
		response.Result = job.Result
	} else if job.Status == "failed" {
		response.Error = job.Error
	}

	c.JSON(http.StatusOK, response)
}

// extractTextFromFile extracts text from various file formats
func (h *Handlers) extractTextFromFile(filePath, filename string) (string, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	
	switch ext {
	case ".txt":
		return h.extractTextFromTxt(filePath)
	case ".pdf":
		return h.extractTextFromPdf(filePath)
	case ".docx":
		return h.extractTextFromDocx(filePath)
	default:
		// For unsupported formats, try to read as plain text
		return h.extractTextFromTxt(filePath)
	}
}

func (h *Handlers) extractTextFromTxt(filePath string) (string, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func (h *Handlers) extractTextFromPdf(filePath string) (string, error) {
	// Simplified PDF text extraction
	// In a real implementation, you would use a proper PDF library
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	
	// This is a placeholder - in reality, you'd use a PDF parsing library
	// For now, we'll return the raw content (which won't be readable)
	// In production, use libraries like unidoc/unipdf or similar
	return string(content), nil
}

func (h *Handlers) extractTextFromDocx(filePath string) (string, error) {
	// Simplified DOCX text extraction
	// In a real implementation, you would use a proper DOCX library
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	
	// This is a placeholder - in reality, you'd use a DOCX parsing library
	// For now, we'll return the raw content (which won't be readable)
	// In production, use libraries like unidoc/unioffice or similar
	return string(content), nil
}
