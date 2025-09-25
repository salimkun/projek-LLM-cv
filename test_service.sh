#!/bin/bash

# CV Evaluation Service Test Script
echo "🚀 Testing CV Evaluation Service"
echo "================================="

# Wait for services to be ready
echo "⏳ Waiting for services to start..."
sleep 10

# Test health endpoint
echo "🔍 Testing health endpoint..."
curl -s http://localhost:8080/health | jq .

echo ""
echo "📝 Testing evaluation endpoint..."

# Test evaluation with sample data
JOB_ID=$(curl -s -X POST http://localhost:8080/api/v1/evaluate \
  -H "Content-Type: application/json" \
  -d '{
    "job_description": "Senior Backend Engineer with AI/ML experience. Requirements: 5+ years Go/Python, cloud platforms (AWS/GCP), microservices, AI/ML frameworks, vector databases.",
    "cv_text": "John Doe, Senior Software Engineer\n\nExperience:\n- 6 years backend development with Go and Python\n- 4 years cloud architecture on AWS\n- 2 years AI/ML integration with TensorFlow\n- Microservices and containerization expert\n- PostgreSQL, Redis, and MongoDB experience\n\nProjects:\n- Built recommendation system serving 1M+ users\n- Migrated monolith to microservices architecture\n- Implemented ML pipeline for fraud detection",
    "project_report": "Project: AI-Powered CV Evaluation Service\n\nImplementation:\n- Built Go backend with Gin framework\n- Integrated Redis for job queue management\n- Implemented Qdrant vector database for RAG\n- Created AI evaluation pipeline with LLM chaining\n- Added Docker Compose for easy deployment\n\nFeatures:\n- File upload support (PDF, DOCX, TXT)\n- Async job processing with status tracking\n- Vector search for job context retrieval\n- Standardized scoring rubrics\n- Error handling and retry mechanisms\n\nArchitecture:\n- Microservices design with separate concerns\n- Redis-based job queue for scalability\n- Vector database for semantic search\n- RESTful API with proper error handling"
  }' | jq -r '.id')

echo "Job ID: $JOB_ID"

# Check status multiple times
echo ""
echo "🔄 Checking job status..."

for i in {1..10}; do
  echo "Attempt $i:"
  STATUS=$(curl -s http://localhost:8080/api/v1/result/$JOB_ID | jq -r '.status')
  echo "Status: $STATUS"
  
  if [ "$STATUS" = "completed" ]; then
    echo ""
    echo "✅ Evaluation completed!"
    echo "📊 Results:"
    curl -s http://localhost:8080/api/v1/result/$JOB_ID | jq .
    break
  elif [ "$STATUS" = "failed" ]; then
    echo ""
    echo "❌ Evaluation failed!"
    curl -s http://localhost:8080/api/v1/result/$JOB_ID | jq .
    break
  fi
  
  sleep 3
done

echo ""
echo "🎉 Test completed!"
