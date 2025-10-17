# 📝 MongoDB Log Module

> **Professional Go logging module for MongoDB with structured logging, data sanitization, and multiple log types**

[![Go](https://img.shields.io/badge/Go-1.24+-blue.svg)](https://golang.org)
[![MongoDB](https://img.shields.io/badge/MongoDB-4.0+-green.svg)](https://mongodb.com)
[![License](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

## ✨ Features

- 🚀 **5 Log Types**: Request, Response, Error, Performance, Audit
- 🛡️ **Data Sanitization**: Auto-redacts passwords, tokens, API keys
- 📊 **Structured JSON**: Consistent schema with rich metadata
- 🔄 **Async Processing**: Non-blocking with buffer management
- 🎯 **Request Correlation**: Trace requests across services
- ⚡ **High Performance**: Connection pooling + batch operations
- 🌍 **Environment Config**: Secure .env-based configuration
- 📅 **Smart DB Naming**: Auto-format `logs-YYYY-MM` (e.g., `logs-2025-10`)

## 🚀 Quick Start

### Installation
```bash
go mod init your-project
go get github.com/hantulautt/mongo-log
```

### Environment Setup
```bash
cp .env.example .env
# Edit .env with your MongoDB credentials
```

### Minimal Configuration (.env)
```bash
MONGO_URI=mongodb://admin:password@localhost:27017/?authSource=admin
MONGO_DATABASE=logs-2025-10
SERVICE_NAME=my-service
SERVICE_VERSION=1.0.0
ENVIRONMENT=production
```

### Basic Usage
```go
package main

import (
    "context"
    "log"
    "time"
    
    "github.com/hantulautt/mongo-log/config"
    "github.com/hantulautt/mongo-log/logger"
    "github.com/hantulautt/mongo-log/models"
)

func main() {
    // Load configuration
    cfg, err := config.LoadConfig()
    if err != nil {
        log.Fatal("Failed to load config:", err)
    }
    
    // Initialize logger
    mongoLogger, err := logger.NewMongoLogger(cfg)
    if err != nil {
        log.Fatal("Failed to create logger:", err)
    }
    defer mongoLogger.Close()
    
    // Set context once
    mongoLogger.SetUserID("user-123")
    mongoLogger.SetIPAddress("192.168.1.100")
    
    ctx := context.Background()
    requestID := "req-2025-10-17-001"
    
    // 1. Log HTTP Request
    headers := map[string]string{
        "Content-Type": "application/json",
        "Authorization": "Bearer secret-token-123", // Will be [REDACTED]
        "User-Agent": "MyApp/1.0",
    }
    
    requestBody := map[string]interface{}{
        "email": "user@example.com",
        "password": "secret123", // Will be [REDACTED]
        "first_name": "John",
    }
    
    mongoLogger.LogRequestWithID(ctx, requestID, models.POST, 
        "https://api.example.com/users", "/users", headers, requestBody)
    
    // 2. Log Response (after processing)
    responseHeaders := map[string]string{
        "Content-Type": "application/json",
        "X-Request-ID": requestID,
    }
    
    responseBody := map[string]interface{}{
        "success": true,
        "data": map[string]interface{}{
            "id": 12345,
            "email": "user@example.com",
            "first_name": "John",
        },
    }
    
    processingTime := 245 * time.Millisecond
    mongoLogger.LogResponseWithID(ctx, requestID, 201, 
        responseHeaders, responseBody, processingTime)
    
    // 3. Log Error (if something goes wrong)
    errorContext := map[string]interface{}{
        "action": "create_user",
        "database": "users_db",
        "retry_count": 3,
    }
    
    originalError := fmt.Errorf("database connection timeout after 30s")
    mongoLogger.LogErrorWithContext(ctx, requestID, "DB_TIMEOUT", 
        "Failed to create user due to database timeout", 
        originalError, errorContext)
    
    // 4. Log Performance Metrics
    performanceMetrics := map[string]interface{}{
        "database": map[string]interface{}{
            "query_count": 3,
            "query_time_ms": 123,
        },
        "memory_usage_mb": 256.5,
        "cpu_usage_percent": 23.7,
    }
    
    mongoLogger.LogPerformanceWithMetrics(ctx, requestID, "user_creation", 
        processingTime, performanceMetrics)
    
    // 5. Log Audit Trail
    oldData := map[string]interface{}{"status": "inactive"}
    newData := map[string]interface{}{"status": "active"}
    
    mongoLogger.LogAuditAction(ctx, "admin-123", "UPDATE_USER_STATUS", 
        "user", oldData, newData)
}
```

## 📊 Log Types & Examples

| Type | Function | Use Case | Example |
|------|----------|----------|---------|
| **📥 Request** | `LogRequestWithID()` | HTTP requests | API calls, webhooks |
| **📤 Response** | `LogResponseWithID()` | HTTP responses | API responses, status codes |
| **🚨 Error** | `LogErrorWithContext()` | Errors & exceptions | Database errors, validation |
| **⚡ Performance** | `LogPerformanceWithMetrics()` | Performance metrics | Response times, resource usage |
| **📋 Audit** | `LogAuditAction()` | Data changes | User updates, permission changes |

## 🛡️ Security Features

### Automatic Data Sanitization
```json
{
  "headers": {
    "Authorization": "[REDACTED]",
    "X-API-Key": "[REDACTED]",
    "Content-Type": "application/json"
  },
  "body": {
    "email": "user@example.com",
    "password": "[REDACTED]",
    "credit_card": "[REDACTED]",
    "first_name": "John"
  }
}
```

**Protected Fields:**
- Headers: `Authorization`, `Cookie`, `X-API-Key`, `X-Auth-Token`
- Body: `password`, `secret`, `token`, `api_key`, `credit_card`, `ssn`

## 📅 Database Naming

The module automatically creates MongoDB databases with smart naming:

```
Format: logs-YYYY-MM
Examples:
- logs-2025-10 (Oktober 2025)
- logs-2025-11 (November 2025)
- logs-2025-12 (Desember 2025)
```

## ⚙️ Configuration

### Environment Variables

| Variable | Description | Example | Required |
|----------|-------------|---------|----------|
| `MONGO_URI` | MongoDB connection string | `mongodb://admin:pass@host:27017` | ✅ |
| `MONGO_DATABASE` | Target database name | `logs-2025-10` | ✅ |
| `SERVICE_NAME` | Service identifier | `user-service` | ✅ |
| `SERVICE_VERSION` | Service version | `1.2.3` | ❌ |
| `ENVIRONMENT` | Environment name | `production` | ❌ |
| `LOG_LEVEL` | Logging level | `INFO` | ❌ |

### Complete Configuration (.env)
```bash
# MongoDB Configuration
MONGO_URI=mongodb://admin:secretpass@localhost:27017/?authSource=admin
MONGO_DATABASE=logs-2025-10
MONGO_COLLECTION=logs
MONGO_CONNECT_TIMEOUT=10
MONGO_MAX_POOL_SIZE=100

# Logger Configuration  
SERVICE_NAME=my-awesome-service
SERVICE_VERSION=1.2.3
ENVIRONMENT=production
LOG_LEVEL=INFO
BUFFER_SIZE=1000
FLUSH_INTERVAL=5
```

## 🔍 MongoDB Queries

### Basic Queries
```javascript
// Find by service
db.logs.find({"service_name": "my-service"})

// Find by trace/request ID
db.logs.find({"trace_id": "req-2025-10-17-001"})

// Find errors only
db.logs.find({"type": "error", "level": "ERROR"})

// Find slow requests (>1 second)
db.logs.find({"type": "performance", "duration_ms": {"$gt": 1000}})
```

### Advanced Analytics
```javascript
// Top error codes
db.logs.aggregate([
  {"$match": {"type": "error"}},
  {"$group": {"_id": "$error_code", "count": {"$sum": 1}}},
  {"$sort": {"count": -1}}
])

// Performance trends by hour
db.logs.aggregate([
  {"$match": {"type": "performance"}},
  {"$group": {
    "_id": {"$dateToString": {"format": "%Y-%m-%d %H", "date": "$timestamp"}},
    "avg_duration": {"$avg": "$duration_ms"},
    "count": {"$sum": 1}
  }}
])
```

## 🧪 Testing

```bash
# Run example
go run main.go

# Test with coverage
go test -cover ./...

# Validate configuration
go run -c 'cfg, _ := config.LoadConfig(); cfg.PrintConfig()'
```

## 📂 Project Structure

```
mongo-log-module/
├── 📁 config/           # Environment configuration
├── 📁 logger/           # Core logging implementation  
├── 📁 models/           # Data structures & types
├── 📁 utils/            # Helper utilities
├── 📄 .env.example      # Environment template
├── 📄 main.go           # Usage examples
├── 📄 USAGE_GUIDE.md    # Detailed usage guide
└── 📄 README.md         # This file
```

## 📚 Documentation

- **[📖 Complete Usage Guide](USAGE_GUIDE.md)** - Detailed examples with payload explanations
- **[🔒 Environment Migration Report](ENV_MIGRATION_REPORT.md)** - Security improvements
- **[⚙️ Configuration Reference](config/README.md)** - All configuration options

## 🤝 Contributing

1. Fork repository
2. Create feature branch: `git checkout -b feature/amazing-feature`
3. Commit changes: `git commit -m 'Add amazing feature'`
4. Push branch: `git push origin feature/amazing-feature`
5. Open Pull Request

## 📄 License

MIT License - see [LICENSE](LICENSE) file for details.

---

**🚀 Ready to use?** Check out the **[Complete Usage Guide](USAGE_GUIDE.md)** for detailed examples and payload explanations!