# 📚 MongoDB Log Module - Complete Usage Guide

## 🚀 Quick Start

### 1. Setup Environment
```bash
# Clone or setup project
cd mongo-log-module

# Copy environment template
cp .env.example .env

# Edit configuration
nano .env
```

### 2. Basic Configuration (.env)
```bash
# MongoDB Configuration
MONGO_URI=mongodb://username:password@host:port/?authSource=admin
MONGO_DATABASE=logs-2025-10
MONGO_COLLECTION=logs
MONGO_CONNECT_TIMEOUT=10
MONGO_MAX_POOL_SIZE=100
MONGO_MIN_POOL_SIZE=5

# Logger Configuration
SERVICE_NAME=my-awesome-service
SERVICE_VERSION=1.2.3
ENVIRONMENT=production
ENABLE_CONSOLE=false
LOG_LEVEL=INFO
BUFFER_SIZE=1000
FLUSH_INTERVAL=5
RETRY_ATTEMPTS=3
RETRY_DELAY=1
```

### 3. Basic Implementation
```go
package main

import (
    "context"
    "log"
    
    "github.com/hantulautt/mongo-log/config"
    "github.com/hantulautt/mongo-log/logger"
    "github.com/hantulautt/mongo-log/models"
)

func main() {
    // Load configuration from .env
    cfg, err := config.LoadConfig()
    if err != nil {
        log.Fatal("Failed to load config:", err)
    }
    
    // Validate configuration
    if err := cfg.ValidateConfig(); err != nil {
        log.Fatal("Invalid config:", err)
    }
    
    // Initialize logger
    mongoLogger, err := logger.NewMongoLogger(cfg)
    if err != nil {
        log.Fatal("Failed to create logger:", err)
    }
    defer mongoLogger.Close()
    
    // Set context information
    mongoLogger.SetTraceID("trace-12345")
    mongoLogger.SetUserID("user-67890")
    mongoLogger.SetIPAddress("192.168.1.100")
    
    ctx := context.Background()
    
    // Log HTTP request
    err = mongoLogger.LogRequestWithID(ctx, "req-001", models.POST, 
        "https://api.example.com/users", "/users", headers, requestBody)
}
```

## 📝 Logging Types & Payloads

### 1. 📥 HTTP Request Logging

#### **Function Signature:**
```go
LogRequestWithID(ctx context.Context, requestID string, method models.HTTPMethod, 
    url, path string, headers map[string]string, body interface{}) error
```

#### **Example Usage:**
```go
// Prepare request data
requestID := "req-2025-10-17-001"
headers := map[string]string{
    "Content-Type":    "application/json",
    "Authorization":   "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "User-Agent":      "MyApp/1.0",
    "X-Forwarded-For": "203.0.113.195",
    "X-API-Key":       "sk-1234567890abcdef",
    "Accept":          "application/json",
    "Cache-Control":   "no-cache",
}

requestBody := map[string]interface{}{
    "user_id":    12345,
    "email":      "john.doe@example.com",
    "password":   "secretPassword123",
    "first_name": "John",
    "last_name":  "Doe",
    "profile": map[string]interface{}{
        "age":      30,
        "country":  "Indonesia",
        "city":     "Jakarta",
        "timezone": "Asia/Jakarta",
        "preferences": map[string]interface{}{
            "language":     "id",
            "theme":        "dark",
            "notifications": true,
            "api_key":      "user-secret-key-789",
        },
    },
    "metadata": map[string]interface{}{
        "source":         "web",
        "campaign_id":    "camp-2025-001",
        "referrer":       "https://google.com/search?q=example",
        "utm_source":     "google",
        "utm_medium":     "cpc",
        "utm_campaign":   "user-acquisition",
        "device_info": map[string]string{
            "platform": "web",
            "browser":  "Chrome",
            "version":  "118.0.0.0",
            "os":       "Windows 10",
        },
    },
}

// Log the request
err := mongoLogger.LogRequestWithID(ctx, requestID, models.POST, 
    "https://api.example.com/v1/users", "/v1/users", headers, requestBody)
```

#### **Generated Payload (Stored in MongoDB):**
```json
{
  "_id": "ObjectId('...')",
  "timestamp": "2025-10-17T14:30:00.123Z",
  "level": "INFO",
  "service_name": "my-awesome-service",
  "version": "1.2.3",
  "environment": "production",
  "trace_id": "req-2025-10-17-001-1760686400123456789",
  "session_id": "session-1760686400000000000",
  "user_id": "user-67890",
  "ip_address": "192.168.1.100",
  "user_agent": "MyApp/1.0",
  "type": "request",
  "method": "POST",
  "url": "https://api.example.com/v1/users",
  "path": "/v1/users",
  "headers": {
    "Content-Type": "application/json",
    "Authorization": "[REDACTED]",
    "User-Agent": "MyApp/1.0",
    "X-Forwarded-For": "203.0.113.195",
    "X-API-Key": "[REDACTED]",
    "Accept": "application/json",
    "Cache-Control": "no-cache"
  },
  "body": {
    "user_id": 12345,
    "email": "john.doe@example.com",
    "password": "[REDACTED]",
    "first_name": "John",
    "last_name": "Doe",
    "profile": {
      "age": 30,
      "country": "Indonesia",
      "city": "Jakarta",
      "timezone": "Asia/Jakarta",
      "preferences": {
        "language": "id",
        "theme": "dark",
        "notifications": true,
        "api_key": "[REDACTED]"
      }
    },
    "metadata": {
      "source": "web",
      "campaign_id": "camp-2025-001",
      "referrer": "https://google.com/search?q=example",
      "utm_source": "google",
      "utm_medium": "cpc",
      "utm_campaign": "user-acquisition",
      "device_info": {
        "platform": "web",
        "browser": "Chrome",
        "version": "118.0.0.0",
        "os": "Windows 10"
      }
    }
  },
  "body_size": 847,
  "content_type": "application/json"
}
```

#### **Payload Field Explanations:**

| Field | Type | Description | Auto-Generated |
|-------|------|-------------|----------------|
| `_id` | ObjectId | MongoDB document ID | ✅ Yes |
| `timestamp` | DateTime | Request timestamp | ✅ Yes |
| `level` | String | Log level (INFO/WARN/ERROR) | ✅ Yes |
| `service_name` | String | From SERVICE_NAME env var | ✅ Yes |
| `version` | String | From SERVICE_VERSION env var | ✅ Yes |
| `environment` | String | From ENVIRONMENT env var | ✅ Yes |
| `trace_id` | String | Request correlation ID | ✅ Yes (generated) |
| `session_id` | String | User session ID | 🔧 Set via `SetSessionID()` |
| `user_id` | String | User identifier | 🔧 Set via `SetUserID()` |
| `ip_address` | String | Client IP address | 🔧 Set via `SetIPAddress()` |
| `user_agent` | String | Client user agent | 🔧 From headers or `SetUserAgent()` |
| `type` | String | Log type: "request" | ✅ Yes |
| `method` | String | HTTP method (POST/GET/PUT/DELETE) | 📝 From parameter |
| `url` | String | Full request URL | 📝 From parameter |
| `path` | String | URL path only | 📝 From parameter |
| `headers` | Object | HTTP headers (sanitized) | 📝 From parameter |
| `body` | Object | Request body (sanitized) | 📝 From parameter |
| `body_size` | Number | Body size in bytes | ✅ Yes (calculated) |
| `content_type` | String | Content-Type header | ✅ Yes (extracted) |

---

### 2. 📤 HTTP Response Logging

#### **Function Signature:**
```go
LogResponseWithID(ctx context.Context, requestID string, statusCode int, 
    headers map[string]string, body interface{}, duration time.Duration) error
```

#### **Example Usage:**
```go
// Prepare response data
responseHeaders := map[string]string{
    "Content-Type":   "application/json",
    "X-Request-ID":   requestID,
    "Cache-Control":  "no-cache, no-store",
    "Set-Cookie":     "session=abc123def456; HttpOnly; Secure; SameSite=Strict",
    "X-Rate-Limit":   "1000",
    "X-RateLimit-Remaining": "999",
    "Location":       "https://api.example.com/v1/users/12345",
    "ETag":          "\"33a64df551425fcc55e4d42a148795d9f25f89d4\"",
}

responseBody := map[string]interface{}{
    "success": true,
    "data": map[string]interface{}{
        "id":         12345,
        "email":      "john.doe@example.com",
        "first_name": "John",
        "last_name":  "Doe",
        "profile": map[string]interface{}{
            "age":      30,
            "country":  "Indonesia",
            "city":     "Jakarta",
            "timezone": "Asia/Jakarta",
            "avatar_url": "https://cdn.example.com/avatars/12345.jpg",
            "verified":   true,
        },
        "created_at": "2025-10-17T14:30:00Z",
        "updated_at": "2025-10-17T14:30:00Z",
    },
    "meta": map[string]interface{}{
        "request_id":   requestID,
        "response_time": "0.245s",
        "api_version":  "v1",
        "server_id":    "web-01",
    },
}

// Processing duration (calculated from request start)
processingDuration := 245 * time.Millisecond

// Log the response
err := mongoLogger.LogResponseWithID(ctx, requestID, 201, 
    responseHeaders, responseBody, processingDuration)
```

#### **Generated Payload:**
```json
{
  "_id": "ObjectId('...')",
  "timestamp": "2025-10-17T14:30:00.368Z",
  "level": "INFO",
  "service_name": "my-awesome-service",
  "version": "1.2.3",
  "environment": "production",
  "trace_id": "req-2025-10-17-001-1760686400368901234",
  "session_id": "session-1760686400000000000",
  "user_id": "user-67890",
  "ip_address": "192.168.1.100",
  "user_agent": "MyApp/1.0",
  "type": "response",
  "request_id": "req-2025-10-17-001",
  "status_code": 201,
  "status_text": "Created",
  "headers": {
    "Content-Type": "application/json",
    "X-Request-ID": "req-2025-10-17-001",
    "Cache-Control": "no-cache, no-store",
    "Set-Cookie": "[REDACTED]",
    "X-Rate-Limit": "1000",
    "X-RateLimit-Remaining": "999",
    "Location": "https://api.example.com/v1/users/12345",
    "ETag": "\"33a64df551425fcc55e4d42a148795d9f25f89d4\""
  },
  "body": {
    "success": true,
    "data": {
      "id": 12345,
      "email": "john.doe@example.com",
      "first_name": "John",
      "last_name": "Doe",
      "profile": {
        "age": 30,
        "country": "Indonesia",
        "city": "Jakarta",
        "timezone": "Asia/Jakarta",
        "avatar_url": "https://cdn.example.com/avatars/12345.jpg",
        "verified": true
      },
      "created_at": "2025-10-17T14:30:00Z",
      "updated_at": "2025-10-17T14:30:00Z"
    },
    "meta": {
      "request_id": "req-2025-10-17-001",
      "response_time": "0.245s",
      "api_version": "v1",
      "server_id": "web-01"
    }
  },
  "body_size": 523,
  "content_type": "application/json",
  "duration": 245000000,
  "duration_ms": 245
}
```

#### **Response Payload Field Explanations:**

| Field | Type | Description | Auto-Generated |
|-------|------|-------------|----------------|
| `request_id` | String | Correlation with request log | 📝 From parameter |
| `status_code` | Number | HTTP status code (200, 201, 404, 500, etc.) | 📝 From parameter |
| `status_text` | String | HTTP status text ("OK", "Created", "Not Found") | ✅ Yes (auto-resolved) |
| `duration` | Number | Processing time in nanoseconds | 📝 From parameter |
| `duration_ms` | Number | Processing time in milliseconds | ✅ Yes (calculated) |

---

### 3. 🚨 Error Logging

#### **Function Signature:**
```go
LogErrorWithContext(ctx context.Context, requestID, errorCode, message string, 
    err error, context map[string]interface{}) error
```

#### **Example Usage:**
```go
// Prepare error context
errorContext := map[string]interface{}{
    "user_id":        "user-67890",
    "action":         "create_user",
    "input_data": map[string]interface{}{
        "email":      "john.doe@example.com",
        "first_name": "John",
        "last_name":  "Doe",
    },
    "database": map[string]interface{}{
        "name":       "users_db",
        "collection": "users",
        "operation":  "insertOne",
        "query_time": "1.250s",
        "retry_count": 3,
    },
    "system_info": map[string]interface{}{
        "server_id":    "web-01",
        "memory_usage": "85%",
        "cpu_usage":    "67%",
        "disk_space":   "12GB available",
    },
    "client_info": map[string]interface{}{
        "ip_address": "203.0.113.195",
        "user_agent": "MyApp/1.0",
        "session_id": "session-1760686400000000000",
    },
    "additional_data": map[string]interface{}{
        "correlation_id": "corr-789-xyz",
        "transaction_id": "txn-456-abc",
        "previous_errors": []string{
            "Connection timeout at 14:29:45",
            "Connection timeout at 14:29:50",
            "Connection timeout at 14:29:55",
        },
    },
}

// Create error
originalError := fmt.Errorf("database connection failed: timeout after 30 seconds, connection pool exhausted (active: 100, idle: 0)")

// Log the error
err := mongoLogger.LogErrorWithContext(ctx, requestID, "DB_CONNECTION_TIMEOUT", 
    "Failed to establish database connection during user creation", 
    originalError, errorContext)
```

#### **Generated Payload:**
```json
{
  "_id": "ObjectId('...')",
  "timestamp": "2025-10-17T14:30:00.500Z",
  "level": "ERROR",
  "service_name": "my-awesome-service",
  "version": "1.2.3",
  "environment": "production",
  "trace_id": "req-2025-10-17-001-1760686400500123456",
  "session_id": "session-1760686400000000000",
  "user_id": "user-67890",
  "ip_address": "192.168.1.100",
  "user_agent": "MyApp/1.0",
  "type": "error",
  "request_id": "req-2025-10-17-001",
  "error_code": "DB_CONNECTION_TIMEOUT",
  "error_type": "*errors.errorString",
  "message": "Failed to establish database connection during user creation",
  "details": "database connection failed: timeout after 30 seconds, connection pool exhausted (active: 100, idle: 0)",
  "stack_trace": "main.createUser:123\nmain.handleUserCreation:45\nmain.main:20\nruntime.main:255\nruntime.goexit:1614",
  "function": "main.createUser",
  "file": "/app/handlers/user.go",
  "line": 123,
  "context": {
    "user_id": "user-67890",
    "action": "create_user",
    "input_data": {
      "email": "john.doe@example.com",
      "first_name": "John",
      "last_name": "Doe"
    },
    "database": {
      "name": "users_db",
      "collection": "users",
      "operation": "insertOne",
      "query_time": "1.250s",
      "retry_count": 3
    },
    "system_info": {
      "server_id": "web-01",
      "memory_usage": "85%",
      "cpu_usage": "67%",
      "disk_space": "12GB available"
    },
    "client_info": {
      "ip_address": "203.0.113.195",
      "user_agent": "MyApp/1.0",
      "session_id": "session-1760686400000000000"
    },
    "additional_data": {
      "correlation_id": "corr-789-xyz",
      "transaction_id": "txn-456-abc",
      "previous_errors": [
        "Connection timeout at 14:29:45",
        "Connection timeout at 14:29:50",
        "Connection timeout at 14:29:55"
      ]
    }
  },
  "recoverable": true
}
```

#### **Error Payload Field Explanations:**

| Field | Type | Description | Auto-Generated |
|-------|------|-------------|----------------|
| `error_code` | String | Application-specific error code | 📝 From parameter |
| `error_type` | String | Go error type (e.g., "*errors.errorString") | ✅ Yes (from error) |
| `message` | String | Human-readable error description | 📝 From parameter |
| `details` | String | Technical error details from original error | ✅ Yes (from error) |
| `stack_trace` | String | Function call stack trace | ✅ Yes (auto-captured) |
| `function` | String | Function name where error occurred | ✅ Yes (auto-captured) |
| `file` | String | Source file path | ✅ Yes (auto-captured) |
| `line` | Number | Line number in source file | ✅ Yes (auto-captured) |
| `context` | Object | Additional error context | 📝 From parameter |
| `recoverable` | Boolean | Whether error is recoverable | ✅ Yes (default: true) |

---

### 4. ⚡ Performance Logging

#### **Function Signature:**
```go
LogPerformanceWithMetrics(ctx context.Context, requestID, operation string, 
    duration time.Duration, metrics map[string]interface{}) error
```

#### **Example Usage:**
```go
// Measure operation performance
operationStart := time.Now()

// ... perform operations ...

operationDuration := time.Since(operationStart)

// Prepare performance metrics
performanceMetrics := map[string]interface{}{
    // Database metrics
    "database": map[string]interface{}{
        "query_count":       5,
        "total_query_time":  "123ms",
        "slowest_query":     "45ms",
        "fastest_query":     "2ms",
        "connection_time":   "15ms",
        "connection_pool": map[string]interface{}{
            "active":    25,
            "idle":      75,
            "max_size":  100,
            "wait_time": "0ms",
        },
    },
    
    // Cache metrics
    "cache": map[string]interface{}{
        "hits":           15,
        "misses":         3,
        "hit_ratio":      0.83,
        "total_requests": 18,
        "avg_lookup_time": "1.2ms",
        "evictions":      0,
        "memory_usage":   "45MB",
    },
    
    // System metrics
    "system": map[string]interface{}{
        "memory_usage_mb":    256.5,
        "memory_peak_mb":     278.2,
        "cpu_usage_percent":  23.7,
        "goroutines":         45,
        "gc_cycles":          3,
        "gc_time_ms":         12,
        "heap_size_mb":       123.4,
    },
    
    // Business metrics
    "business": map[string]interface{}{
        "records_processed":  1,
        "records_created":    1,
        "records_updated":    0,
        "records_deleted":    0,
        "validation_time_ms": 8,
        "transformation_time_ms": 5,
    },
    
    // External services
    "external_services": map[string]interface{}{
        "email_service": map[string]interface{}{
            "calls":         1,
            "success_rate":  1.0,
            "avg_response":  "234ms",
            "timeout_count": 0,
        },
        "payment_service": map[string]interface{}{
            "calls":         0,
            "success_rate":  0.0,
            "avg_response":  "0ms",
            "timeout_count": 0,
        },
        "notification_service": map[string]interface{}{
            "calls":         1,
            "success_rate":  1.0,
            "avg_response":  "89ms",
            "timeout_count": 0,
        },
    },
    
    // Network metrics
    "network": map[string]interface{}{
        "bytes_sent":     1024,
        "bytes_received": 2048,
        "requests_out":   3,
        "responses_in":   3,
        "avg_latency_ms": 45,
    },
}

// Log performance
err := mongoLogger.LogPerformanceWithMetrics(ctx, requestID, "user_creation_complete", 
    operationDuration, performanceMetrics)
```

#### **Generated Payload:**
```json
{
  "_id": "ObjectId('...')",
  "timestamp": "2025-10-17T14:30:00.650Z",
  "level": "INFO",
  "service_name": "my-awesome-service",
  "version": "1.2.3",
  "environment": "production",
  "trace_id": "req-2025-10-17-001-1760686400650789012",
  "session_id": "session-1760686400000000000",
  "user_id": "user-67890",
  "ip_address": "192.168.1.100",
  "user_agent": "MyApp/1.0",
  "type": "performance",
  "request_id": "req-2025-10-17-001",
  "operation": "user_creation_complete",
  "duration": 387000000,
  "duration_ms": 387,
  "metrics": {
    "database": {
      "query_count": 5,
      "total_query_time": "123ms",
      "slowest_query": "45ms",
      "fastest_query": "2ms",
      "connection_time": "15ms",
      "connection_pool": {
        "active": 25,
        "idle": 75,
        "max_size": 100,
        "wait_time": "0ms"
      }
    },
    "cache": {
      "hits": 15,
      "misses": 3,
      "hit_ratio": 0.83,
      "total_requests": 18,
      "avg_lookup_time": "1.2ms",
      "evictions": 0,
      "memory_usage": "45MB"
    },
    "system": {
      "memory_usage_mb": 256.5,
      "memory_peak_mb": 278.2,
      "cpu_usage_percent": 23.7,
      "goroutines": 45,
      "gc_cycles": 3,
      "gc_time_ms": 12,
      "heap_size_mb": 123.4
    },
    "business": {
      "records_processed": 1,
      "records_created": 1,
      "records_updated": 0,
      "records_deleted": 0,
      "validation_time_ms": 8,
      "transformation_time_ms": 5
    },
    "external_services": {
      "email_service": {
        "calls": 1,
        "success_rate": 1.0,
        "avg_response": "234ms",
        "timeout_count": 0
      },
      "payment_service": {
        "calls": 0,
        "success_rate": 0.0,
        "avg_response": "0ms",
        "timeout_count": 0
      },
      "notification_service": {
        "calls": 1,
        "success_rate": 1.0,
        "avg_response": "89ms",
        "timeout_count": 0
      }
    },
    "network": {
      "bytes_sent": 1024,
      "bytes_received": 2048,
      "requests_out": 3,
      "responses_in": 3,
      "avg_latency_ms": 45
    }
  }
}
```

#### **Performance Payload Field Explanations:**

| Field | Type | Description | Auto-Generated |
|-------|------|-------------|----------------|
| `operation` | String | Name of operation being measured | 📝 From parameter |
| `duration` | Number | Total operation time in nanoseconds | 📝 From parameter |
| `duration_ms` | Number | Total operation time in milliseconds | ✅ Yes (calculated) |
| `metrics` | Object | Custom performance metrics | 📝 From parameter |

---

### 5. 📋 Audit Logging

#### **Function Signature:**
```go
LogAuditAction(ctx context.Context, userID, action, resource string, 
    oldValue, newValue interface{}) error
```

#### **Example Usage:**
```go
// Original user data (before change)
oldUserData := map[string]interface{}{
    "id":         12345,
    "email":      "john.old@example.com",
    "first_name": "John",
    "last_name":  "Doe",
    "status":     "inactive",
    "role":       "user",
    "profile": map[string]interface{}{
        "age":      29,
        "country":  "Indonesia",
        "city":     "Bandung",
        "timezone": "Asia/Jakarta",
        "phone":    "+62812345678",
        "verified": false,
        "avatar_url": "https://cdn.example.com/avatars/default.jpg",
        "preferences": map[string]interface{}{
            "language":     "id",
            "theme":        "light",
            "notifications": false,
            "privacy": map[string]interface{}{
                "profile_public": false,
                "show_email":     false,
                "show_phone":     false,
            },
        },
    },
    "metadata": map[string]interface{}{
        "created_at":     "2024-10-01T10:00:00Z",
        "updated_at":     "2024-10-01T10:00:00Z",
        "last_login":     "2024-10-15T14:30:00Z",
        "login_count":    45,
        "account_source": "direct_signup",
    },
}

// Updated user data (after change)
newUserData := map[string]interface{}{
    "id":         12345,
    "email":      "john.doe@example.com", // Changed
    "first_name": "John",
    "last_name":  "Doe",
    "status":     "active", // Changed
    "role":       "premium_user", // Changed
    "profile": map[string]interface{}{
        "age":      30, // Changed
        "country":  "Indonesia",
        "city":     "Jakarta", // Changed
        "timezone": "Asia/Jakarta",
        "phone":    "+62812345678",
        "verified": true, // Changed
        "avatar_url": "https://cdn.example.com/avatars/12345.jpg", // Changed
        "preferences": map[string]interface{}{
            "language":     "en", // Changed
            "theme":        "dark", // Changed
            "notifications": true, // Changed
            "privacy": map[string]interface{}{
                "profile_public": true, // Changed
                "show_email":     true, // Changed
                "show_phone":     false,
            },
        },
    },
    "metadata": map[string]interface{}{
        "created_at":     "2024-10-01T10:00:00Z",
        "updated_at":     "2025-10-17T14:30:00Z", // Changed
        "last_login":     "2025-10-17T14:25:00Z", // Changed
        "login_count":    46, // Changed
        "account_source": "direct_signup",
        "premium_since":  "2025-10-17T14:30:00Z", // New field
    },
}

// Log audit action
err := mongoLogger.LogAuditAction(ctx, "admin-user-789", "UPDATE_USER_PROFILE", 
    "user", oldUserData, newUserData)
```

#### **Generated Payload:**
```json
{
  "_id": "ObjectId('...')",
  "timestamp": "2025-10-17T14:30:00.800Z",
  "level": "INFO",
  "service_name": "my-awesome-service",
  "version": "1.2.3",
  "environment": "production",
  "trace_id": "trace-1760686400000000000",
  "session_id": "session-1760686400000000000",
  "user_id": "admin-user-789",
  "ip_address": "192.168.1.100",
  "user_agent": "MyApp/1.0",
  "type": "audit",
  "action": "UPDATE_USER_PROFILE",
  "resource": "user",
  "old_value": {
    "id": 12345,
    "email": "john.old@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "status": "inactive",
    "role": "user",
    "profile": {
      "age": 29,
      "country": "Indonesia",
      "city": "Bandung",
      "timezone": "Asia/Jakarta",
      "phone": "+62812345678",
      "verified": false,
      "avatar_url": "https://cdn.example.com/avatars/default.jpg",
      "preferences": {
        "language": "id",
        "theme": "light",
        "notifications": false,
        "privacy": {
          "profile_public": false,
          "show_email": false,
          "show_phone": false
        }
      }
    },
    "metadata": {
      "created_at": "2024-10-01T10:00:00Z",
      "updated_at": "2024-10-01T10:00:00Z",
      "last_login": "2024-10-15T14:30:00Z",
      "login_count": 45,
      "account_source": "direct_signup"
    }
  },
  "new_value": {
    "id": 12345,
    "email": "john.doe@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "status": "active",
    "role": "premium_user",
    "profile": {
      "age": 30,
      "country": "Indonesia",
      "city": "Jakarta",
      "timezone": "Asia/Jakarta",
      "phone": "+62812345678",
      "verified": true,
      "avatar_url": "https://cdn.example.com/avatars/12345.jpg",
      "preferences": {
        "language": "en",
        "theme": "dark",
        "notifications": true,
        "privacy": {
          "profile_public": true,
          "show_email": true,
          "show_phone": false
        }
      }
    },
    "metadata": {
      "created_at": "2024-10-01T10:00:00Z",
      "updated_at": "2025-10-17T14:30:00Z",
      "last_login": "2025-10-17T14:25:00Z",
      "login_count": 46,
      "account_source": "direct_signup",
      "premium_since": "2025-10-17T14:30:00Z"
    }
  },
  "result": "success"
}
```

#### **Audit Payload Field Explanations:**

| Field | Type | Description | Auto-Generated |
|-------|------|-------------|----------------|
| `action` | String | Action performed (CREATE/UPDATE/DELETE) | 📝 From parameter |
| `resource` | String | Resource type (user/product/order) | 📝 From parameter |
| `old_value` | Object | Data before change | 📝 From parameter |
| `new_value` | Object | Data after change | 📝 From parameter |
| `result` | String | Action result (success/failure/partial) | ✅ Yes (default: "success") |

---

## 🔧 Advanced Usage

### Context Setting
```go
// Set once at request start
mongoLogger.SetTraceID("trace-2025-10-17-001")
mongoLogger.SetSessionID("session-user-67890")
mongoLogger.SetUserID("user-67890")
mongoLogger.SetIPAddress("203.0.113.195")
mongoLogger.SetUserAgent("MyApp/1.0")

// All subsequent logs will include this context
```

### Direct Model Usage
```go
// For more control, use direct model creation
errorLog := &models.ErrorLog{
    RequestID:   "req-2025-10-17-001",
    ErrorCode:   "CUSTOM_ERROR_001",
    ErrorType:   "BusinessLogicError",
    Message:     "Custom business logic validation failed",
    Details:     "User age must be between 18 and 100",
    Recoverable: true,
    HTTPMethod:  models.POST,
    HTTPPath:    "/v1/users",
    StatusCode:  400,
    Context: map[string]interface{}{
        "field":           "age",
        "provided_value":  15,
        "expected_range":  "18-100",
        "validation_rule": "age_range_check",
    },
}

err := mongoLogger.LogError(ctx, errorLog)
```

### Health Check & Monitoring
```go
// Health check
if err := mongoLogger.HealthCheck(ctx); err != nil {
    log.Printf("Logger health check failed: %v", err)
}

// Configuration validation
if err := cfg.ValidateConfig(); err != nil {
    log.Printf("Configuration invalid: %v", err)
}

// Print current configuration
cfg.PrintConfig()
```

## 🔍 Querying Logs

### MongoDB Queries
```javascript
// Find logs by service
db.logs.find({"service_name": "my-awesome-service"})

// Find logs by trace ID
db.logs.find({"trace_id": "req-2025-10-17-001-1760686400123456789"})

// Find error logs
db.logs.find({"type": "error", "level": "ERROR"})

// Find logs in time range
db.logs.find({
  "timestamp": {
    "$gte": ISODate("2025-10-17T14:00:00Z"),
    "$lte": ISODate("2025-10-17T15:00:00Z")
  }
})

// Find slow requests (performance)
db.logs.find({
  "type": "performance",
  "duration_ms": {"$gt": 1000}
})

// Aggregate by error codes
db.logs.aggregate([
  {"$match": {"type": "error"}},
  {"$group": {"_id": "$error_code", "count": {"$sum": 1}}},
  {"$sort": {"count": -1}}
])
```

## 🛡️ Security Features

### Automatic Data Sanitization
The logger automatically redacts sensitive data:

**Headers:**
- `Authorization` → `[REDACTED]`
- `Cookie` → `[REDACTED]`
- `Set-Cookie` → `[REDACTED]`
- `X-API-Key` → `[REDACTED]`
- `X-Auth-Token` → `[REDACTED]`

**Body Fields:**
- `password` → `[REDACTED]`
- `secret` → `[REDACTED]`
- `token` → `[REDACTED]`
- `api_key` → `[REDACTED]`
- `credit_card` → `[REDACTED]`
- `ssn` → `[REDACTED]`

### Configuration Display
```go
cfg.PrintConfig() // Automatically masks sensitive data in URI
```

## 📊 Best Practices

### 1. Request Correlation
```go
// Always use consistent request IDs
requestID := fmt.Sprintf("req-%s-%d", time.Now().Format("2006-01-02"), time.Now().UnixNano())

// Log request → response → error with same ID
mongoLogger.LogRequestWithID(ctx, requestID, ...)
mongoLogger.LogResponseWithID(ctx, requestID, ...)
mongoLogger.LogErrorWithContext(ctx, requestID, ...)
```

### 2. Rich Context
```go
// Include relevant business context
errorContext := map[string]interface{}{
    "business_operation": "user_registration",
    "step":              "email_verification",
    "user_segment":      "premium",
    "feature_flags":     []string{"new_ui", "enhanced_security"},
}
```

### 3. Performance Tracking
```go
// Track operation phases
start := time.Now()

// Phase 1: Validation
validationStart := time.Now()
// ... validation logic ...
validationDuration := time.Since(validationStart)

// Phase 2: Database
dbStart := time.Now()
// ... database operations ...
dbDuration := time.Since(dbStart)

// Log with detailed metrics
metrics := map[string]interface{}{
    "validation_time_ms": validationDuration.Milliseconds(),
    "database_time_ms":   dbDuration.Milliseconds(),
    "total_time_ms":      time.Since(start).Milliseconds(),
}
```

This comprehensive guide provides everything needed to effectively use the MongoDB Log Module with detailed payload examples and explanations. The module handles data sanitization, correlation, and structured logging automatically while providing flexibility for custom use cases.