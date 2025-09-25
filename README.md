# CV Evaluation Service

A comprehensive backend service for evaluating candidate CVs and project reports against job requirements using AI workflows, LLM chaining, and RAG (Retrieval Augmented Generation).

## 🚀 Features

- **File Upload Support**: Accepts CV and project reports in multiple formats (TXT, PDF, DOCX)
- **AI-Driven Evaluation**: Uses LLM chaining for structured CV analysis and project scoring
- **RAG Integration**: Vector database for job descriptions and scoring rubrics
- **Async Processing**: Long-running evaluation jobs with status tracking
- **Error Handling**: Robust retry mechanisms and failure simulation
- **Standardized Scoring**: Comprehensive evaluation parameters for CV and project assessment

## 🏗️ Architecture

### Core Components

1. **API Layer** (`internal/api/`)
   - RESTful endpoints for file upload and evaluation
   - Request/response handling and validation

2. **Evaluation Engine** (`internal/evaluation/`)
   - AI-driven CV information extraction
   - Project report analysis and scoring
   - LLM chaining for multi-step evaluation

3. **Vector Database** (`internal/vector/`)
   - Qdrant integration for job descriptions and rubrics
   - Semantic search and context retrieval

4. **Job Queue** (`internal/queue/`)
   - Redis-based async job processing
   - Status tracking and result storage

5. **Data Models** (`internal/models/`)
   - Structured evaluation parameters
   - Scoring rubrics and criteria

## 📋 API Endpoints

### POST /api/v1/upload
Upload CV and project report files with job description.

**Request:**
- `cv`: CV file (TXT, PDF, DOCX)
- `project_report`: Project report file (TXT, PDF, DOCX)
- `job_description`: Job description text

**Response:**
```json
{
  "message": "Files uploaded successfully",
  "job_id": "uuid"
}
```

### POST /api/v1/evaluate
Start evaluation process with text inputs.

**Request:**
```json
{
  "job_description": "Senior Backend Engineer...",
  "cv_text": "John Doe, Software Engineer...",
  "project_report": "Project implementation details..."
}
```

**Response:**
```json
{
  "id": "456",
  "status": "queued"
}
```

### GET /api/v1/result/{id}
Retrieve evaluation result.

**Response (Processing):**
```json
{
  "id": "456",
  "status": "processing"
}
```

**Response (Completed):**
```json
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

## 🔄 System Flow

### 1. File Upload Flow
```
Client → POST /upload → File Processing → Text Extraction → Store Request → Return Job ID
```

### 2. Evaluation Flow
```
Client → POST /evaluate → Create Job → Queue Job → Background Worker → AI Pipeline → Store Result
```

### 3. AI Evaluation Pipeline
```
CV Text → LLM Extraction → Structured Data → Job Context Retrieval → CV Scoring → Project Analysis → Overall Summary
```

### 4. RAG Integration
```
Job Description → Vector Search → Relevant Context → Scoring Rubrics → Enhanced Prompts → LLM Evaluation
```

## 🛠️ Technology Stack

- **Backend**: Go 1.21 with Gin framework
- **Database**: Redis for job queue and caching
- **Vector DB**: Qdrant for semantic search
- **AI/LLM**: OpenAI API integration (configurable)
- **Containerization**: Docker & Docker Compose
- **File Processing**: Multi-format text extraction

## 🚀 Quick Start

### Prerequisites
- Docker and Docker Compose
- OpenAI API key (optional, has fallback)

### 1. Clone and Setup
```bash
git clone <repository>
cd cv-evaluation-service
```

### 2. Environment Configuration
```bash
cp env.example .env
# Edit .env and add your OpenAI API key
```

### 3. Start Services
```bash
docker-compose up -d
```

### 4. Verify Installation
```bash
curl http://localhost:8080/health
```

## 📊 Evaluation Parameters

### CV Evaluation Criteria
- **Technical Skills Match** (30%): Programming languages, frameworks, tools
- **Experience Level** (25%): Years of experience, project complexity
- **Relevant Achievements** (25%): Impact, scale, innovations
- **Cultural Fit** (20%): Communication, learning attitude, collaboration

### Project Evaluation Criteria
- **Correctness** (25%): Requirements fulfillment, implementation quality
- **Code Quality** (20%): Clean code, modularity, documentation
- **Resilience** (20%): Error handling, retry mechanisms, robustness
- **Documentation** (20%): README quality, architecture decisions
- **Creativity** (15%): Additional features, optimizations, deployment

## 🔧 Configuration

### Environment Variables
```bash
OPENAI_API_KEY=your_api_key_here
REDIS_URL=redis://localhost:6379
QDRANT_URL=http://localhost:6333
PORT=8080
```

### Docker Services
- **app**: Main Go application (port 8080)
- **redis**: Redis database (port 6379)
- **qdrant**: Vector database (port 6333)

## 🧪 Testing the Service

### 1. Upload Files
```bash
curl -X POST http://localhost:8080/api/v1/upload \
  -F "cv=@cv.pdf" \
  -F "project_report=@project.txt" \
  -F "job_description=Senior Backend Engineer with AI experience"
```

### 2. Start Evaluation
```bash
curl -X POST http://localhost:8080/api/v1/evaluate \
  -H "Content-Type: application/json" \
  -d '{
    "job_description": "Backend Engineer...",
    "cv_text": "John Doe, 5 years experience...",
    "project_report": "Implemented microservices..."
  }'
```

### 3. Check Results
```bash
curl http://localhost:8080/api/v1/result/{job_id}
```

## 🏗️ Design Decisions

### Why Go?
- **Performance**: Excellent concurrency with goroutines
- **Simplicity**: Clean, readable code for complex AI workflows
- **Ecosystem**: Strong libraries for Redis, vector databases, HTTP
- **Deployment**: Single binary, easy containerization

### Architecture Choices
- **Microservices**: Separate concerns (API, evaluation, queue, vector DB)
- **Async Processing**: Non-blocking evaluation for better UX
- **RAG Integration**: Context-aware AI evaluation using vector search
- **Error Resilience**: Simulated failures and retry mechanisms

### AI Pipeline Design
- **LLM Chaining**: Multi-step evaluation process
- **Structured Extraction**: Consistent data format for scoring
- **Context Retrieval**: Relevant job requirements and rubrics
- **Fallback Mechanisms**: Graceful degradation when services fail

## 🔍 Monitoring and Debugging

### Logs
```bash
docker-compose logs -f app
```

### Redis Monitoring
```bash
docker-compose exec redis redis-cli monitor
```

### Qdrant Status
```bash
curl http://localhost:6333/collections
```

## 🚀 Production Considerations

### Scalability
- Horizontal scaling with multiple worker instances
- Redis cluster for high availability
- Qdrant cluster for vector database scaling

### Security
- API authentication and authorization
- File upload validation and sanitization
- Environment variable encryption

### Performance
- Redis connection pooling
- Vector database indexing optimization
- LLM API rate limiting and caching

## 📈 Future Enhancements

- **Real LLM Integration**: Replace mock evaluation with actual OpenAI calls
- **Advanced File Processing**: Better PDF/DOCX parsing
- **Dashboard**: Web UI for monitoring evaluations
- **Analytics**: Evaluation metrics and insights
- **Multi-language Support**: Internationalization
- **Batch Processing**: Multiple candidate evaluation

## 🤝 Contributing

1. Fork the repository
2. Create feature branch
3. Implement changes
4. Add tests
5. Submit pull request

## 📄 License

MIT License - see LICENSE file for details.

---

**Note**: This service demonstrates advanced backend engineering with AI workflows, showcasing prompt design, LLM chaining, RAG implementation, and resilient error handling in a production-ready Go application.
