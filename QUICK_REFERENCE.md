# 🚀 Quick Reference Card

## 📋 Installation & Setup
```bash
go get github.com/hantulautt/mongo-log
cp .env.example .env   # Edit with your credentials
```

## ⚙️ Essential Configuration (.env)
```bash
MONGO_URI=mongodb://admin:password@host:27017/?authSource=admin
MONGO_DATABASE=logs-2025-10
SERVICE_NAME=my-service
ENVIRONMENT=production
```

## 🔧 Basic Initialization
```go
import (
    "github.com/hantulautt/mongo-log/config"
    "github.com/hantulautt/mongo-log/logger"
    "github.com/hantulautt/mongo-log/models"
)

// Load & Initialize
cfg, _ := config.LoadConfig()
mongoLogger, _ := logger.NewMongoLogger(cfg)
defer mongoLogger.Close()

// Set Context (once per request)
mongoLogger.SetUserID("user-123")
mongoLogger.SetIPAddress("192.168.1.100")
mongoLogger.SetSessionID("session-456")
```

## 📝 Logging Functions

### 1. 📥 HTTP Request
```go
mongoLogger.LogRequestWithID(ctx, requestID, models.POST, 
    "https://api.example.com/users", "/users", headers, body)
```

### 2. 📤 HTTP Response  
```go
mongoLogger.LogResponseWithID(ctx, requestID, statusCode, 
    headers, body, duration)
```

### 3. 🚨 Error Logging
```go
mongoLogger.LogErrorWithContext(ctx, requestID, "ERROR_CODE", 
    "Error message", originalError, contextData)
```

### 4. ⚡ Performance Metrics
```go
mongoLogger.LogPerformanceWithMetrics(ctx, requestID, "operation_name", 
    duration, metricsMap)
```

### 5. 📋 Audit Trail
```go
mongoLogger.LogAuditAction(ctx, userID, "UPDATE_USER", 
    "user", oldValue, newValue)
```

## 🛡️ Auto-Sanitized Fields

**Headers:** `Authorization`, `Cookie`, `X-API-Key`, `X-Auth-Token`  
**Body:** `password`, `secret`, `token`, `api_key`, `credit_card`, `ssn`

```json
{
  "password": "[REDACTED]",
  "Authorization": "[REDACTED]"
}
```

## 📅 Database Format
- **Pattern:** `logs-YYYY-MM`
- **Examples:** `logs-2025-10`, `logs-2025-11`
- **Collection:** `logs` (default)

## 🔍 Common MongoDB Queries

```javascript
// Find by request ID
db.logs.find({"trace_id": "req-2025-10-17-001"})

// Error logs only
db.logs.find({"type": "error"})

// Slow performance (>1s)
db.logs.find({"type": "performance", "duration_ms": {"$gt": 1000}})

// Today's logs
db.logs.find({
  "timestamp": {
    "$gte": ISODate("2025-10-17T00:00:00Z"),
    "$lt": ISODate("2025-10-18T00:00:00Z")
  }
})
```

## 🏗️ Complete Example
```go
func handleUserCreation(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    requestID := generateRequestID()
    
    // 1. Log incoming request
    headers := extractHeaders(r)
    body := readRequestBody(r)
    mongoLogger.LogRequestWithID(ctx, requestID, models.POST, 
        r.URL.String(), r.URL.Path, headers, body)
    
    start := time.Now()
    
    // 2. Process request
    user, err := createUser(body)
    if err != nil {
        // 3. Log error
        mongoLogger.LogErrorWithContext(ctx, requestID, "USER_CREATE_FAILED", 
            "Failed to create user", err, map[string]interface{}{
                "input": body,
                "step": "database_insert",
            })
        
        http.Error(w, "Internal Error", 500)
        return
    }
    
    duration := time.Since(start)
    
    // 4. Log response
    response := map[string]interface{}{"user_id": user.ID, "success": true}
    mongoLogger.LogResponseWithID(ctx, requestID, 201, 
        map[string]string{"Content-Type": "application/json"}, 
        response, duration)
    
    // 5. Log performance
    metrics := map[string]interface{}{
        "database_queries": 3,
        "validation_time_ms": 45,
        "total_time_ms": duration.Milliseconds(),
    }
    mongoLogger.LogPerformanceWithMetrics(ctx, requestID, 
        "user_creation", duration, metrics)
    
    // 6. Log audit (data change)
    mongoLogger.LogAuditAction(ctx, "system", "CREATE_USER", "user", 
        nil, user)
    
    json.NewEncoder(w).Encode(response)
}
```

## 🧪 Testing Commands
```bash
go run main.go        # Test implementation
go test ./...         # Run tests
cfg.PrintConfig()     # Validate config
```

## 📚 More Documentation
- **[📖 Complete Usage Guide](USAGE_GUIDE.md)** - Detailed examples & payloads
- **[🔒 Security Report](ENV_MIGRATION_REPORT.md)** - Security improvements
- **[📂 Project Structure](README.md#-project-structure)** - File organization