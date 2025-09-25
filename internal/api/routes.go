package api

import (
	"github.com/gin-gonic/gin"
	"cv-evaluation-service/internal/queue"
	"cv-evaluation-service/internal/vector"
)

func SetupRoutes(router *gin.Engine, jobQueue *queue.JobQueue, qdrantClient *vector.QdrantClient) {
	handlers := NewHandlers(jobQueue, qdrantClient)

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})

	// API routes
	api := router.Group("/api/v1")
	{
		// File upload endpoint
		api.POST("/upload", handlers.UploadHandler)
		
		// Evaluation endpoints
		api.POST("/evaluate", handlers.EvaluateHandler)
		api.GET("/result/:id", handlers.GetResultHandler)
	}
}
