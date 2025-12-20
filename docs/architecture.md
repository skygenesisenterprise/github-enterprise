# Architecture Documentation

## Overview

Sky Genesis Enterprise follows Clean Architecture principles with clear separation of concerns. The application is structured to maintain testability, scalability, and maintainability while adhering to idiomatic Go practices.

## Directory Structure

```
github-enterprise/
├── cmd/server/main.go              # Application entry point
├── app/
│   ├── platform/                   # HTTP server & routing
│   ├── github/                     # GitHub App integration
│   ├── api/                        # API request handlers
│   ├── releases/                   # Release management logic
│   ├── deployments/                # Deployment management logic
│   ├── audit/                      # Audit logging service
│   ├── config/                     # Configuration management
│   └── storage/                    # Database layer & migrations
├── docs/                           # Documentation
├── .github/workflows/              # CI/CD workflows
├── Dockerfile                      # Container definition
└── docker-compose.yml              # Development environment
```

## Architecture Layers

### 1. Presentation Layer (`app/platform/`)

The presentation layer handles HTTP requests and responses:

```go
app/platform/
├── server.go      # HTTP server setup, middleware, routing
├── api.go         # API request handlers
└── webhooks.go    # GitHub webhook handlers
```

**Responsibilities:**
- HTTP request routing and handling
- Request validation and response formatting
- Middleware (CORS, logging, recovery)
- Webhook signature verification
- API endpoint implementation

### 2. Business Logic Layer

#### GitHub Integration (`app/github/`)

```go
app/github/
└── client.go      # GitHub App client, JWT, webhooks
```

**Responsibilities:**
- GitHub App authentication (JWT generation)
- Installation token management
- Webhook signature verification
- GitHub API client interactions

#### Release Management (`app/releases/`)

```go
app/releases/
└── models.go      # Release data structures
```

**Responsibilities:**
- Release validation logic
- Release data models
- Business rules for release management

#### Deployment Management (`app/deployments/`)

```go
app/deployments/
└── models.go      # Deployment data structures
```

**Responsibilities:**
- Deployment authorization logic
- Deployment data models
- Business rules for deployment approval

### 3. Service Layer (`app/audit/`)

```go
app/audit/
└── service.go     # Audit logging service
```

**Responsibilities:**
- Event logging and audit trail
- Compliance tracking
- Audit data retrieval and management

### 4. Infrastructure Layer

#### Configuration (`app/config/`)

```go
app/config/
└── config.go      # Environment-based configuration
```

**Responsibilities:**
- Environment variable handling
- Configuration validation
- Settings management

#### Storage (`app/storage/`)

```go
app/storage/
├── database.go    # Database connection and operations
└── migrations/    # Database schema migrations
```

**Responsibilities:**
- Database connection management
- Migration execution
- Database operations interface

## Data Flow Architecture

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   GitHub        │    │  HTTP Server    │    │  Business Logic │    │   Database       │
│   Webhooks/API  │◄──►│  (Platform)     │◄──►│  Layer         │◄──►│  (Storage)      │
│                 │    │                 │    │                 │    │                 │
└─────────────────┘    └──────────────────┘    └─────────────────┘    └─────────────────┘
```

### Request Flow Example

1. **GitHub Webhook Received**
   ```
   GitHub → Platform (webhooks.go) → GitHub Client → Validation → Audit Log → Response
   ```

2. **Release Validation API Call**
   ```
   Client → Platform (api.go) → Releases (models) → Storage → Audit Log → Response
   ```

3. **Deployment Authorization API Call**
   ```
   Client → Platform (api.go) → Deployments (models) → Storage → Audit Log → Response
   ```

## Dependency Flow

```
┌─────────────────┐
│   cmd/server    │
└────────┬────────┘
         ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Platform      │───►│   GitHub        │    │   Audit         │
│                 │    │                 │    │                 │
└────────┬────────┘    └─────────────────┘    └────────┬────────┘
         ▼                                        ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Releases      │    │  Deployments    │    │   Storage       │
│                 │    │                 │    │                 │
└─────────────────┘    └─────────────────┘    └────────┘─────────┘
         ▼                                        ▼
         └─────────────────┬─────────────────────────┘
                         ▼
              ┌─────────────────┐
              │   Config       │
              │                 │
              └─────────────────┘
```

## Security Architecture

### Authentication & Authorization

```
┌─────────────────┐
│ GitHub App      │
│ JWT +          │
│ Installation   │
│ Tokens         │
└────────┬────────┘
         ▼
┌─────────────────┐
│ Webhook        │
│ Signature      │
│ Verification   │
└────────┬────────┘
         ▼
┌─────────────────┐
│ Request        │
│ Processing    │
└────────┬────────┘
         ▼
┌─────────────────┐
│ Audit Logging  │
│ & Tracking    │
└─────────────────┘
```

### Data Protection

1. **In Transit**: HTTPS/TLS for all external communications
2. **At Rest**: Database connections with SSL/TLS support
3. **Secrets Management**: Environment-based configuration
4. **Input Validation**: Request validation and sanitization
5. **Audit Trail**: Complete logging for compliance

## Database Architecture

### Schema Design

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│  installations  │    │   audit_logs    │    │    releases     │
│                 │    │                 │    │                 │
│ • installation  │    │ • event_type    │    │ • repository_id │
│ • account       │    │ • resource_type │    │ • tag_name      │
│ • permissions   │    │ • action        │    │ • validation   │
│ • events        │    │ • status        │    │ • metadata      │
└─────────────────┘    └─────────────────┘    └─────────────────┘

┌─────────────────┐
│  deployments   │
│                 │
│ • repository_id │
│ • ref          │
│ • environment  │
│ • authorization│
│ • metadata     │
└─────────────────┘
```

### Relationships

- `installations` ↔ `audit_logs` (1:many)
- `installations` ↔ `releases` (1:many)  
- `installations` ↔ `deployments` (1:many)

## API Design Principles

### RESTful Architecture

```
GET    /api/v1/health                    # Service health
POST   /api/v1/releases/validate          # Release validation
POST   /api/v1/deployments/authorize     # Deployment authorization
POST   /webhook/github                   # GitHub webhooks
```

### Response Format

```json
{
  "data": { ... },
  "status": "success|error",
  "message": "Human-readable message",
  "timestamp": "2025-01-15T10:30:00Z"
}
```

### Error Handling

```json
{
  "status": "error",
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid input parameters",
    "details": { ... }
  },
  "timestamp": "2025-01-15T10:30:00Z"
}
```

## Configuration Management

### 12-Factor App Principles

1. **Codebase**: Single codebase, multiple deployments
2. **Dependencies**: Explicit dependency management via Go modules
3. **Config**: Environment-based configuration
4. **Backing services**: Database as attached resource
5. **Build, release, run**: Strictly separated stages
6. **Processes**: Stateless processes
7. **Port binding**: Export services via port binding
8. **Concurrency**: Scale out via process model
9. **Disposability**: Fast startup and graceful shutdown
10. **Dev/prod parity**: Same environment across stages
11. **Logs**: Treat logs as event streams
12. **Admin processes**: One-off admin processes

### Environment Variables

```go
type Config struct {
    Server   ServerConfig
    GitHub   GitHubConfig
    Database DatabaseConfig
}
```

All configuration loaded from environment variables with sensible defaults and validation.

## Deployment Architecture

### Container-Based Deployment

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Load Balancer │    │  App Container  │    │   Database      │
│                 │◄──►│                 │◄──►│                 │
│ HTTPS/TLS      │    │   Go Binary     │    │  PostgreSQL     │
│ Port 443       │    │   Port 8080     │    │  Port 5432     │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### Scaling Considerations

- **Horizontal Scaling**: Multiple app instances behind load balancer
- **Database Scaling**: Read replicas, connection pooling
- **Stateless Design**: Easy horizontal scaling of app layer
- **Graceful Shutdown**: Proper connection cleanup and termination

## Testing Strategy

### Unit Testing

```
app/
├── platform/       # HTTP handlers and middleware
├── github/         # GitHub client and auth
├── releases/       # Release validation logic
├── deployments/    # Deployment authorization
├── audit/         # Audit logging service
├── config/        # Configuration loading
└── storage/       # Database operations
```

### Integration Testing

- Database integration tests
- GitHub API integration tests
- End-to-end API tests
- Webhook processing tests

### Testing Tools

- `testing` package for unit tests
- `testify/assert` for assertions
- `net/http/httptest` for HTTP testing
- Test containers for database testing

## Monitoring & Observability

### Logging Strategy

```
Structured JSON logging with context:
{
  "timestamp": "2025-01-15T10:30:00Z",
  "level": "info|warn|error",
  "service": "sky-genesis-enterprise",
  "request_id": "uuid",
  "installation_id": 12345,
  "message": "Human readable message",
  "duration_ms": 150
}
```

### Metrics Collection

- HTTP request metrics (latency, status codes)
- Database operation metrics
- GitHub API usage metrics
- Application performance metrics

### Health Checks

- Application health endpoint
- Database connectivity check
- External service dependency checks
- Graceful degradation on partial failures

## Future Architecture Considerations

### Microservices Migration Path

```
Monolith → Modular → Microservices
    ↓           ↓           ↓
Current     Isolated    Separate
Architecture  Packages    Services
```

### Event-Driven Architecture

- Message queues for async processing
- Event sourcing for audit trail
- CQRS pattern for read/write separation

### Security Enhancements

- OAuth 2.0 / OpenID Connect integration
- Advanced rate limiting
- Zero-trust networking
- Enhanced audit compliance

This architecture provides a solid foundation for enterprise-scale DevOps governance while maintaining flexibility for future enhancements and scalability requirements.