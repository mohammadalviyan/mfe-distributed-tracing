# Task Backend with Sentry Distributed Tracing

A production-ready Task API built with Go, PostgreSQL, and Sentry distributed tracing. This implementation follows Clean Architecture principles and demonstrates comprehensive tracing from HTTP requests through business logic to database operations.

## 🏗️ Architecture Overview

The backend follows Clean Architecture with clear separation of concerns:

```
cmd/
├── server/
│   └── main.go              # Application entry point
internal/
├── domain/                  # Business entities and interfaces
│   ├── task.go             # Task entity
│   └── repository.go       # Repository interface
├── usecase/                # Business logic
│   ├── task_usecase.go     # Task use cases
│   └── interfaces.go       # Use case interfaces
├── repository/             # Data layer implementations
│   └── postgres/
│       └── task_repository.go
├── delivery/               # HTTP layer
│   └── http/
│       ├── handler/        # HTTP handlers
│       ├── middleware/     # Middleware stack
│       └── router/         # Route definitions
└── infrastructure/         # External services
    ├── database/           # Database connection
    └── tracing/            # Sentry integration
```

## 🔍 Tracing Middleware Deep Dive

The tracing middleware is the heart of the distributed tracing implementation. It:

### 1. **Trace Context Propagation**
```go
// Extracts trace context from incoming requests
if trace, ok := tracing.ExtractTraceContext(r); ok {
    // Continue existing trace from frontend
    span = sentry.StartSpan(ctx, "http.server", sentry.ContinueFromTrace(trace))
    span.SetTag("distributed", "true")
} else {
    // Start new trace
    span = sentry.StartSpan(ctx, "http.server")
    span.SetTag("distributed", "false")
}
```

### 2. **Automatic Span Enrichment**
- HTTP method and URL
- Response status code
- Request duration
- User agent and remote address
- Dynamic route pattern extraction

### 3. **Response Header Injection**
```go
// Add trace headers to response for frontend
traceHeader := span.ToSentryTrace()
w.Header().Set("sentry-trace", traceHeader)

// Add baggage header if present
if baggage := span.ToBaggage(); baggage != "" {
    w.Header().Set("baggage", baggage)
}
```

### 4. **Performance Monitoring**
- Automatically tags slow requests (>200ms)
- Sets appropriate span status based on HTTP status code
- Tracks response time in milliseconds

## 🚀 Getting Started

## 📡 API Endpoints

| Method | Endpoint | Description | Tracing |
|--------|----------|-------------|---------|
| GET | `/api/health` | Health check | No tracing |
| GET | `/api/tasks` | List tasks with pagination | Full trace |
| GET | `/api/tasks/:id` | Get single task | Full trace |
| POST | `/api/tasks` | Create task | Full trace |
| PUT | `/api/tasks/:id` | Update task | Full trace |
| DELETE | `/api/tasks/:id` | Delete task | Full trace |
| PATCH | `/api/tasks/:id/toggle` | Toggle completion | Full trace |
| POST | `/api/tasks/batch` | Batch operations | Full trace |
| GET | `/api/tasks/stats` | Get statistics | Full trace |

### Example Request with Tracing

```bash
# The frontend will send these headers
curl -X GET http://localhost:8080/api/tasks \
  -H "sentry-trace: 12345678901234567890123456789012-1234567890123456-1" \
  -H "baggage: sentry-trace_id=12345678901234567890123456789012"
```

## 🔧 Middleware Stack

The middleware are executed in this order:

1. **Recovery** - Catches panics and reports to Sentry
2. **Tracing** - Distributed tracing with Sentry
3. **CORS** - Cross-Origin Resource Sharing
4. **Logging** - Structured logging with trace IDs
5. **Metrics** - Request metrics and performance monitoring

### Middleware Configuration

```go
middlewareStack := middleware.Chain(
    middleware.Recovery(),
    middleware.TracingMiddleware(),
    middleware.CORS(os.Getenv("CORS_ORIGINS")),
    middleware.Logging(),
    middleware.Metrics(),
)
```

## 📊 Database Tracing

All database operations are automatically traced:

```go
// Example of traced query
rows, err := database.TracedQuery(
    ctx, db, "task.get_all", 
    query, args...
)
```

Each database operation creates a child span with:
- Query type (query/exec)
- SQL statement
- Execution time
- Error status

## 🎯 Sentry Configuration

### Environment-Based Sampling

```go
func getSampleRate(env string) float64 {
    switch env {
    case "development":
        return 1.0   // 100% in dev
    case "staging":
        return 0.1   // 10% in staging
    case "production":
        return 0.01  // 1% in production
    default:
        return 0.01
    }
}
```

### Custom Transaction Names

The middleware automatically generates meaningful transaction names:
- `GET /api/tasks/:id` instead of `GET /api/tasks/123e4567-e89b-12d3-a456-426614174000`

## 📈 Performance Considerations

1. **Connection Pooling**
   - Min connections: 5
   - Max connections: 20
   - Connection lifetime: 5 minutes

2. **Request Timeouts**
   - Read timeout: 15 seconds
   - Write timeout: 15 seconds
   - Idle timeout: 60 seconds

3. **Tracing Overhead**
   - Maximum 2% performance impact
   - Dynamic sampling for production
   - Circuit breaker for Sentry failures

## 🐛 Debugging Traces

### View Trace in Sentry

1. Make a request to the API
2. Check response headers for `sentry-trace`
3. Go to Sentry Performance dashboard
4. Search by trace ID
5. View the complete trace tree

### Local Trace Logging

Enable debug logging:
```go
sentry.Init(sentry.ClientOptions{
    Debug: true,
    // ... other options
})
```

## 🔒 Security

- Input validation on all endpoints
- SQL injection prevention with parameterized queries
- Panic recovery with stack traces
- CORS configuration for allowed origins
- Rate limiting per trace (planned)

## 🚢 Production Deployment

### Environment Variables

```bash
PORT=8080
DATABASE_URL=postgres://user:pass@host:5432/db
SENTRY_DSN=https://your-dsn@sentry.io/project
SENTRY_ENVIRONMENT=production
SENTRY_RELEASE=1.0.0
CORS_ORIGINS=https://your-frontend.com
```

### Health Checks

The `/api/health` endpoint can be used for:
- Kubernetes liveness/readiness probes
- Load balancer health checks
- Monitoring systems

## 📝 Architecture Decision Records

### Why Clean Architecture?
- Clear separation of concerns
- Testable business logic
- Framework independence
- Easy to maintain and extend

### Why Raw SQL over ORM?
- Full control over queries
- Better performance optimization
- Easier tracing integration
- Clearer database operations

### Why Standard net/http?
- No framework overhead
- Better understanding of HTTP
- Easier middleware implementation
- Full control over routing

## 🤝 Contributing

1. Follow the existing architecture patterns
2. Add tracing to new endpoints
3. Write tests for new features
4. Update documentation

## 📄 License

MIT License - see LICENSE file for details