// Chat Demo API
//
// This is a demo API for a chat application with magic link authentication.
//
// @title Chat Demo API
// @version 1.0.0
// @description This is a demo API for a chat application with magic link authentication.
// @host localhost:8000
// @BasePath /
// @schemes http
// @securityDefinitions.apikey bearerAuth
// @in header
// @name Authorization
// @description Enter JWT token with Bearer prefix
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"api-server/models"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/stephenafamo/bob"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	db     bob.Executor
	logger *slog.Logger
)

func initDatabase() {
	if db != nil {
		return // Already initialized
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgresql://postgres:password@localhost:5432/myapp?sslmode=disable"
	}

	logger.Info("Connecting to database", slog.String("url", databaseURL))

	var err error
	db, err = bob.Open("postgres", databaseURL)
	if err != nil {
		logger.Error("Failed to connect to database", slog.Any("error", err))
		os.Exit(1)
	}

	logger.Info("Database connection established")
}

func main() {
	// Initialize structured logging
	logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	slog.SetDefault(logger)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	// Initialize database connection
	initDatabase()

	router := setupRouter()

	logger.Info("Starting Chat Demo API server",
		slog.String("port", port),
		slog.String("health_endpoint", fmt.Sprintf("http://localhost:%s/health", port)),
		slog.String("docs_endpoint", fmt.Sprintf("http://localhost:%s/swagger/index.html", port)),
	)

	if err := http.ListenAndServe(":"+port, router); err != nil {
		logger.Error("Server failed to start", slog.Any("error", err))
		os.Exit(1)
	}
}

func setupRouter() chi.Router {
	logger.Info("Setting up router with middleware and routes")
	router := chi.NewRouter()

	// Middleware
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(corsMiddleware)

	// Swagger documentation
	router.Get("/swagger/*", httpSwagger.WrapHandler)
	logger.Debug("Swagger documentation endpoint registered")

	// Public routes
	router.Get("/health", healthHandler)
	router.Post("/auth/magic-link", magicLinkHandler)
	router.Post("/auth/verify-token", verifyTokenHandler)
	logger.Debug("Public routes registered", slog.Any("routes", []string{"/health", "/auth/magic-link", "/auth/verify-token"}))

	// Protected API routes
	router.Route("/api", func(r chi.Router) {
		r.Use(authMiddleware)
		r.Get("/chat/stream", chatStreamHandler)
	})
	logger.Debug("Protected API routes registered", slog.Any("routes", []string{"/api/chat/stream"}))

	logger.Info("Router setup completed")
	return router
}

// CORS middleware
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Debug("CORS middleware processing request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.String("origin", r.Header.Get("Origin")))

		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Accept, Cache-Control")

		if r.Method == "OPTIONS" {
			logger.Debug("CORS preflight request handled", slog.String("path", r.URL.Path))
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// Auth middleware to validate JWT tokens
func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		logger.Debug("Auth middleware checking request",
			slog.String("path", r.URL.Path),
			slog.String("method", r.Method),
			slog.Bool("has_auth_header", authHeader != ""))

		if authHeader == "" {
			logger.Warn("Missing authorization header", slog.String("path", r.URL.Path))
			http.Error(w, "Authorization header required", http.StatusUnauthorized)
			return
		}

		// Extract token from "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			logger.Warn("Invalid authorization header format",
				slog.String("auth_header", authHeader),
				slog.String("path", r.URL.Path))
			http.Error(w, "Invalid authorization header format", http.StatusUnauthorized)
			return
		}

		token := parts[1]
		secret := getJWTSecret()

		claims, err := ValidateToken(token, secret)
		if err != nil {
			logger.Warn("Token validation failed",
				slog.String("token_prefix", token[:min(20, len(token))]+"..."),
				slog.Any("error", err))
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		logger.Debug("Token validated successfully",
			slog.String("user_id", claims.UserID),
			slog.String("email", claims.Email))

		// Add claims to request context
		ctx := context.WithValue(r.Context(), "user_claims", claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Health check handler
// @Summary Health Check
// @Description Get the health status of the API
// @Tags health
// @Produce json
// @Success 200 {object} HealthResponse
// @Router /health [get]
func healthHandler(w http.ResponseWriter, r *http.Request) {
	response := HealthResponse{
		Status: "healthy",
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		logger.Error("Failed to encode health response", slog.Any("error", err))
	}
}

// Magic link handler
// @Summary Generate Magic Link
// @Description Generate a magic link for email-based authentication
// @Tags auth
// @Accept json
// @Produce json
// @Param request body MagicLinkRequest true "Magic link request"
// @Success 200 {object} MagicLinkResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/magic-link [post]
func magicLinkHandler(w http.ResponseWriter, r *http.Request) {
	var request MagicLinkRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		logger.Warn("Invalid request body for magic link", slog.Any("error", err))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Invalid request body"})
		return
	}

	logger.Info("Magic link requested", slog.String("email", request.Email))

	// Validate email format
	if !isValidEmail(request.Email) {
		logger.Warn("Invalid email format", slog.String("email", request.Email))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Invalid email format"})
		return
	}

	// Check if user exists in database
	user, err := getUserByEmail(request.Email)
	if err != nil {
		logger.Warn("User not found for magic link", slog.String("email", request.Email))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "User not found"})
		return
	}

	// Generate magic link token
	secret := getJWTSecret()
	token, err := CreateToken(user.ID, user.Email, user.IsCustomer, secret)
	if err != nil {
		logger.Error("Failed to generate token",
			slog.String("email", user.Email),
			slog.Any("error", err))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Failed to generate token"})
		return
	}

	// Log magic link (instead of sending email)
	magicLink := fmt.Sprintf("http://localhost:3000/auth/verify?token=%s", token)
	logger.Info("Magic link generated",
		slog.String("email", user.Email),
		slog.String("magic_link", magicLink))

	response := MagicLinkResponse{
		Message: "magic link sent to server logs (check console)",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Verify token handler
// @Summary Verify Magic Link Token
// @Description Verify a magic link token and return access token with user information
// @Tags auth
// @Accept json
// @Produce json
// @Param request body VerifyTokenRequest true "Token verification request"
// @Success 200 {object} VerifyTokenResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/verify-token [post]
func verifyTokenHandler(w http.ResponseWriter, r *http.Request) {
	logger.Debug("Token verification requested")
	var request VerifyTokenRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		logger.Warn("Invalid request body for token verification", slog.Any("error", err))
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	logger.Debug("Validating verification token", slog.String("token_prefix", request.Token[:min(20, len(request.Token))]+"..."))

	secret := getJWTSecret()
	claims, err := ValidateToken(request.Token, secret)
	if err != nil {
		logger.Warn("Token verification failed",
			slog.String("token_prefix", request.Token[:min(20, len(request.Token))]+"..."),
			slog.Any("error", err))
		http.Error(w, "Invalid token", http.StatusUnauthorized)
		return
	}

	logger.Debug("Token verified successfully, generating access token",
		slog.String("user_id", claims.UserID),
		slog.String("email", claims.Email))

	// Generate new access token (same payload, fresh expiry)
	accessToken, err := CreateToken(claims.UserID, claims.Email, claims.IsCustomer, secret)
	if err != nil {
		logger.Error("Failed to generate access token",
			slog.String("user_id", claims.UserID),
			slog.Any("error", err))
		http.Error(w, "Failed to generate access token", http.StatusInternalServerError)
		return
	}

	response := VerifyTokenResponse{
		AccessToken: accessToken,
		User: UserResponse{
			ID:         claims.UserID,
			Email:      claims.Email,
			IsCustomer: claims.IsCustomer,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		logger.Error("Failed to encode token verification response",
			slog.String("user_id", claims.UserID),
			slog.Any("error", err))
	}

	logger.Info("Token verification completed successfully",
		slog.String("user_id", claims.UserID),
		slog.String("email", claims.Email))
}

// Chat stream handler (Server-Sent Events)
// @Summary Stream Chat Response
// @Description Stream AI chat response using Server-Sent Events (SSE)
// @Tags chat
// @Produce text/event-stream
// @Param message query string true "Message to send to AI"
// @Security bearerAuth
// @Success 200 {string} string "Server-Sent Events stream"
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/chat/stream [get]
func chatStreamHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value("user_claims").(*AuthClaims)
	if !ok {
		http.Error(w, "User claims not found", http.StatusInternalServerError)
		return
	}

	message := r.URL.Query().Get("message")
	if message == "" {
		http.Error(w, "Message parameter required", http.StatusBadRequest)
		return
	}

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher := w.(http.Flusher)
	writeSSE := func(event, data string) {
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data)
		flusher.Flush()
	}

	writeSSE("connect", "Connected to chat stream")

	logger.Debug("Attempting to connect to LLM service",
		slog.String("user_id", claims.UserID),
		slog.String("message_preview", message[:min(50, len(message))]))

	stream, err := SendMessageToLLM(r.Context(), message, claims.UserID)
	if err != nil {
		logger.Error("Failed to connect to LLM service",
			slog.String("user_id", claims.UserID),
			slog.Any("error", err))
		writeSSE("error", fmt.Sprintf("Failed to connect to LLM service: %v", err))
		return
	}

	logger.Debug("Successfully connected to LLM service", slog.String("user_id", claims.UserID))

	// Stream directly
	logger.Debug("Starting message stream processing", slog.String("user_id", claims.UserID))
	for {
		chunk, err := stream.Recv()
		if err == io.EOF || status.Code(err) == codes.OutOfRange {
			logger.Debug("Stream completed normally", slog.String("user_id", claims.UserID))
			writeSSE("end", "Stream completed")
			return
		}
		if err != nil {
			logger.Error("Stream error occurred",
				slog.String("user_id", claims.UserID),
				slog.Any("error", err))
			writeSSE("error", fmt.Sprintf("Stream error: %v", err))
			return
		}

		logger.Debug("Received chunk from LLM",
			slog.String("user_id", claims.UserID),
			slog.String("text_preview", chunk.Text[:min(50, len(chunk.Text))]),
			slog.Bool("is_final", chunk.IsFinal))

		writeSSE("message", chunk.Text)

		if chunk.IsFinal {
			logger.Info("Stream completed with final chunk", slog.String("user_id", claims.UserID))
			writeSSE("end", "Stream completed")
			return
		}
	}
}

// Helper functions

func getJWTSecret() string {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return "test-secret" // Default for testing
	}
	return secret
}

func isValidEmail(email string) bool {
	return strings.Contains(email, "@") && strings.Contains(email, ".")
}

// User represents a user from the database
type User struct {
	ID         string
	Email      string
	IsCustomer bool
}

func getUserByEmail(email string) (*User, error) {
	logger.Debug("Looking up user by email", slog.String("email", email))

	// Ensure database is initialized
	initDatabase()

	// Query user by email using BOB
	dbUser, err := models.Users.Query(
		models.SelectWhere.Users.Email.EQ(email),
	).One(context.Background(), db)
	if err != nil {
		logger.Warn("User lookup failed",
			slog.String("email", email),
			slog.Any("error", err))
		return nil, fmt.Errorf("user not found")
	}

	logger.Debug("User found",
		slog.String("email", email),
		slog.String("user_id", dbUser.ID),
		slog.Bool("is_customer", dbUser.IsCustomer))

	return &User{
		ID:         dbUser.ID,
		Email:      dbUser.Email,
		IsCustomer: dbUser.IsCustomer,
	}, nil
}
