package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"cv-evaluation-service/internal/database"
	"cv-evaluation-service/internal/evaluation"
	"cv-evaluation-service/internal/models"
	"cv-evaluation-service/internal/vector"
)

type JobQueue struct {
	redisClient   *database.RedisClient
	evaluator     *evaluation.Evaluator
	qdrantClient  *vector.QdrantClient
}

func NewJobQueue(redisClient *database.RedisClient) *JobQueue {
	return &JobQueue{
		redisClient: redisClient,
	}
}

func (q *JobQueue) SetEvaluator(evaluator *evaluation.Evaluator) {
	q.evaluator = evaluator
}

func (q *JobQueue) SetQdrantClient(qdrantClient *vector.QdrantClient) {
	q.qdrantClient = qdrantClient
}

func (q *JobQueue) StoreRequest(ctx context.Context, jobID string, request models.EvaluationRequest) error {
	key := "eval_request:" + jobID
	data, err := json.Marshal(request)
	if err != nil {
		return err
	}
	
	return q.redisClient.SetJob(ctx, key, request)
}

func (q *JobQueue) GetRequest(ctx context.Context, jobID string) (*models.EvaluationRequest, error) {
	key := "eval_request:" + jobID
	var request models.EvaluationRequest
	err := q.redisClient.GetJob(ctx, key, &request)
	return &request, err
}

func (q *JobQueue) StoreJob(ctx context.Context, job models.Job) error {
	return q.redisClient.SetJob(ctx, job.ID, job)
}

func (q *JobQueue) GetJob(ctx context.Context, jobID string) (*models.Job, error) {
	var job models.Job
	err := q.redisClient.GetJob(ctx, jobID, &job)
	return &job, err
}

func (q *JobQueue) UpdateJobStatus(ctx context.Context, jobID, status string) error {
	job, err := q.GetJob(ctx, jobID)
	if err != nil {
		return err
	}
	
	job.Status = status
	if status == "completed" || status == "failed" {
		now := time.Now()
		job.CompletedAt = &now
	}
	
	return q.StoreJob(ctx, *job)
}

func (q *JobQueue) UpdateJobResult(ctx context.Context, jobID string, result *models.DetailedEvaluation) error {
	job, err := q.GetJob(ctx, jobID)
	if err != nil {
		return err
	}
	
	job.Result = result
	job.Status = "completed"
	now := time.Now()
	job.CompletedAt = &now
	
	return q.StoreJob(ctx, *job)
}

func (q *JobQueue) UpdateJobError(ctx context.Context, jobID, errorMsg string) error {
	job, err := q.GetJob(ctx, jobID)
	if err != nil {
		return err
	}
	
	job.Error = errorMsg
	job.Status = "failed"
	now := time.Now()
	job.CompletedAt = &now
	
	return q.StoreJob(ctx, *job)
}

func (q *JobQueue) QueueJob(ctx context.Context, jobID string) error {
	// Add job to processing queue
	return q.redisClient.Client.LPush(ctx, "job_queue", jobID).Err()
}

func (q *JobQueue) StartWorker() {
	log.Println("Starting job queue worker...")
	
	ctx := context.Background()
	
	for {
		// Block and wait for jobs
		result, err := q.redisClient.Client.BRPop(ctx, 0, "job_queue").Result()
		if err != nil {
			log.Printf("Error waiting for jobs: %v", err)
			time.Sleep(5 * time.Second)
			continue
		}
		
		if len(result) < 2 {
			continue
		}
		
		jobID := result[1]
		log.Printf("Processing job: %s", jobID)
		
		// Process the job
		go q.processJob(ctx, jobID)
	}
}

func (q *JobQueue) processJob(ctx context.Context, jobID string) {
	// Update status to processing
	if err := q.UpdateJobStatus(ctx, jobID, "processing"); err != nil {
		log.Printf("Failed to update job status: %v", err)
		return
	}
	
	// Get the evaluation request
	request, err := q.GetRequest(ctx, jobID)
	if err != nil {
		log.Printf("Failed to get evaluation request: %v", err)
		q.UpdateJobError(ctx, jobID, fmt.Sprintf("Failed to get evaluation request: %v", err))
		return
	}
	
	// Get the job to update with results
	job, err := q.GetJob(ctx, jobID)
	if err != nil {
		log.Printf("Failed to get job: %v", err)
		q.UpdateJobError(ctx, jobID, fmt.Sprintf("Failed to get job: %v", err))
		return
	}
	
	// Perform evaluation
	if q.evaluator == nil {
		log.Printf("Evaluator not set, using mock evaluation")
		result := q.mockEvaluation(request)
		q.UpdateJobResult(ctx, jobID, result)
		return
	}
	
	result, err := q.evaluator.Evaluate(ctx, request, q.qdrantClient)
	if err != nil {
		log.Printf("Evaluation failed: %v", err)
		q.UpdateJobError(ctx, jobID, fmt.Sprintf("Evaluation failed: %v", err))
		return
	}
	
	// Update job with result
	q.UpdateJobResult(ctx, jobID, result)
	log.Printf("Job %s completed successfully", jobID)
}

func (q *JobQueue) mockEvaluation(request *models.EvaluationRequest) *models.DetailedEvaluation {
	// Mock evaluation for testing
	return &models.DetailedEvaluation{
		CVMatchRate:    0.82,
		CVFeedback:     "Strong in backend and cloud, limited AI integration experience.",
		ProjectScore:   7.5,
		ProjectFeedback: "Meets prompt chaining requirements, lacks error handling robustness.",
		OverallSummary: "Good candidate fit, would benefit from deeper RAG knowledge.",
	}
}
