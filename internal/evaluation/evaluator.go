package evaluation

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"

	"cv-evaluation-service/internal/models"
	"cv-evaluation-service/internal/vector"
)

type Evaluator struct {
	openAIKey string
}

func NewEvaluator(openAIKey string) *Evaluator {
	return &Evaluator{
		openAIKey: openAIKey,
	}
}

func (e *Evaluator) Evaluate(ctx context.Context, request *models.EvaluationRequest, qdrantClient *vector.QdrantClient) (*models.DetailedEvaluation, error) {
	log.Printf("Starting evaluation for job description: %s", request.JobDescription[:100])
	
	// Step 1: Extract structured information from CV
	cvExtraction, err := e.extractCVInformation(ctx, request.CVText)
	if err != nil {
		return nil, fmt.Errorf("failed to extract CV information: %v", err)
	}
	
	// Step 2: Retrieve relevant job requirements and scoring rubrics from vector DB
	jobContext, err := e.retrieveJobContext(ctx, qdrantClient, request.JobDescription)
	if err != nil {
		log.Printf("Warning: Failed to retrieve job context, using fallback: %v", err)
		jobContext = e.getFallbackJobContext()
	}
	
	// Step 3: Evaluate CV match rate
	cvScore, cvFeedback, err := e.evaluateCVMatch(ctx, cvExtraction, jobContext, request.JobDescription)
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate CV match: %v", err)
	}
	
	// Step 4: Evaluate project report
	projectScore, projectFeedback, err := e.evaluateProject(ctx, request.ProjectReport, jobContext)
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate project: %v", err)
	}
	
	// Step 5: Generate overall summary
	overallSummary := e.generateOverallSummary(cvScore, projectScore, cvFeedback, projectFeedback)
	
	// Simulate some processing time and potential failures
	if err := e.simulateProcessing(); err != nil {
		return nil, fmt.Errorf("simulated processing failure: %v", err)
	}
	
	result := &models.DetailedEvaluation{
		CVMatchRate:     cvScore,
		CVFeedback:      cvFeedback,
		ProjectScore:    projectScore,
		ProjectFeedback: projectFeedback,
		OverallSummary:  overallSummary,
	}
	
	return result, nil
}

func (e *Evaluator) extractCVInformation(ctx context.Context, cvText string) (*models.CVExtraction, error) {
	// In a real implementation, this would use an LLM to extract structured information
	// For now, we'll simulate the extraction
	
	log.Printf("Extracting CV information from text of length: %d", len(cvText))
	
	// Simulate processing time
	time.Sleep(time.Duration(rand.Intn(2)+1) * time.Second)
	
	// Mock extraction result
	extraction := &models.CVExtraction{
		Skills: []string{
			"Go", "Python", "JavaScript", "Docker", "Kubernetes",
			"PostgreSQL", "Redis", "AWS", "Microservices",
		},
		Experience: []string{
			"5 years backend development",
			"3 years cloud architecture",
			"2 years AI/ML integration",
		},
		Projects: []string{
			"E-commerce platform with 1M+ users",
			"ML pipeline for recommendation system",
			"Microservices migration project",
		},
		Education: []string{
			"Bachelor's in Computer Science",
			"AWS Solutions Architect Certification",
		},
		Certifications: []string{
			"AWS Solutions Architect",
			"Kubernetes Administrator",
		},
	}
	
	return extraction, nil
}

func (e *Evaluator) retrieveJobContext(ctx context.Context, qdrantClient *vector.QdrantClient, jobDescription string) (map[string]interface{}, error) {
	// In a real implementation, this would:
	// 1. Convert job description to embeddings
	// 2. Search vector database for similar job descriptions
	// 3. Retrieve scoring rubrics
	// 4. Return relevant context
	
	log.Printf("Retrieving job context for: %s", jobDescription[:100])
	
	// Simulate vector search
	time.Sleep(time.Duration(rand.Intn(1)+1) * time.Second)
	
	// Mock context retrieval
	context := map[string]interface{}{
		"job_requirements": []string{
			"Backend development experience",
			"Cloud platform knowledge",
			"AI/ML integration",
			"Microservices architecture",
		},
		"scoring_criteria": map[string]interface{}{
			"technical_skills": map[string]interface{}{
				"weight": 0.3,
				"criteria": []string{
					"Programming languages",
					"Database technologies",
					"Cloud platforms",
					"AI/ML frameworks",
				},
			},
		},
	}
	
	return context, nil
}

func (e *Evaluator) getFallbackJobContext() map[string]interface{} {
	return map[string]interface{}{
		"job_requirements": []string{
			"Backend development",
			"Cloud experience",
			"AI/ML knowledge",
		},
		"scoring_criteria": map[string]interface{}{
			"technical_skills": map[string]interface{}{
				"weight": 0.3,
			},
		},
	}
}

func (e *Evaluator) evaluateCVMatch(ctx context.Context, cvExtraction *models.CVExtraction, jobContext map[string]interface{}, jobDescription string) (float64, string, error) {
	log.Printf("Evaluating CV match rate")
	
	// Simulate LLM evaluation
	time.Sleep(time.Duration(rand.Intn(3)+2) * time.Second)
	
	// Mock evaluation with some randomness
	baseScore := 0.75 + rand.Float64()*0.2 // 0.75 to 0.95
	
	// Adjust score based on extracted skills
	skillCount := len(cvExtraction.Skills)
	if skillCount > 8 {
		baseScore += 0.05
	}
	
	if baseScore > 1.0 {
		baseScore = 1.0
	}
	
	feedback := "Strong technical background with relevant experience in backend development and cloud technologies. Shows good understanding of modern development practices."
	
	if baseScore < 0.8 {
		feedback = "Good technical skills but could benefit from more AI/ML integration experience and advanced cloud architecture knowledge."
	}
	
	return baseScore, feedback, nil
}

func (e *Evaluator) evaluateProject(ctx context.Context, projectReport string, jobContext map[string]interface{}) (float64, string, error) {
	log.Printf("Evaluating project report of length: %d", len(projectReport))
	
	// Simulate project evaluation
	time.Sleep(time.Duration(rand.Intn(3)+2) * time.Second)
	
	// Mock project scoring (1-10 scale)
	baseScore := 6.0 + rand.Float64()*3.0 // 6.0 to 9.0
	
	// Adjust based on report length and content
	if len(projectReport) > 1000 {
		baseScore += 0.5
	}
	
	if baseScore > 10.0 {
		baseScore = 10.0
	}
	
	feedback := "Project demonstrates good understanding of requirements with solid implementation. Shows attention to code quality and documentation."
	
	if baseScore < 7.5 {
		feedback = "Project meets basic requirements but could benefit from better error handling, more comprehensive testing, and improved documentation."
	}
	
	return baseScore, feedback, nil
}

func (e *Evaluator) generateOverallSummary(cvScore, projectScore float64, cvFeedback, projectFeedback string) string {
	overallScore := (cvScore + projectScore/10.0) / 2.0
	
	if overallScore >= 0.8 {
		return fmt.Sprintf("Excellent candidate with strong technical skills (%.1f%% match) and solid project delivery (%.1f/10). Highly recommended for the position.", cvScore*100, projectScore)
	} else if overallScore >= 0.7 {
		return fmt.Sprintf("Good candidate with solid technical background (%.1f%% match) and adequate project performance (%.1f/10). Would benefit from additional experience in specific areas.", cvScore*100, projectScore)
	} else {
		return fmt.Sprintf("Candidate shows potential (%.1f%% match, %.1f/10 project score) but may need additional training and experience to fully meet role requirements.", cvScore*100, projectScore)
	}
}

func (e *Evaluator) simulateProcessing() error {
	// Simulate potential failures (10% chance)
	if rand.Float64() < 0.1 {
		return fmt.Errorf("simulated API timeout")
	}
	
	// Simulate rate limiting (5% chance)
	if rand.Float64() < 0.05 {
		time.Sleep(2 * time.Second)
		return fmt.Errorf("simulated rate limit exceeded")
	}
	
	return nil
}
