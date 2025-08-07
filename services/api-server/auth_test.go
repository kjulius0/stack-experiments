package main

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestJWTAuth(t *testing.T) {
	secret := "test-secret-key"

	t.Run("CreateToken generates valid JWT", func(t *testing.T) {
		userID := "user-123"
		email := "test@example.com"
		isCustomer := true

		token, err := CreateToken(userID, email, isCustomer, secret)
		if err != nil {
			t.Fatalf("CreateToken failed: %v", err)
		}

		if token == "" {
			t.Fatal("CreateToken returned empty token")
		}

		// Verify it's a valid JWT by parsing it
		_, err = jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				t.Fatalf("Unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(secret), nil
		})

		if err != nil {
			t.Fatalf("Generated token is not valid JWT: %v", err)
		}
	})

	t.Run("CreateToken includes correct claims", func(t *testing.T) {
		userID := "user-456"
		email := "customer@example.com"
		isCustomer := false

		token, err := CreateToken(userID, email, isCustomer, secret)
		if err != nil {
			t.Fatalf("CreateToken failed: %v", err)
		}

		// Parse and verify claims
		parsedToken, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
			return []byte(secret), nil
		})

		if err != nil {
			t.Fatalf("Failed to parse token: %v", err)
		}

		claims, ok := parsedToken.Claims.(jwt.MapClaims)
		if !ok {
			t.Fatal("Failed to parse claims")
		}

		if claims["user_id"] != userID {
			t.Errorf("Expected user_id %s, got %v", userID, claims["user_id"])
		}

		if claims["email"] != email {
			t.Errorf("Expected email %s, got %v", email, claims["email"])
		}

		if claims["is_customer"] != isCustomer {
			t.Errorf("Expected is_customer %v, got %v", isCustomer, claims["is_customer"])
		}

		// Check expiration is set
		exp, exists := claims["exp"]
		if !exists {
			t.Fatal("Token should have expiration claim")
		}

		expTime := time.Unix(int64(exp.(float64)), 0)
		if time.Until(expTime) > 11*time.Minute {
			t.Error("Token expires too far in future (should be ~10 minutes)")
		}

		if time.Until(expTime) < 9*time.Minute {
			t.Error("Token expires too soon (should be ~10 minutes)")
		}
	})

	t.Run("ValidateToken validates correct token", func(t *testing.T) {
		userID := "user-789"
		email := "valid@example.com"
		isCustomer := true

		token, err := CreateToken(userID, email, isCustomer, secret)
		if err != nil {
			t.Fatalf("CreateToken failed: %v", err)
		}

		claims, err := ValidateToken(token, secret)
		if err != nil {
			t.Fatalf("ValidateToken failed: %v", err)
		}

		if claims.UserID != userID {
			t.Errorf("Expected UserID %s, got %s", userID, claims.UserID)
		}

		if claims.Email != email {
			t.Errorf("Expected Email %s, got %s", email, claims.Email)
		}

		if claims.IsCustomer != isCustomer {
			t.Errorf("Expected IsCustomer %v, got %v", isCustomer, claims.IsCustomer)
		}
	})

	t.Run("ValidateToken rejects invalid signature", func(t *testing.T) {
		token, _ := CreateToken("user", "email", true, "wrong-secret")

		_, err := ValidateToken(token, secret)
		if err == nil {
			t.Fatal("ValidateToken should reject token with wrong signature")
		}
	})

	t.Run("ValidateToken rejects expired token", func(t *testing.T) {
		// Create token that expires immediately
		claims := jwt.MapClaims{
			"user_id":     "user",
			"email":       "test@example.com",
			"is_customer": true,
			"exp":         time.Now().Add(-1 * time.Hour).Unix(), // Expired 1 hour ago
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, err := token.SignedString([]byte(secret))
		if err != nil {
			t.Fatalf("Failed to create expired token: %v", err)
		}

		_, err = ValidateToken(tokenString, secret)
		if err == nil {
			t.Fatal("ValidateToken should reject expired token")
		}
	})

	t.Run("ValidateToken rejects malformed token", func(t *testing.T) {
		_, err := ValidateToken("invalid.token.here", secret)
		if err == nil {
			t.Fatal("ValidateToken should reject malformed token")
		}
	})

	t.Run("CreateAuthSession stores session in database", func(t *testing.T) {
		// This will test database interaction - we'll implement this after basic JWT functionality
		t.Skip("Database session storage test - implement after basic JWT")
	})

	t.Run("ValidateAuthSession validates stored session", func(t *testing.T) {
		// This will test database interaction
		t.Skip("Database session validation test - implement after basic JWT")
	})

	t.Run("CleanExpiredSessions removes old sessions", func(t *testing.T) {
		// This will test database cleanup
		t.Skip("Session cleanup test - implement after basic JWT")
	})
}