# Chat Demo Application

A demonstration chat application built with a Go API server, Python LLM service, React frontend, and PostgreSQL database. The system showcases magic link authentication, real-time streaming responses, and modern development practices.

## Architecture

```
┌─────────────────┐    HTTP/OpenAPI      ┌─────────────────┐    gRPC      ┌─────────────────┐
│   React Web     │ ◄──────────────────► │   Go API Server │ ◄──────────► │ Python LLM      │
│   Frontend      │                      │                 │              │ Service         │
└─────────────────┘                      └─────────────────┘              └─────────────────┘
                                                   │                                 │
                                                   │ BOB ORM                         │ SQLModel
                                                   ▼                                 ▼
                                         ┌─────────────────────────────────────────────────┐
                                         │              PostgreSQL Database                │
                                         │           (Prisma-managed schema)               │
                                         └─────────────────────────────────────────────────┘
```

### Service Communication
- **Frontend ↔ API Server**: RESTful HTTP API with OpenAPI specification, Server-Sent Events for streaming
- **API Server ↔ LLM Service**: gRPC with streaming support
- **Database Access**: Both services use generated clients from DB introspection

## Quick Start

### Prerequisites
- Go 1.24+
- Node.js 18+
- Python 3.12+
- PostgreSQL 16+
- Docker & Docker Compose

### Initial Setup

```bash
# Install dependencies manually (Go fetches and uses required version automatically if any Go install is present)

# Or Enter development shell with Nix
nix develop

# Setup database and generate all code
task setup

# Build and start all services with Docker
task docker:build
task docker:up
```

The application will be available at:
- **Frontend**: http://localhost:3000
- **API Server**: http://localhost:8000
- **API Documentation**: http://localhost:8000/swagger/index.html
- **LLM Service**: localhost:50051 (gRPC)
- **Database**: localhost:5432

## Development Workflow

### Task Automation
This project uses [Taskfile](https://taskfile.dev/) for automation. Common commands:

```bash
# Docker Development
task docker:build           # Build all Docker images
task docker:up              # Start all services with Docker Compose
task docker:upd             # Start all services in background
task docker:down            # Stop all Docker services
task docker:logs            # View logs from all services

# Code Generation
task generate:all           # Generate all code (proto, openapi, clients, db models)
task generate:proto         # Generate gRPC code from .proto files
task generate:openapi       # Generate OpenAPI spec from Go annotations
task generate:ts-client     # Generate frontend TypeScript client from OpenAPI
task generate:db            # Generate database models for both services

# Testing
task test                   # Run all tests
task test:setup             # Start the testing database, run *before* running tests.
task test:go                # Run Go tests only
task test:python            # Run Python tests only

# Database
task db:migrate             # Create and apply migrations
task db:reset               # Reset database completely

```

### DB Development Iteration Flow
1. Make schema changes in `database_service/prisma/schema.prisma`
2. Run `task db:migrate` to apply database changes
3. Run `task generate:db` to regenerate database models
4. Update Go/Python code as needed
5. Rebuild and restart services: `task docker:build && task docker:up`

## API Service

The Go service (`services/api-server/`) is the main backend, handling
authentication, routing requests, and proxying to the LLM service.

### Project Structure
```
services/api-server/
├── main.go              # Server setup, routing, middleware
├── auth.go              # JWT token creation/validation
├── chat.go              # gRPC client, streaming logic
├── dtos.go              # HTTP request/response types
├── models/              # Generated BOB database models
│   ├── User.bob.go
│   ├── Message.bob.go
│   └── AuthSession.bob.go
├── proto/               # Generated gRPC code
├── docs/                # Generated OpenAPI documentation
└── *_test.go            # Test files
```

### Key Concepts for Go Beginners

**Modules & Dependencies**: The `go.mod` file defines the module and dependencies. Install new packages with:
```bash
go get github.com/example/package

# or

go mod tidy  # Make deps match the codebase
```

**HTTP Framework**: Uses [chi router](https://github.com/go-chi/chi) for HTTP handling:
```go
router.Get("/path", handlerFunction)      # GET route
router.Use(middlewareFunction)            # Apply middleware
```

### Database Integration with BOB

The API server uses [BOB](https://github.com/stephenafamo/bob) as the ORM, with
models generated from the Prisma managed DB.

**Generated Models Location**: `models/` directory contains:
- `User.bob.go`: User table operations
- `Message.bob.go`: Message table operations  
- `AuthSession.bob.go`: Authentication session operations

**Basic Database Operations**:
```go
import "api-server/models"

// Find user by email
user, err := models.Users.Query(
    models.SelectWhere.Users.Email.EQ("user@example.com"),
).One(ctx, db)

// Create new message
message := &models.Message{
    Content: "Hello world",
    UserID:  userID,
}
err = models.Messages.Insert(message).Exec(ctx, db)

// Update user
err = models.Users.Update(
    models.UpdateWhere.Users.ID.EQ(userID),
).Set(models.UsersUpdateSetter{
    IsCustomer: bob.NewBool(true),
}).Exec(ctx, db)
```

**Regenerating Models**: When database schema changes:
```bash
task generate:db:go
```

### Authentication System

**Magic Link Flow**:
1. User requests magic link via `POST /auth/magic-link` with email
2. System validates email exists in database
3. Generates JWT token and logs "magic link" URL (instead of sending email)
4. User visits magic link and submits token to `POST /auth/verify-token`
5. System validates token and returns access JWT + user info

**Protected Routes**: Use `authMiddleware` to require valid JWT:
```go
router.Route("/api", func(r chi.Router) {
    r.Use(authMiddleware)  // Require auth for all /api/* routes
    r.Get("/protected", handlerFunc)
})
```

**Accessing User Info**: In protected handlers:
```go
func protectedHandler(w http.ResponseWriter, r *http.Request) {
    claims := r.Context().Value("user_claims").(*AuthClaims)
    userID := claims.UserID
    email := claims.Email
    isCustomer := claims.IsCustomer
}
```

### gRPC Client Usage

**Connecting to LLM Service**:
```go
import llmpb "api-server/proto"

// Create gRPC connection
conn, err := grpc.Dial("llm-service:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
client := llmpb.NewLLMServiceClient(conn)

// Send streaming message
stream, err := client.SendMessage(ctx, &llmpb.MessageRequest{
    Content: "Hello AI",
    UserId:  userID,
})

// Receive streaming response
for {
    chunk, err := stream.Recv()
    if err == io.EOF { break }
    // Process chunk.Text
}
```

### Adding New Endpoints

1. **Define DTO structs** in `dtos.go`:
```go
type MyRequest struct {
    Name string `json:"name"`
}

type MyResponse struct {
    Result string `json:"result"`
}
```

2. **Add handler function** in appropriate file:
```go
// @Summary My New Endpoint
// @Description Does something useful
// @Tags my-tag
// @Accept json
// @Produce json
// @Param request body MyRequest true "Request data"
// @Success 200 {object} MyResponse
// @Router /api/my-endpoint [post]
func myHandler(w http.ResponseWriter, r *http.Request) {
    var req MyRequest
    json.NewDecoder(r.Body).Decode(&req)

    // Process request...

    resp := MyResponse{Result: "success"}
    json.NewEncoder(w).Encode(resp)
}
```

3. **Register route** in `main.go`:
```go
router.Post("/api/my-endpoint", myHandler)
```

4. **Regenerate OpenAPI docs**:
```bash
task generate:openapi
```

## LLM and Frontend Services

### Python LLM Service
- **Location**: `services/llm-service/`
- **Purpose**: Provides mock AI responses via gRPC streaming
- **Framework**: Uses `grpcio` for server, `sqlmodel` for database
- **Database Models**: Auto-generated from Prisma schema with `task generate:db:python`

### React Frontend
- **Location**: `web/`
- **Purpose**: User interface for authentication and chat
- **Framework**: React + TypeScript + Vite
- **API Client**: Auto-generated from OpenAPI spec with `task generate:ts-client`
- **Features**: Magic link auth, real-time streaming chat via Server-Sent Events

## Database Management

**Schema Location**: `database_service/prisma/schema.prisma`

**Core Tables**:
- `User`: User accounts with email-based identification
- `Message`: Chat messages linked to users  
- `AuthSession`: JWT tokens for session management

**Migration Workflow**:
1. Edit `schema.prisma`
2. Run `task db:migrate` (creates migration files)
3. Run `task generate:db` (regenerates ORM models)
4. Update application code as needed

**Seeding Test Data**: Use `database_service/seed-test-data.sql` for test users.

## Deployment

### Docker Compose (Recommended)
```bash
# Build and start all services
task docker:build
task docker:up

# Start services in background
task docker:upd

# View logs
task docker:logs

# Stop services
task docker:down
```

### Production Environment Variables
- `DATABASE_URL`: PostgreSQL connection string
- `JWT_SECRET`: Secret key for JWT tokens (change from default!)
- `GRPC_LLM_SERVICE_URL`: LLM service address
- `PORT`: API server port (default: 8000)

### Service Dependencies
1. PostgreSQL database must be running and migrated
2. LLM service must be available for API server
3. API server must be running for frontend

