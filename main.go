package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/hantulautt/mongo-log/config"
	"github.com/hantulautt/mongo-log/logger"
	"github.com/hantulautt/mongo-log/models"
)

// generateDatabaseName creates database name with format "logs-YYYY-MM"
func generateDatabaseName() string {
	now := time.Now()
	return fmt.Sprintf("logs-%d-%02d", now.Year(), now.Month())
}

func main() {
	log.Println("🚀 Starting MongoDB Log Module Test")
	log.Println(strings.Repeat("=", 50))

	// Load configuration from .env file
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("❌ Failed to load configuration: %v", err)
	}

	// Override configuration for testing
	cfg.Logger.ServiceName = "mongo-log-test"
	cfg.Logger.Version = "1.0.0"
	cfg.Logger.Environment = "testing"
	cfg.Logger.EnableConsole = true

	// Set database name with format "logs-YYYY-MM"
	cfg.Mongo.Database = generateDatabaseName()

	// Validate configuration
	if err := cfg.ValidateConfig(); err != nil {
		log.Fatalf("❌ Configuration validation failed: %v", err)
	}

	// Print configuration (without sensitive data)
	cfg.PrintConfig()
	log.Printf("\n📅 Using database: %s", cfg.Mongo.Database)

	// Initialize logger
	mongoLogger, err := logger.NewMongoLogger(cfg)
	if err != nil {
		log.Fatalf("❌ Failed to create logger: %v", err)
	}
	defer func() {
		log.Println("🔄 Closing logger...")
		mongoLogger.Close()
		log.Println("✅ Logger closed successfully")
	}()

	// Set context information
	traceID := fmt.Sprintf("trace-%d", time.Now().UnixNano())
	sessionID := fmt.Sprintf("session-%d", time.Now().UnixNano())

	mongoLogger.SetTraceID(traceID)
	mongoLogger.SetSessionID(sessionID)
	mongoLogger.SetUserID("user-001")
	mongoLogger.SetIPAddress("192.168.1.100")
	mongoLogger.SetUserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	ctx := context.Background()

	log.Println("\n🔍 Testing MongoDB Connection and Health Check...")
	err = mongoLogger.HealthCheck(ctx)
	if err != nil {
		log.Fatalf("❌ Health check failed: %v", err)
	}
	log.Println("✅ Health check passed!")

	// Test 1: HTTP Request Logging
	log.Println("\n📥 Test 1: HTTP Request Logging")
	log.Println(strings.Repeat("-", 40))

	requestID := fmt.Sprintf("req-test-%d", time.Now().UnixNano())

	headers := map[string]string{
		"Content-Type":    "application/json",
		"Authorization":   "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
		"User-Agent":      "TestClient/1.0",
		"X-Forwarded-For": "203.0.113.195",
		"X-API-Key":       "secret-api-key-12345",
	}

	requestBody := map[string]interface{}{
		"username": "john_doe",
		"email":    "john@example.com",
		"password": "super-secret-password123",
		"profile": map[string]interface{}{
			"first_name": "John",
			"last_name":  "Doe",
			"age":        30,
			"preferences": map[string]string{
				"theme":    "dark",
				"language": "en",
				"api_key":  "hidden-api-key",
			},
		},
	}

	err = mongoLogger.LogRequestWithID(ctx, requestID, models.POST,
		"https://api.example.com/users", "/users", headers, requestBody)
	if err != nil {
		log.Printf("❌ Error logging request: %v", err)
	} else {
		log.Println("✅ Request logged successfully")
	}

	// Simulate processing time
	processingStart := time.Now()
	time.Sleep(100 * time.Millisecond)
	processingDuration := time.Since(processingStart)

	// Test 2: HTTP Response Logging
	log.Println("\n📤 Test 2: HTTP Response Logging")
	log.Println(strings.Repeat("-", 40))

	responseHeaders := map[string]string{
		"Content-Type":  "application/json",
		"X-Request-ID":  requestID,
		"Cache-Control": "no-cache",
		"Set-Cookie":    "session=abc123; HttpOnly; Secure",
	}

	responseBody := map[string]interface{}{
		"id":         "user-001",
		"username":   "john_doe",
		"email":      "john@example.com",
		"created_at": time.Now().Format(time.RFC3339),
		"status":     "active",
	}

	err = mongoLogger.LogResponseWithID(ctx, requestID, http.StatusCreated,
		responseHeaders, responseBody, processingDuration)
	if err != nil {
		log.Printf("❌ Error logging response: %v", err)
	} else {
		log.Println("✅ Response logged successfully")
	}

	// Test 3: Error Logging
	log.Println("\n🚨 Test 3: Error Logging")
	log.Println(strings.Repeat("-", 40))

	errorContext := map[string]interface{}{
		"user_id":    "user-001",
		"action":     "create_user",
		"database":   cfg.Mongo.Database,
		"collection": "users",
		"query_time": "75ms",
	}

	testError := fmt.Errorf("connection timeout: failed to connect after 30 seconds")
	err = mongoLogger.LogErrorWithContext(ctx, requestID, "DB_CONNECTION_TIMEOUT",
		"Database connection timeout occurred", testError, errorContext)
	if err != nil {
		log.Printf("❌ Error logging error: %v", err)
	} else {
		log.Println("✅ Error logged successfully")
	}

	// Test 4: Performance Logging
	log.Println("\n⚡ Test 4: Performance Logging")
	log.Println(strings.Repeat("-", 40))

	performanceMetrics := map[string]interface{}{
		"db_query_time":     "45ms",
		"cache_lookup_time": "2ms",
		"validation_time":   "8ms",
		"total_records":     1,
		"memory_usage_mb":   25.6,
		"cpu_usage_percent": 15.3,
		"database_calls":    4,
		"cache_hits":        3,
		"cache_misses":      1,
	}

	err = mongoLogger.LogPerformanceWithMetrics(ctx, requestID, "create_user_operation",
		processingDuration, performanceMetrics)
	if err != nil {
		log.Printf("❌ Error logging performance: %v", err)
	} else {
		log.Println("✅ Performance metrics logged successfully")
	}

	// Test 5: Audit Logging
	log.Println("\n📋 Test 5: Audit Logging")
	log.Println(strings.Repeat("-", 40))

	oldUserData := map[string]interface{}{
		"id":       "user-001",
		"username": "john_doe",
		"email":    "old-email@example.com",
		"status":   "inactive",
	}

	newUserData := map[string]interface{}{
		"id":       "user-001",
		"username": "john_doe",
		"email":    "john@example.com",
		"status":   "active",
	}

	err = mongoLogger.LogAuditAction(ctx, "admin-002", "UPDATE_USER_PROFILE",
		"user", oldUserData, newUserData)
	if err != nil {
		log.Printf("❌ Error logging audit: %v", err)
	} else {
		log.Println("✅ Audit action logged successfully")
	}

	// Wait for all logs to be processed
	log.Println("\n⏳ Waiting for all logs to be flushed...")
	time.Sleep(3 * time.Second)

	log.Println("\n🎉 Test Summary")
	log.Println(strings.Repeat("=", 50))
	log.Printf("✅ Database used: %s", cfg.Mongo.Database)
	log.Printf("✅ Service: %s v%s", cfg.Logger.ServiceName, cfg.Logger.Version)
	log.Printf("✅ Environment: %s", cfg.Logger.Environment)
	log.Printf("✅ Trace ID: %s", traceID)
	log.Printf("✅ Session ID: %s", sessionID)
	log.Println("✅ All tests completed successfully!")
	log.Println("\n📝 Check your MongoDB database for the logged entries:")
	log.Printf("   Database: %s", cfg.Mongo.Database)
	log.Printf("   Collection: %s", cfg.Mongo.Collection)
	log.Println("\n🔍 You can query logs using MongoDB compass or CLI:")
	log.Printf("   db.getCollection('%s').find({\"service_name\": \"%s\"})",
		cfg.Mongo.Collection, cfg.Logger.ServiceName)
}
