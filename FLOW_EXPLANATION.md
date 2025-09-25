# CV Evaluation Service - Flow Explanation

## 🎯 Overview
This document explains the complete flow of the CV Evaluation Service, from file upload to final evaluation results. The service demonstrates advanced backend engineering with AI workflows, LLM chaining, RAG (Retrieval Augmented Generation), and resilient error handling.

## 🔄 Complete System Flow

### 1. Service Initialization Flow
```
Docker Compose Start → Go Application → Redis Connection → Qdrant Connection → Vector Store Setup → Job Worker Start → API Server Ready
```

**What happens:**
- Docker Compose starts Redis, Qdrant, and the Go application
- Go app initializes database connections
- Vector store is populated with job descriptions and scoring rubrics
- Background job worker starts listening for evaluation tasks
- API server becomes ready to accept requests

### 2. File Upload Flow (POST /upload)
```
Client Upload → File Validation → Text Extraction → Request Storage → Job ID Return
```

**Detailed Steps:**
1. **File Reception**: Client uploads CV and project files via multipart form
2. **File Validation**: Check file types and sizes (TXT, PDF, DOCX supported)
3. **Text Extraction**: Extract text content from files using appropriate parsers
4. **Request Storage**: Store evaluation request in Redis with unique job ID
5. **Response**: Return job ID to client for status tracking

**Key Components:**
- `internal/api/handlers.go` - File upload handling
- `internal/queue/queue.go` - Request storage
- Text extraction functions for different file formats

### 3. Evaluation Request Flow (POST /evaluate)
```
JSON Request → Validation → Job Creation → Queue Addition → Background Processing → Status Updates
```

**Detailed Steps:**
1. **Request Validation**: Validate JSON structure and required fields
2. **Job Creation**: Create job record with unique ID and "queued" status
3. **Queue Addition**: Add job to Redis queue for background processing
4. **Immediate Response**: Return job ID and "queued" status
5. **Background Processing**: Worker picks up job and starts evaluation

**Key Components:**
- `internal/models/models.go` - Data structures
- `internal/queue/queue.go` - Job queue management
- `internal/evaluation/evaluator.go` - AI evaluation pipeline

### 4. AI Evaluation Pipeline Flow
```
Job Pickup → CV Extraction → Context Retrieval → CV Scoring → Project Analysis → Result Generation → Status Update
```

**Detailed Steps:**

#### Step 1: CV Information Extraction
```
CV Text → LLM Analysis → Structured Data (Skills, Experience, Projects, Education)
```
- Extract skills, experience, projects, education from CV text
- Use LLM to structure unstructured data
- Create standardized CV extraction object

#### Step 2: Context Retrieval (RAG)
```
Job Description → Vector Search → Relevant Job Requirements → Scoring Rubrics → Enhanced Context
```
- Convert job description to embeddings
- Search Qdrant vector database for similar job descriptions
- Retrieve relevant scoring rubrics and criteria
- Combine context for enhanced evaluation

#### Step 3: CV Match Evaluation
```
CV Data + Job Context → LLM Comparison → Match Score + Feedback
```
- Compare extracted CV data with job requirements
- Calculate technical skills match (30% weight)
- Evaluate experience level (25% weight)
- Assess relevant achievements (25% weight)
- Consider cultural fit (20% weight)
- Generate detailed feedback

#### Step 4: Project Report Analysis
```
Project Text + Scoring Rubrics → LLM Analysis → Project Score + Feedback
```
- Analyze project report against scoring criteria
- Evaluate correctness (25% weight)
- Assess code quality (20% weight)
- Check resilience and error handling (20% weight)
- Review documentation quality (20% weight)
- Consider creativity and bonus features (15% weight)

#### Step 5: Overall Summary Generation
```
CV Score + Project Score + Feedback → LLM Synthesis → Overall Summary
```
- Combine CV match rate and project score
- Generate comprehensive candidate assessment
- Provide hiring recommendation

### 5. Status Tracking Flow (GET /result/{id})
```
Client Request → Job ID Lookup → Status Check → Result Return
```

**Status Progression:**
- `queued` → Job created, waiting in queue
- `processing` → AI evaluation in progress
- `completed` → Evaluation finished, results available
- `failed` → Error occurred, details in error field

**Response Examples:**
```json
// Processing
{
  "id": "456",
  "status": "processing"
}

// Completed
{
  "id": "456",
  "status": "completed",
  "result": {
    "cv_match_rate": 0.82,
    "cv_feedback": "Strong in backend and cloud, limited AI integration experience.",
    "project_score": 7.5,
    "project_feedback": "Meets prompt chaining requirements, lacks error handling robustness.",
    "overall_summary": "Good candidate fit, would benefit from deeper RAG knowledge."
  }
}
```

## 🏗️ Architecture Components

### 1. API Layer (`internal/api/`)
- **handlers.go**: Request/response handling, file upload, text extraction
- **routes.go**: HTTP route definitions and middleware setup

### 2. Evaluation Engine (`internal/evaluation/`)
- **evaluator.go**: Core AI evaluation logic, LLM chaining, scoring algorithms

### 3. Vector Database (`internal/vector/`)
- **qdrant.go**: Vector database operations, RAG implementation, context retrieval

### 4. Job Queue (`internal/queue/`)
- **queue.go**: Async job processing, status management, Redis operations

### 5. Data Models (`internal/models/`)
- **models.go**: Structured data definitions, evaluation parameters, scoring rubrics

### 6. Database Layer (`internal/database/`)
- **redis.go**: Redis client operations, job storage, caching

## 🔧 Technical Implementation Details

### LLM Chaining Strategy
```
Input → CV Extraction → Context Retrieval → CV Scoring → Project Analysis → Summary Generation
```

Each step uses specialized prompts and context to ensure accurate evaluation.

### RAG Implementation
- **Vector Database**: Qdrant for semantic search
- **Embeddings**: Job descriptions and rubrics stored as vectors
- **Context Retrieval**: Similar job requirements retrieved for enhanced evaluation
- **Prompt Enhancement**: Retrieved context injected into LLM prompts

### Error Handling & Resilience
- **Simulated Failures**: Random API timeouts and rate limiting
- **Retry Mechanisms**: Exponential backoff for failed operations
- **Graceful Degradation**: Fallback to mock evaluation when services unavailable
- **Status Tracking**: Clear error messages and failure reasons

### Async Processing
- **Redis Queue**: Non-blocking job processing
- **Background Workers**: Dedicated goroutines for evaluation tasks
- **Status Updates**: Real-time status tracking for long-running operations

## 🚀 Why This Architecture?

### Go Language Benefits
- **Concurrency**: Excellent goroutine support for async processing
- **Performance**: Fast compilation and execution
- **Simplicity**: Clean, readable code for complex AI workflows
- **Ecosystem**: Strong libraries for Redis, vector databases, HTTP

### Microservices Design
- **Separation of Concerns**: Each component has single responsibility
- **Scalability**: Independent scaling of components
- **Maintainability**: Clear boundaries and interfaces
- **Testability**: Isolated components for easier testing

### AI Integration
- **LLM Chaining**: Multi-step evaluation process with context passing
- **RAG Implementation**: Context-aware evaluation using vector search
- **Structured Output**: Consistent data format for scoring
- **Fallback Mechanisms**: Graceful degradation when AI services fail

## 📊 Evaluation Quality

### Standardized Scoring
- **Weighted Criteria**: Balanced evaluation across multiple dimensions
- **Consistent Rubrics**: Standardized scoring parameters
- **Detailed Feedback**: Specific, actionable feedback for each criterion
- **Overall Assessment**: Comprehensive candidate evaluation

### AI-Driven Analysis
- **Context Awareness**: Job-specific evaluation using RAG
- **Structured Extraction**: Consistent data format from unstructured text
- **Multi-step Processing**: Specialized evaluation for different aspects
- **Comprehensive Scoring**: Detailed assessment across all criteria

This architecture demonstrates advanced backend engineering with AI workflows, showcasing prompt design, LLM chaining, RAG implementation, and resilient error handling in a production-ready Go application.
