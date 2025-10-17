package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"context"

	"github.com/hantulautt/mongo-log/config"
	"github.com/hantulautt/mongo-log/logger"
	"github.com/hantulautt/mongo-log/models"
)

// Constants for repeated strings
const (
	ContentTypeJSON   = "application/json"
	ContentTypeHeader = "Content-Type"
	UserNotFoundError = "user not found"
	UserNotFoundMsg   = "User not found"
	FailedToFetchUser = "Failed to fetch user"
)

// User represents a user in our system
type User struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// UserRequest represents incoming user creation request
type UserRequest struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// Global logger instance
var mongoLogger *logger.MongoLogger

// This is an example implementation, not meant to be run directly.
// To run this server, uncomment the main function below or rename mainServer to main.

// Uncomment this to make it runnable:
// func main() {
//     mainServer()
// }

func mainServer() {
	// Initialize logger
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	mongoLogger, err = logger.NewMongoLogger(cfg)
	if err != nil {
		log.Fatal("Failed to create logger:", err)
	}
	defer mongoLogger.Close()

	// Setup routes with logging middleware
	http.HandleFunc("/api/users", loggingMiddleware(handleUsers))
	http.HandleFunc("/api/users/", loggingMiddleware(handleUserByID))
	http.HandleFunc("/health", loggingMiddleware(handleHealth))

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// loggingMiddleware wraps handlers with comprehensive logging
func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Generate unique request ID
		requestID := fmt.Sprintf("req-%s-%d",
			time.Now().Format("2006-01-02"), time.Now().UnixNano())

		ctx := context.WithValue(r.Context(), "request_id", requestID)
		r = r.WithContext(ctx)

		// Set common logger context
		mongoLogger.SetIPAddress(getClientIP(r))
		mongoLogger.SetUserAgent(r.UserAgent())

		if userID := r.Header.Get("X-User-ID"); userID != "" {
			mongoLogger.SetUserID(userID)
		}

		if sessionID := r.Header.Get("X-Session-ID"); sessionID != "" {
			mongoLogger.SetSessionID(sessionID)
		}

		// Log incoming request
		headers := extractHeaders(r)
		body := readRequestBody(r)

		mongoLogger.LogRequestWithID(ctx, requestID,
			models.HTTPMethod(r.Method),
			r.URL.String(), r.URL.Path, headers, body)

		start := time.Now()

		// Create response writer wrapper to capture response
		rw := &responseWriter{
			ResponseWriter: w,
			statusCode:     200,
			body:           make([]byte, 0),
		}

		// Call next handler
		next(rw, r)

		duration := time.Since(start)

		// Log response
		responseHeaders := map[string]string{
			ContentTypeHeader: w.Header().Get(ContentTypeHeader),
			"X-Request-ID":    requestID,
			"X-Response-Time": fmt.Sprintf("%.2fms", float64(duration.Nanoseconds())/1000000),
		}

		var responseBody interface{}
		if len(rw.body) > 0 {
			json.Unmarshal(rw.body, &responseBody)
		}

		mongoLogger.LogResponseWithID(ctx, requestID, rw.statusCode,
			responseHeaders, responseBody, duration)

		// Log performance metrics
		performanceMetrics := map[string]interface{}{
			"response_time_ms": duration.Milliseconds(),
			"status_code":      rw.statusCode,
			"response_size":    len(rw.body),
			"method":           r.Method,
			"path":             r.URL.Path,
			"user_agent":       r.UserAgent(),
		}

		mongoLogger.LogPerformanceWithMetrics(ctx, requestID,
			fmt.Sprintf("%s_%s", r.Method, r.URL.Path),
			duration, performanceMetrics)
	}
}

// handleUsers handles POST /api/users (create) and GET /api/users (list)
func handleUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestID := ctx.Value("request_id").(string)

	switch r.Method {
	case http.MethodPost:
		handleCreateUser(w, r, ctx, requestID)
	case http.MethodGet:
		handleListUsers(w, r, ctx, requestID)
	default:
		handleMethodNotAllowed(w, r, ctx, requestID)
	}
}

// handleCreateUser creates a new user
func handleCreateUser(w http.ResponseWriter, r *http.Request, ctx context.Context, requestID string) {
	var userReq UserRequest

	// Parse request body
	if err := json.NewDecoder(r.Body).Decode(&userReq); err != nil {
		// Log parsing error
		mongoLogger.LogErrorWithContext(ctx, requestID, "JSON_PARSE_ERROR",
			"Failed to parse request body", err, map[string]interface{}{
				"content_type": r.Header.Get(ContentTypeHeader),
				"body_size":    r.ContentLength,
			})

		sendErrorResponse(w, ctx, requestID, 400, "Invalid JSON format", err)
		return
	}

	// Validate request
	if err := validateUserRequest(userReq); err != nil {
		mongoLogger.LogErrorWithContext(ctx, requestID, "VALIDATION_ERROR",
			"User request validation failed", err, map[string]interface{}{
				"email":      userReq.Email,
				"first_name": userReq.FirstName,
				"last_name":  userReq.LastName,
			})

		sendErrorResponse(w, ctx, requestID, 400, "Validation failed", err)
		return
	}

	// Simulate user creation (replace with actual database logic)
	user, err := createUserInDatabase(userReq)
	if err != nil {
		mongoLogger.LogErrorWithContext(ctx, requestID, "DATABASE_ERROR",
			"Failed to create user in database", err, map[string]interface{}{
				"operation": "insert_user",
				"table":     "users",
				"email":     userReq.Email,
			})

		sendErrorResponse(w, ctx, requestID, 500, "Failed to create user", err)
		return
	}

	// Log audit trail for user creation
	mongoLogger.LogAuditAction(ctx,
		getActorID(r), "CREATE_USER", "user", nil, user)

	// Send success response
	response := map[string]interface{}{
		"success": true,
		"data":    user,
		"message": "User created successfully",
	}

	w.Header().Set(ContentTypeHeader, ContentTypeJSON)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// handleListUsers returns list of users
func handleListUsers(w http.ResponseWriter, r *http.Request, ctx context.Context, requestID string) {
	// Parse query parameters
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 10
	}

	// Simulate database query
	users, total, err := getUsersFromDatabase(page, limit)
	if err != nil {
		mongoLogger.LogErrorWithContext(ctx, requestID, "DATABASE_QUERY_ERROR",
			"Failed to fetch users from database", err, map[string]interface{}{
				"operation": "select_users",
				"page":      page,
				"limit":     limit,
			})

		sendErrorResponse(w, ctx, requestID, 500, "Failed to fetch users", err)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"data":    users,
		"meta": map[string]interface{}{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": (total + limit - 1) / limit,
		},
	}

	w.Header().Set(ContentTypeHeader, ContentTypeJSON)
	json.NewEncoder(w).Encode(response)
}

// handleUserByID handles GET/PUT/DELETE /api/users/{id}
func handleUserByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestID := ctx.Value("request_id").(string)

	// Extract user ID from path
	userID := extractUserIDFromPath(r.URL.Path)
	if userID == 0 {
		mongoLogger.LogErrorWithContext(ctx, requestID, "INVALID_USER_ID",
			"Invalid user ID in URL path", nil, map[string]interface{}{
				"path":     r.URL.Path,
				"method":   r.Method,
				"raw_path": r.URL.RawPath,
			})

		sendErrorResponse(w, ctx, requestID, 400, "Invalid user ID", nil)
		return
	}

	switch r.Method {
	case http.MethodGet:
		handleGetUser(w, r, ctx, requestID, userID)
	case http.MethodPut:
		handleUpdateUser(w, r, ctx, requestID, userID)
	case http.MethodDelete:
		handleDeleteUser(w, r, ctx, requestID, userID)
	default:
		handleMethodNotAllowed(w, r, ctx, requestID)
	}
}

// handleGetUser returns user by ID
func handleGetUser(w http.ResponseWriter, r *http.Request, ctx context.Context, requestID string, userID int) {
	user, err := getUserByID(userID)
	if err != nil {
		if err.Error() == UserNotFoundError {
			sendErrorResponse(w, ctx, requestID, 404, UserNotFoundMsg, err)
			return
		}

		mongoLogger.LogErrorWithContext(ctx, requestID, "DATABASE_ERROR",
			FailedToFetchUser, err, map[string]interface{}{
				"user_id":   userID,
				"operation": "select_user_by_id",
			})

		sendErrorResponse(w, ctx, requestID, 500, FailedToFetchUser, err)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"data":    user,
	}

	w.Header().Set(ContentTypeHeader, ContentTypeJSON)
	json.NewEncoder(w).Encode(response)
}

// handleUpdateUser updates user by ID
func handleUpdateUser(w http.ResponseWriter, r *http.Request, ctx context.Context, requestID string, userID int) {
	var userReq UserRequest

	// Parse request body
	if err := json.NewDecoder(r.Body).Decode(&userReq); err != nil {
		mongoLogger.LogErrorWithContext(ctx, requestID, "JSON_PARSE_ERROR",
			"Failed to parse request body", err, map[string]interface{}{
				"content_type": r.Header.Get(ContentTypeHeader),
				"body_size":    r.ContentLength,
			})

		sendErrorResponse(w, ctx, requestID, 400, "Invalid JSON format", err)
		return
	}

	// Get old user data for audit
	oldUser, err := getUserByID(userID)
	if err != nil {
		if err.Error() == UserNotFoundError {
			sendErrorResponse(w, ctx, requestID, 404, UserNotFoundMsg, err)
			return
		}

		mongoLogger.LogErrorWithContext(ctx, requestID, "DATABASE_ERROR",
			"Failed to fetch user for update", err, map[string]interface{}{
				"user_id":   userID,
				"operation": "select_user_by_id",
			})

		sendErrorResponse(w, ctx, requestID, 500, FailedToFetchUser, err)
		return
	}

	// Simulate user update
	updatedUser, err := updateUserInDatabase(userID, userReq)
	if err != nil {
		mongoLogger.LogErrorWithContext(ctx, requestID, "DATABASE_ERROR",
			"Failed to update user in database", err, map[string]interface{}{
				"operation": "update_user",
				"user_id":   userID,
				"email":     userReq.Email,
			})

		sendErrorResponse(w, ctx, requestID, 500, "Failed to update user", err)
		return
	}

	// Log audit trail for user update
	mongoLogger.LogAuditAction(ctx,
		getActorID(r), "UPDATE_USER", "user", oldUser, updatedUser)

	response := map[string]interface{}{
		"success": true,
		"data":    updatedUser,
		"message": "User updated successfully",
	}

	w.Header().Set(ContentTypeHeader, ContentTypeJSON)
	json.NewEncoder(w).Encode(response)
}

// handleDeleteUser deletes user by ID
func handleDeleteUser(w http.ResponseWriter, r *http.Request, ctx context.Context, requestID string, userID int) {
	// Get user data for audit before deletion
	user, err := getUserByID(userID)
	if err != nil {
		if err.Error() == UserNotFoundError {
			sendErrorResponse(w, ctx, requestID, 404, UserNotFoundMsg, err)
			return
		}

		mongoLogger.LogErrorWithContext(ctx, requestID, "DATABASE_ERROR",
			"Failed to fetch user for deletion", err, map[string]interface{}{
				"user_id":   userID,
				"operation": "select_user_by_id",
			})

		sendErrorResponse(w, ctx, requestID, 500, FailedToFetchUser, err)
		return
	}

	// Simulate user deletion
	err = deleteUserInDatabase(userID)
	if err != nil {
		mongoLogger.LogErrorWithContext(ctx, requestID, "DATABASE_ERROR",
			"Failed to delete user from database", err, map[string]interface{}{
				"operation": "delete_user",
				"user_id":   userID,
			})

		sendErrorResponse(w, ctx, requestID, 500, "Failed to delete user", err)
		return
	}

	// Log audit trail for user deletion
	mongoLogger.LogAuditAction(ctx,
		getActorID(r), "DELETE_USER", "user", user, nil)

	response := map[string]interface{}{
		"success": true,
		"message": "User deleted successfully",
	}

	w.Header().Set(ContentTypeHeader, ContentTypeJSON)
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// handleHealth returns health status
func handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestID := ctx.Value("request_id").(string)

	// Check logger health
	if err := mongoLogger.HealthCheck(ctx); err != nil {
		mongoLogger.LogErrorWithContext(ctx, requestID, "HEALTH_CHECK_FAILED",
			"Logger health check failed", err, map[string]interface{}{
				"component": "mongo_logger",
				"endpoint":  "/health",
			})

		sendErrorResponse(w, ctx, requestID, 503, "Service unhealthy", err)
		return
	}

	response := map[string]interface{}{
		"success":   true,
		"status":    "healthy",
		"timestamp": time.Now().UTC(),
		"version":   "1.0.0",
	}

	w.Header().Set(ContentTypeHeader, ContentTypeJSON)
	json.NewEncoder(w).Encode(response)
}

// Helper functions

func sendErrorResponse(w http.ResponseWriter, ctx context.Context, requestID string, statusCode int, message string, err error) {
	response := map[string]interface{}{
		"success":    false,
		"error":      message,
		"request_id": requestID,
	}

	if err != nil {
		response["details"] = err.Error()
	}

	w.Header().Set(ContentTypeHeader, ContentTypeJSON)
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}

func handleMethodNotAllowed(w http.ResponseWriter, r *http.Request, ctx context.Context, requestID string) {
	mongoLogger.LogErrorWithContext(ctx, requestID, "METHOD_NOT_ALLOWED",
		"HTTP method not allowed", nil, map[string]interface{}{
			"method": r.Method,
			"path":   r.URL.Path,
		})

	sendErrorResponse(w, ctx, requestID, 405, "Method not allowed", nil)
}

func extractHeaders(r *http.Request) map[string]string {
	headers := make(map[string]string)
	for key, values := range r.Header {
		if len(values) > 0 {
			headers[key] = values[0]
		}
	}
	return headers
}

func readRequestBody(r *http.Request) interface{} {
	if r.Body == nil || r.ContentLength == 0 {
		return nil
	}

	// In real implementation, you would read and restore the body
	// This is a simplified version
	return map[string]interface{}{
		"content_type":   r.Header.Get(ContentTypeHeader),
		"content_length": r.ContentLength,
	}
}

func getClientIP(r *http.Request) string {
	ip := r.Header.Get("X-Forwarded-For")
	if ip == "" {
		ip = r.Header.Get("X-Real-IP")
	}
	if ip == "" {
		ip = r.RemoteAddr
	}
	return ip
}

func getActorID(r *http.Request) string {
	if userID := r.Header.Get("X-User-ID"); userID != "" {
		return userID
	}
	return "system"
}

func extractUserIDFromPath(path string) int {
	// Simple extraction: /api/users/123 -> 123
	// In real implementation, use proper routing
	if len(path) > 11 { // len("/api/users/") = 11
		idStr := path[11:]
		if id, err := strconv.Atoi(idStr); err == nil {
			return id
		}
	}
	return 0
}

// Simulated database functions (replace with actual database logic)

func validateUserRequest(req UserRequest) error {
	if req.Email == "" {
		return fmt.Errorf("email is required")
	}
	if req.FirstName == "" {
		return fmt.Errorf("first_name is required")
	}
	if req.Password == "" {
		return fmt.Errorf("password is required")
	}
	return nil
}

func createUserInDatabase(req UserRequest) (*User, error) {
	// Simulate database operation
	time.Sleep(50 * time.Millisecond)

	user := &User{
		ID:        int(time.Now().UnixNano() % 100000),
		Email:     req.Email,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Status:    "active",
		CreatedAt: time.Now(),
	}

	return user, nil
}

func getUsersFromDatabase(page, limit int) ([]User, int, error) {
	// Simulate database query
	time.Sleep(30 * time.Millisecond)

	users := []User{
		{ID: 1, Email: "john@example.com", FirstName: "John", LastName: "Doe", Status: "active", CreatedAt: time.Now()},
		{ID: 2, Email: "jane@example.com", FirstName: "Jane", LastName: "Smith", Status: "active", CreatedAt: time.Now()},
	}

	return users, 25, nil // 25 total users
}

func getUserByID(userID int) (*User, error) {
	// Simulate database query
	time.Sleep(20 * time.Millisecond)

	if userID == 999 {
		return nil, fmt.Errorf(UserNotFoundError)
	}

	return &User{
		ID:        userID,
		Email:     "user@example.com",
		FirstName: "User",
		LastName:  "Name",
		Status:    "active",
		CreatedAt: time.Now(),
	}, nil
}

func updateUserInDatabase(userID int, req UserRequest) (*User, error) {
	// Simulate database update
	time.Sleep(40 * time.Millisecond)

	if userID == 999 {
		return nil, fmt.Errorf(UserNotFoundError)
	}

	return &User{
		ID:        userID,
		Email:     req.Email,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Status:    "active",
		CreatedAt: time.Now().Add(-24 * time.Hour), // Simulated existing user
	}, nil
}

func deleteUserInDatabase(userID int) error {
	// Simulate database deletion
	time.Sleep(20 * time.Millisecond)

	if userID == 999 {
		return fmt.Errorf(UserNotFoundError)
	}

	// Successful deletion
	return nil
}

// responseWriter wraps http.ResponseWriter to capture response data
type responseWriter struct {
	http.ResponseWriter
	statusCode int
	body       []byte
}

func (rw *responseWriter) WriteHeader(statusCode int) {
	rw.statusCode = statusCode
	rw.ResponseWriter.WriteHeader(statusCode)
}

func (rw *responseWriter) Write(data []byte) (int, error) {
	rw.body = append(rw.body, data...)
	return rw.ResponseWriter.Write(data)
}
