package models

import (
	"time"
)

// EvaluationRequest represents the request to evaluate a candidate
type EvaluationRequest struct {
	JobDescription string `json:"job_description" binding:"required"`
	CVText         string `json:"cv_text" binding:"required"`
	ProjectReport  string `json:"project_report" binding:"required"`
}

// EvaluationResponse represents the response for evaluation request
type EvaluationResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

// EvaluationResult represents the final evaluation result
type EvaluationResult struct {
	ID     string                 `json:"id"`
	Status string                 `json:"status"`
	Result *DetailedEvaluation    `json:"result,omitempty"`
	Error  string                 `json:"error,omitempty"`
}

// DetailedEvaluation contains the detailed evaluation results
type DetailedEvaluation struct {
	CVMatchRate    float64 `json:"cv_match_rate"`
	CVFeedback     string  `json:"cv_feedback"`
	ProjectScore   float64 `json:"project_score"`
	ProjectFeedback string `json:"project_feedback"`
	OverallSummary string  `json:"overall_summary"`
}

// Job represents a job in the queue
type Job struct {
	ID              string    `json:"id"`
	JobDescription  string    `json:"job_description"`
	CVText          string    `json:"cv_text"`
	ProjectReport   string    `json:"project_report"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	CompletedAt     *time.Time `json:"completed_at,omitempty"`
	Result          *DetailedEvaluation `json:"result,omitempty"`
	Error           string    `json:"error,omitempty"`
}

// CVExtraction represents extracted CV information
type CVExtraction struct {
	Skills        []string `json:"skills"`
	Experience    []string `json:"experience"`
	Projects      []string `json:"projects"`
	Education     []string `json:"education"`
	Certifications []string `json:"certifications"`
}

// ScoringRubric represents the evaluation criteria
type ScoringRubric struct {
	CVCriteria struct {
		TechnicalSkills struct {
			Weight float64 `json:"weight"`
			Criteria []string `json:"criteria"`
		} `json:"technical_skills"`
		ExperienceLevel struct {
			Weight float64 `json:"weight"`
			Criteria []string `json:"criteria"`
		} `json:"experience_level"`
		RelevantAchievements struct {
			Weight float64 `json:"weight"`
			Criteria []string `json:"criteria"`
		} `json:"relevant_achievements"`
		CulturalFit struct {
			Weight float64 `json:"weight"`
			Criteria []string `json:"criteria"`
		} `json:"cultural_fit"`
	} `json:"cv_criteria"`
	ProjectCriteria struct {
		Correctness struct {
			Weight float64 `json:"weight"`
			Criteria []string `json:"criteria"`
		} `json:"correctness"`
		CodeQuality struct {
			Weight float64 `json:"weight"`
			Criteria []string `json:"criteria"`
		} `json:"code_quality"`
		Resilience struct {
			Weight float64 `json:"weight"`
			Criteria []string `json:"criteria"`
		} `json:"resilience"`
		Documentation struct {
			Weight float64 `json:"weight"`
			Criteria []string `json:"criteria"`
		} `json:"documentation"`
		Creativity struct {
			Weight float64 `json:"weight"`
			Criteria []string `json:"criteria"`
		} `json:"creativity"`
	} `json:"project_criteria"`
}
