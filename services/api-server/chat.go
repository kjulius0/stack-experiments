package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	llmpb "api-server/proto"
)

// LLMStream interface for testability
type LLMStream interface {
	Recv() (*llmpb.MessageChunk, error)
	CloseSend() error
}

// SendMessageToLLM sends a message to the LLM service and returns the stream client
func SendMessageToLLM(ctx context.Context, message, userID string) (LLMStream, error) {
	// Get LLM service URL from environment or config
	serviceURL := GetLLMServiceURL()

	logger.Debug("Attempting to connect to LLM service",
		slog.String("service_url", serviceURL),
		slog.String("user_id", userID))

	// Create gRPC channel to LLM service
	channel, err := CreateLLMChannel(serviceURL)
	if err != nil {
		logger.Error("Failed to create gRPC channel to LLM service",
			slog.String("service_url", serviceURL),
			slog.Any("error", err))
		return nil, fmt.Errorf("failed to create LLM channel: %w", err)
	}

	// Create LLM service client
	client := llmpb.NewLLMServiceClient(channel)

	// Create message request
	request := &llmpb.MessageRequest{
		Content: message,
		UserId:  userID,
	}

	// Send message and get stream
	stream, err := client.SendMessage(ctx, request)
	if err != nil {
		channel.Close()
		return nil, fmt.Errorf("failed to send message to LLM: %w", err)
	}

	return stream, nil
}

// CreateLLMChannel creates a gRPC channel to the LLM service
func CreateLLMChannel(serviceURL string) (*grpc.ClientConn, error) {
	// Create insecure channel for development
	// In production, this should use TLS
	channel, err := grpc.NewClient(serviceURL, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to create LLM channel: %w", err)
	}

	return channel, nil
}

// GetLLMServiceURL returns the LLM service URL from environment or default
func GetLLMServiceURL() string {
	serviceURL := os.Getenv("GRPC_LLM_SERVICE_URL")
	if serviceURL == "" {
		logger.Warn("GRPC_LLM_SERVICE_URL environment variable not set, using localhost default")
		return "localhost:50051" // Default for development
	}
	logger.Debug("Using LLM service URL from environment", slog.String("url", serviceURL))
	return serviceURL
}
