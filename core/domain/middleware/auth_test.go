package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/logger"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/middleware"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/security"
)

func TestMain(m *testing.M) {
	// Initialize the logger in dev mode for tests
	logger.Init("dev")
	m.Run()
}

func TestAuthMiddleware_Success(t *testing.T) {
	// Create a valid token
	claims := &security.AuthClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
		},
		UserId: 123,
		Roles:  []security.Role{security.RoleUser},
	}

	secretKey := "test-secret-key"
	tokenString, err := security.CreateToken(claims, secretKey)
	if err != nil {
		t.Fatalf("Failed to create token: %v", err)
	}

	// Setup Gin
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.AuthMiddleware(secretKey))
	router.GET("/test", func(c *gin.Context) {
		// Retrieve claims from context
		claimsValue, exists := c.Get("claims")
		if !exists {
			t.Error("Expected claims to be set in context")
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}
		
		authClaims, ok := claimsValue.(*security.AuthClaims)
		if !ok {
			t.Error("Expected claims to be of type *security.AuthClaims")
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}
		
		if authClaims.UserId != 123 {
			t.Errorf("Expected UserId to be 123, got %d", authClaims.UserId)
		}
		
		c.Status(http.StatusOK)
	})

	// Make request
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, resp.Code)
	}
}

func TestAuthMiddleware_MissingAuthorizationHeader(t *testing.T) {
	// Setup Gin
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.AuthMiddleware("test-secret-key"))
	router.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// Make request without Authorization header
	req := httptest.NewRequest("GET", "/test", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusUnauthorized {
		t.Errorf("Expected status code %d, got %d", http.StatusUnauthorized, resp.Code)
	}
}

func TestAuthMiddleware_InvalidAuthorizationType(t *testing.T) {
	// Setup Gin
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.AuthMiddleware("test-secret-key"))
	router.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// Make request with invalid auth type
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Basic some-token")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusUnauthorized {
		t.Errorf("Expected status code %d, got %d", http.StatusUnauthorized, resp.Code)
	}
}

func TestAuthMiddleware_InvalidToken(t *testing.T) {
	// Setup Gin
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.AuthMiddleware("test-secret-key"))
	router.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// Make request with invalid token
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusUnauthorized {
		t.Errorf("Expected status code %d, got %d", http.StatusUnauthorized, resp.Code)
	}
}

func TestAuthMiddleware_ExpiredToken(t *testing.T) {
	// Create an expired token
	claims := &security.AuthClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)), // Expired 1 hour ago
		},
		UserId: 123,
		Roles:  []security.Role{security.RoleUser},
	}

	secretKey := "test-secret-key"
	tokenString, err := security.CreateToken(claims, secretKey)
	if err != nil {
		t.Fatalf("Failed to create token: %v", err)
	}

	// Setup Gin
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.AuthMiddleware(secretKey))
	router.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// Make request with expired token
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusUnauthorized {
		t.Errorf("Expected status code %d, got %d", http.StatusUnauthorized, resp.Code)
	}
}

func TestAuthMiddleware_SkipPaths_Match(t *testing.T) {
	// Setup Gin
	gin.SetMode(gin.TestMode)
	router := gin.New()
	// Skip auth for /health endpoint
	router.Use(middleware.AuthMiddleware("test-secret-key", "/health"))
	router.GET("/health", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// Make request to skipped path without authorization header
	req := httptest.NewRequest("GET", "/health", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	// Should succeed because path is skipped
	if resp.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, resp.Code)
	}
}

func TestAuthMiddleware_SkipPaths_NoMatch(t *testing.T) {
	// Setup Gin
	gin.SetMode(gin.TestMode)
	router := gin.New()
	// Skip auth for /health endpoint
	router.Use(middleware.AuthMiddleware("test-secret-key", "/health"))
	router.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// Make request to non-skipped path without authorization header
	req := httptest.NewRequest("GET", "/test", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	// Should fail because path is not skipped
	if resp.Code != http.StatusUnauthorized {
		t.Errorf("Expected status code %d, got %d", http.StatusUnauthorized, resp.Code)
	}
}

func TestAuthMiddleware_MultipleSkipPaths(t *testing.T) {
	// Setup Gin
	gin.SetMode(gin.TestMode)
	router := gin.New()
	// Skip auth for /health and /metrics endpoints
	router.Use(middleware.AuthMiddleware("test-secret-key", "/health", "/metrics"))
	router.GET("/health", func(c *gin.Context) {
		c.String(http.StatusOK, "health")
	})
	router.GET("/metrics", func(c *gin.Context) {
		c.String(http.StatusOK, "metrics")
	})
	router.GET("/secure", func(c *gin.Context) {
		c.String(http.StatusOK, "secure")
	})

	// Test /health endpoint (should be skipped)
	req := httptest.NewRequest("GET", "/health", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Errorf("Expected status code %d for /health, got %d", http.StatusOK, resp.Code)
	}

	// Test /metrics endpoint (should be skipped)
	req = httptest.NewRequest("GET", "/metrics", nil)
	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Errorf("Expected status code %d for /metrics, got %d", http.StatusOK, resp.Code)
	}

	// Test /secure endpoint (should require auth)
	req = httptest.NewRequest("GET", "/secure", nil)
	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	if resp.Code != http.StatusUnauthorized {
		t.Errorf("Expected status code %d for /secure, got %d", http.StatusUnauthorized, resp.Code)
	}
}