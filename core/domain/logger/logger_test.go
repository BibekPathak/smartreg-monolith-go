package logger_test

import (
	"testing"

	"github.com/smarbltech/smartreg-monolith-go/core/domain/logger"
)

func TestMain(m *testing.M) {
	// Initialize the logger in dev mode for tests
	logger.Init("dev")
	m.Run()
}

func TestInitDevMode(t *testing.T) {
	// Test that initialization in dev mode works
	logger.Init("dev")

	if logger.Log == nil {
		t.Error("Expected logger to be initialized in dev mode")
	}
}

func TestInitProductionMode(t *testing.T) {
	// Test that initialization in production mode works
	logger.Init("prod")

	if logger.Log == nil {
		t.Error("Expected logger to be initialized in production mode")
	}

	// Reset to dev mode for other tests
	logger.Init("dev")
}

func TestInitDefaultMode(t *testing.T) {
	// Test that initialization with empty mode works (defaults to production)
	logger.Init("")

	if logger.Log == nil {
		t.Error("Expected logger to be initialized with default mode")
	}

	// Reset to dev mode
	logger.Init("dev")
}

func TestGetLogger(t *testing.T) {
	// Test that Get returns the initialized logger
	logger.Init("dev")
	log := logger.Get()

	if log == nil {
		t.Error("Expected Get() to return a logger instance")
	}

	if log != logger.Log {
		t.Error("Expected Get() to return the same logger instance")
	}
}

func TestBasicLogging(t *testing.T) {
	// Test basic logging functionality
	logger.Init("dev")
	log := logger.Get()

	// These should not panic
	log.Info("Test info message")
	log.Debug("Test debug message")
	log.Warn("Test warn message")
	log.Error("Test error message")

	// Test structured logging
	log.Infow("Test structured message",
		"key1", "value1",
		"key2", 42)
}
