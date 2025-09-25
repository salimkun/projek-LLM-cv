package vector

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/qdrant/go-client/qdrant"
)

type QdrantClient struct {
	client *qdrant.Client
}

func NewQdrantClient(url string) *QdrantClient {
	client, err := qdrant.NewClient(&qdrant.Config{
		Host: url,
	})
	if err != nil {
		panic(err)
	}
	
	return &QdrantClient{client: client}
}

func (q *QdrantClient) CreateCollection(ctx context.Context, collectionName string) error {
	// Create collection with 384-dimensional vectors (sentence-transformers)
	_, err := q.client.CreateCollection(ctx, &qdrant.CreateCollection{
		CollectionName: collectionName,
		VectorsConfig: &qdrant.VectorsConfig{
			Params: &qdrant.VectorParams{
				Size:     384,
				Distance: qdrant.Distance_Dot,
			},
		},
	})
	return err
}

func (q *QdrantClient) InsertPoints(ctx context.Context, collectionName string, points []*qdrant.PointStruct) error {
	_, err := q.client.Upsert(ctx, &qdrant.UpsertPoints{
		CollectionName: collectionName,
		Points:        points,
	})
	return err
}

func (q *QdrantClient) Search(ctx context.Context, collectionName string, vector []float32, limit uint64) ([]*qdrant.ScoredPoint, error) {
	searchResult, err := q.client.Search(ctx, &qdrant.SearchPoints{
		CollectionName: collectionName,
		Vector:         vector,
		Limit:          limit,
		WithPayload:    &qdrant.WithPayloadSelector{SelectorOptions: &qdrant.WithPayloadSelector_Enable{Enable: true}},
	})
	if err != nil {
		return nil, err
	}
	
	return searchResult, nil
}

func (q *QdrantClient) GetCollectionInfo(ctx context.Context, collectionName string) (*qdrant.GetCollectionInfoResponse, error) {
	return q.client.GetCollectionInfo(ctx, &qdrant.GetCollectionInfoRequest{
		CollectionName: collectionName,
	})
}

// InitializeVectorStore sets up the vector database with job descriptions and scoring rubrics
func InitializeVectorStore(client *QdrantClient) error {
	ctx := context.Background()
	
	// Create collections
	collections := []string{"job_descriptions", "scoring_rubrics"}
	
	for _, collectionName := range collections {
		// Check if collection exists
		_, err := client.GetCollectionInfo(ctx, collectionName)
		if err != nil {
			// Collection doesn't exist, create it
			if err := client.CreateCollection(ctx, collectionName); err != nil {
				return fmt.Errorf("failed to create collection %s: %v", collectionName, err)
			}
			log.Printf("Created collection: %s", collectionName)
		}
	}
	
	// Insert sample job descriptions
	if err := insertSampleJobDescriptions(client); err != nil {
		return fmt.Errorf("failed to insert sample job descriptions: %v", err)
	}
	
	// Insert scoring rubrics
	if err := insertScoringRubrics(client); err != nil {
		return fmt.Errorf("failed to insert scoring rubrics: %v", err)
	}
	
	return nil
}

func insertSampleJobDescriptions(client *QdrantClient) error {
	ctx := context.Background()
	
	jobDescriptions := []struct {
		ID          string
		Title       string
		Description string
		Requirements []string
	}{
		{
			ID:    "job_001",
			Title: "Senior Backend Engineer with AI Integration",
			Description: "We are looking for a senior backend engineer with experience in AI/ML integration, microservices architecture, and cloud platforms.",
			Requirements: []string{
				"5+ years backend development experience",
				"Experience with Go, Python, or Node.js",
				"Knowledge of AI/ML frameworks (TensorFlow, PyTorch)",
				"Experience with vector databases (Pinecone, Weaviate, Qdrant)",
				"Microservices architecture",
				"Cloud platforms (AWS, GCP, Azure)",
				"Container orchestration (Docker, Kubernetes)",
				"API design and development",
				"Database design and optimization",
				"Testing and CI/CD",
			},
		},
		{
			ID:    "job_002", 
			Title: "Full-Stack Developer with LLM Experience",
			Description: "Seeking a full-stack developer with experience in LLM integration, prompt engineering, and RAG systems.",
			Requirements: []string{
				"3+ years full-stack development",
				"Frontend: React, Vue, or Angular",
				"Backend: Python, Go, or Node.js",
				"LLM integration experience (OpenAI, Anthropic, etc.)",
				"Prompt engineering and optimization",
				"RAG (Retrieval Augmented Generation) systems",
				"Vector embeddings and similarity search",
				"API development and integration",
				"Database management",
				"Version control and collaboration",
			},
		},
	}
	
	// Convert to Qdrant points (simplified - in real implementation, you'd use proper embeddings)
	points := make([]*qdrant.PointStruct, len(jobDescriptions))
	for i, job := range jobDescriptions {
		// Create a simple vector (in real implementation, use proper embeddings)
		vector := make([]float32, 384)
		for j := range vector {
			vector[j] = float32(i + j) / 1000.0 // Simplified vector
		}
		
		payload := map[string]interface{}{
			"id":          job.ID,
			"title":       job.Title,
			"description": job.Description,
			"requirements": job.Requirements,
		}
		
		payloadBytes, _ := json.Marshal(payload)
		
		points[i] = &qdrant.PointStruct{
			Id:      &qdrant.PointId{PointIdOptions: &qdrant.PointId_Uuid{Uuid: job.ID}},
			Vector:  vector,
			Payload: map[string]interface{}{
				"data": string(payloadBytes),
			},
		}
	}
	
	return client.InsertPoints(ctx, "job_descriptions", points)
}

func insertScoringRubrics(client *QdrantClient) error {
	ctx := context.Background()
	
	rubrics := []struct {
		ID       string
		Category string
		Criteria map[string]interface{}
	}{
		{
			ID:       "rubric_cv_001",
			Category: "cv_evaluation",
			Criteria: map[string]interface{}{
				"technical_skills": map[string]interface{}{
					"weight": 0.3,
					"criteria": []string{
						"Backend development languages (Go, Python, Node.js)",
						"Database technologies (SQL, NoSQL)",
						"Cloud platforms (AWS, GCP, Azure)",
						"AI/ML frameworks and tools",
						"API design and development",
					},
				},
				"experience_level": map[string]interface{}{
					"weight": 0.25,
					"criteria": []string{
						"Years of relevant experience",
						"Project complexity and scale",
						"Leadership and mentoring experience",
						"Industry-specific knowledge",
					},
				},
				"relevant_achievements": map[string]interface{}{
					"weight": 0.25,
					"criteria": []string{
						"Quantifiable impact and results",
						"Technical innovations",
						"Open source contributions",
						"Certifications and awards",
					},
				},
				"cultural_fit": map[string]interface{}{
					"weight": 0.2,
					"criteria": []string{
						"Communication skills",
						"Learning attitude and adaptability",
						"Team collaboration",
						"Problem-solving approach",
					},
				},
			},
		},
		{
			ID:       "rubric_project_001",
			Category: "project_evaluation",
			Criteria: map[string]interface{}{
				"correctness": map[string]interface{}{
					"weight": 0.25,
					"criteria": []string{
						"Meets all specified requirements",
						"Proper prompt design and chaining",
						"RAG implementation quality",
						"Error handling and resilience",
					},
				},
				"code_quality": map[string]interface{}{
					"weight": 0.2,
					"criteria": []string{
						"Clean and readable code",
						"Modular architecture",
						"Proper error handling",
						"Code documentation",
					},
				},
				"resilience": map[string]interface{}{
					"weight": 0.2,
					"criteria": []string{
						"Handles API failures gracefully",
						"Implements retry mechanisms",
						"Rate limiting and backoff",
						"Circuit breaker patterns",
					},
				},
				"documentation": map[string]interface{}{
					"weight": 0.2,
					"criteria": []string{
						"Clear README with setup instructions",
						"API documentation",
						"Architecture decisions explained",
						"Trade-offs and limitations documented",
					},
				},
				"creativity": map[string]interface{}{
					"weight": 0.15,
					"criteria": []string{
						"Additional features beyond requirements",
						"Authentication and security",
						"Deployment and monitoring",
						"Performance optimizations",
					},
				},
			},
		},
	}
	
	// Convert to Qdrant points
	points := make([]*qdrant.PointStruct, len(rubrics))
	for i, rubric := range rubrics {
		// Create a simple vector
		vector := make([]float32, 384)
		for j := range vector {
			vector[j] = float32(i + j) / 1000.0
		}
		
		payloadBytes, _ := json.Marshal(rubric.Criteria)
		
		points[i] = &qdrant.PointStruct{
			Id:      &qdrant.PointId{PointIdOptions: &qdrant.PointId_Uuid{Uuid: rubric.ID}},
			Vector:  vector,
			Payload: map[string]interface{}{
				"category": rubric.Category,
				"data":     string(payloadBytes),
			},
		}
	}
	
	return client.InsertPoints(ctx, "scoring_rubrics", points)
}
