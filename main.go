package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"cv-evaluation-service/internal/api"
	"cv-evaluation-service/internal/config"
	"cv-evaluation-service/internal/database"
	"cv-evaluation-service/internal/evaluation"
	"cv-evaluation-service/internal/queue"
	"cv-evaluation-service/internal/vector"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Initialize configuration
	cfg := config.Load()

	// Initialize Redis
	redisClient := database.NewRedisClient(cfg.RedisURL)
	defer redisClient.Close()

	// Initialize Qdrant
	qdrantClient := vector.NewQdrantClient(cfg.QdrantURL)

	// Initialize evaluator
	evaluator := evaluation.NewEvaluator(cfg.OpenAIAPIKey)

	// Initialize job queue
	jobQueue := queue.NewJobQueue(redisClient)
	jobQueue.SetEvaluator(evaluator)
	jobQueue.SetQdrantClient(qdrantClient)

	// Initialize vector store with job descriptions and rubrics
	if err := vector.InitializeVectorStore(qdrantClient); err != nil {
		log.Fatalf("Failed to initialize vector store: %v", err)
	}

	// Start background worker for processing jobs
	go jobQueue.StartWorker()

	// Initialize Gin router
	router := gin.Default()

	// Setup API routes
	api.SetupRoutes(router, jobQueue, qdrantClient)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
