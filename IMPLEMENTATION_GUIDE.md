# 📖 MongoDB Log Module - Complete Implementation Guide

## 🎯 Deskripsi

MongoDB Log Module adalah sistem logging komprehensif untuk aplikasi Go yang menyediakan:

1. **5 Jenis Log Terstruktur**: Request, Response, Error, Performance, dan Audit
2. **Keamanan Otomatis**: Sanitisasi data sensitif (password, token, API key)
3. **Format Database**: Otomatis menggunakan format `logs-YYYY-MM` (contoh: `logs-2025-10`)
4. **Konfigurasi Environment**: Menggunakan file `.env` untuk keamanan
5. **Korelasi Request**: Tracking request melalui trace ID

## 🚀 Instalasi & Setup

### 1. Install Package
```bash
go mod init nama-project-anda
go get github.com/hantulautt/mongo-log
```

### 2. Copy & Edit Environment
```bash
cp .env.example .env
# Edit .env dengan kredensial MongoDB Anda
```

### 3. Konfigurasi Minimal (.env)
```bash
# MongoDB Configuration - WAJIB
MONGO_URI=mongodb://admin:password@localhost:27017/?authSource=admin
MONGO_DATABASE=logs-2025-10
SERVICE_NAME=nama-service-anda

# Logger Configuration - Optional
SERVICE_VERSION=1.0.0
ENVIRONMENT=production
LOG_LEVEL=INFO
```

## 📋 Contoh Implementasi Lengkap

### 1. Basic Setup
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
    // Load konfigurasi dari .env
    cfg, err := config.LoadConfig()
    if err != nil {
        log.Fatal("Gagal load config:", err)
    }
    
    // Validasi konfigurasi
    if err := cfg.ValidateConfig(); err != nil {
        log.Fatal("Konfigurasi tidak valid:", err)
    }
    
    // Inisialisasi logger
    mongoLogger, err := logger.NewMongoLogger(cfg)
    if err != nil {
        log.Fatal("Gagal membuat logger:", err)
    }
    defer mongoLogger.Close()
    
    // Set context sekali untuk semua log
    mongoLogger.SetUserID("user-123")
    mongoLogger.SetIPAddress("192.168.1.100")
    mongoLogger.SetSessionID("session-456")
    
    ctx := context.Background()
    
    // Contoh penggunaan semua jenis log
    testAllLogTypes(ctx, mongoLogger)
}
```

### 2. Implementasi Semua Jenis Log

```go
func testAllLogTypes(ctx context.Context, mongoLogger *logger.MongoLogger) {
    requestID := "req-2025-10-17-001"
    
    // === 1. LOG REQUEST ===
    headers := map[string]string{
        "Content-Type":    "application/json",
        "Authorization":   "Bearer rahasia-token-123", // Akan di-REDACT
        "User-Agent":      "MyApp/1.0",
        "X-API-Key":       "sk-1234567890", // Akan di-REDACT
    }
    
    requestBody := map[string]interface{}{
        "email":      "user@example.com",
        "password":   "password123", // Akan di-REDACT
        "first_name": "John",
        "last_name":  "Doe",
        "profile": map[string]interface{}{
            "age":     30,
            "city":    "Jakarta",
            "api_key": "secret-key", // Akan di-REDACT
        },
    }
    
    err := mongoLogger.LogRequestWithID(ctx, requestID, models.POST, 
        "https://api.example.com/users", "/users", headers, requestBody)
    if err != nil {
        log.Printf("Error logging request: %v", err)
    }
    
    // === 2. LOG RESPONSE ===
    time.Sleep(200 * time.Millisecond) // Simulasi processing
    
    responseHeaders := map[string]string{
        "Content-Type":   "application/json",
        "X-Request-ID":   requestID,
        "Set-Cookie":     "session=abc123; HttpOnly", // Akan di-REDACT
    }
    
    responseBody := map[string]interface{}{
        "success": true,
        "data": map[string]interface{}{
            "id":         12345,
            "email":      "user@example.com",
            "first_name": "John",
            "last_name":  "Doe",
            "created_at": time.Now().Format(time.RFC3339),
        },
        "meta": map[string]interface{}{
            "request_id": requestID,
            "version":    "v1",
        },
    }
    
    processingTime := 200 * time.Millisecond
    err = mongoLogger.LogResponseWithID(ctx, requestID, 201, 
        responseHeaders, responseBody, processingTime)
    if err != nil {
        log.Printf("Error logging response: %v", err)
    }
    
    // === 3. LOG ERROR ===
    errorContext := map[string]interface{}{
        "user_id":     "user-123",
        "action":      "create_user",
        "input_email": "user@example.com",
        "database": map[string]interface{}{
            "name":       "users_db",
            "collection": "users",
            "operation":  "insertOne",
            "retry_count": 3,
        },
        "system_info": map[string]interface{}{
            "memory_usage": "85%",
            "cpu_usage":    "67%",
            "server_id":    "web-01",
        },
    }
    
    originalError := fmt.Errorf("koneksi database timeout setelah 30 detik")
    err = mongoLogger.LogErrorWithContext(ctx, requestID, "DB_TIMEOUT", 
        "Gagal membuat user karena timeout database", 
        originalError, errorContext)
    if err != nil {
        log.Printf("Error logging error: %v", err)
    }
    
    // === 4. LOG PERFORMANCE ===
    performanceMetrics := map[string]interface{}{
        // Database metrics
        "database": map[string]interface{}{
            "query_count":     5,
            "total_query_time": "123ms",
            "slowest_query":   "45ms",
            "connection_pool": map[string]interface{}{
                "active": 25,
                "idle":   75,
                "max":    100,
            },
        },
        
        // System metrics
        "system": map[string]interface{}{
            "memory_usage_mb":   256.5,
            "cpu_usage_percent": 23.7,
            "goroutines":        45,
            "gc_cycles":         3,
        },
        
        // Business metrics
        "business": map[string]interface{}{
            "records_processed": 1,
            "validation_time_ms": 8,
            "transformation_time_ms": 5,
        },
        
        // External services
        "external_services": map[string]interface{}{
            "email_service": map[string]interface{}{
                "calls":        1,
                "success_rate": 1.0,
                "avg_response": "234ms",
            },
            "payment_service": map[string]interface{}{
                "calls":        0,
                "success_rate": 0.0,
            },
        },
    }
    
    err = mongoLogger.LogPerformanceWithMetrics(ctx, requestID, 
        "user_creation_complete", processingTime, performanceMetrics)
    if err != nil {
        log.Printf("Error logging performance: %v", err)
    }
    
    // === 5. LOG AUDIT ===
    oldUserData := map[string]interface{}{
        "id":         12345,
        "email":      "old.email@example.com",
        "status":     "inactive",
        "role":       "user",
        "updated_at": "2024-10-01T10:00:00Z",
    }
    
    newUserData := map[string]interface{}{
        "id":         12345,
        "email":      "new.email@example.com", // Changed
        "status":     "active", // Changed
        "role":       "premium_user", // Changed
        "updated_at": time.Now().Format(time.RFC3339), // Changed
    }
    
    err = mongoLogger.LogAuditAction(ctx, "admin-user-789", 
        "UPDATE_USER_PROFILE", "user", oldUserData, newUserData)
    if err != nil {
        log.Printf("Error logging audit: %v", err)
    }
}
```

## 📊 Penjelasan Detail Payload

### 1. 📥 Request Log Payload
Ketika Anda memanggil `LogRequestWithID()`, sistem akan menghasilkan dokumen seperti ini:

```json
{
  "_id": "ObjectId('...')",
  "timestamp": "2025-10-17T14:30:00.123Z",
  "level": "INFO",
  "service_name": "nama-service-anda",
  "version": "1.0.0",
  "environment": "production",
  "trace_id": "req-2025-10-17-001-1760686400123456789",
  "user_id": "user-123",
  "ip_address": "192.168.1.100",
  "session_id": "session-456",
  "type": "request",
  "method": "POST",
  "url": "https://api.example.com/users",
  "path": "/users",
  "headers": {
    "Content-Type": "application/json",
    "Authorization": "[REDACTED]",
    "User-Agent": "MyApp/1.0",
    "X-API-Key": "[REDACTED]"
  },
  "body": {
    "email": "user@example.com",
    "password": "[REDACTED]",
    "first_name": "John",
    "last_name": "Doe",
    "profile": {
      "age": 30,
      "city": "Jakarta",
      "api_key": "[REDACTED]"
    }
  },
  "body_size": 245,
  "content_type": "application/json"
}
```

**Penjelasan Field:**
- `trace_id`: ID unik untuk melacak request (auto-generated)
- `headers`: HTTP headers dengan data sensitif di-redact otomatis
- `body`: Request body dengan field sensitif di-redact
- `body_size`: Ukuran body dalam bytes (auto-calculated)
- Semua field dengan `[REDACTED]` adalah data sensitif yang di-sanitasi

### 2. 📤 Response Log Payload
```json
{
  "type": "response",
  "request_id": "req-2025-10-17-001",
  "status_code": 201,
  "status_text": "Created",
  "duration": 200000000,
  "duration_ms": 200,
  "headers": {
    "Content-Type": "application/json",
    "Set-Cookie": "[REDACTED]"
  },
  "body": {
    "success": true,
    "data": {
      "id": 12345,
      "email": "user@example.com"
    }
  }
}
```

### 3. 🚨 Error Log Payload
```json
{
  "type": "error",
  "error_code": "DB_TIMEOUT",
  "error_type": "*errors.errorString",
  "message": "Gagal membuat user karena timeout database",
  "details": "koneksi database timeout setelah 30 detik",
  "stack_trace": "main.createUser:123\nmain.handleRequest:45",
  "function": "main.createUser",
  "file": "/app/main.go",
  "line": 123,
  "context": {
    "database": {
      "name": "users_db",
      "retry_count": 3
    }
  },
  "recoverable": true
}
```

### 4. ⚡ Performance Log Payload
```json
{
  "type": "performance",
  "operation": "user_creation_complete",
  "duration_ms": 200,
  "metrics": {
    "database": {
      "query_count": 5,
      "total_query_time": "123ms"
    },
    "system": {
      "memory_usage_mb": 256.5,
      "cpu_usage_percent": 23.7
    }
  }
}
```

### 5. 📋 Audit Log Payload
```json
{
  "type": "audit",
  "action": "UPDATE_USER_PROFILE",
  "resource": "user",
  "old_value": {
    "email": "old.email@example.com",
    "status": "inactive"
  },
  "new_value": {
    "email": "new.email@example.com",
    "status": "active"
  },
  "result": "success"
}
```

## 🛡️ Fitur Keamanan

### Data yang Otomatis Di-sanitasi:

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

## 📅 Format Database

Sistem otomatis membuat database dengan format:
- **Pattern**: `logs-YYYY-MM`
- **Contoh**: `logs-2025-10` (Oktober 2025), `logs-2025-11` (November 2025)
- **Collection**: `logs` (default, bisa dikonfigurasi)

## 🔍 Query MongoDB

### Query Dasar
```javascript
// Cari berdasarkan service
db.logs.find({"service_name": "nama-service-anda"})

// Cari berdasarkan request ID
db.logs.find({"trace_id": "req-2025-10-17-001"})

// Cari error saja
db.logs.find({"type": "error", "level": "ERROR"})

// Cari request yang lambat (>1 detik)
db.logs.find({"type": "performance", "duration_ms": {"$gt": 1000}})
```

### Query Analytics
```javascript
// Top 10 error codes
db.logs.aggregate([
  {"$match": {"type": "error"}},
  {"$group": {"_id": "$error_code", "count": {"$sum": 1}}},
  {"$sort": {"count": -1}},
  {"$limit": 10}
])

// Performance trends per jam
db.logs.aggregate([
  {"$match": {"type": "performance"}},
  {"$group": {
    "_id": {"$dateToString": {"format": "%Y-%m-%d %H", "date": "$timestamp"}},
    "avg_duration": {"$avg": "$duration_ms"},
    "count": {"$sum": 1}
  }},
  {"$sort": {"_id": 1}}
])
```

## 🧪 Testing & Validation

```bash
# Jalankan test
go run main.go

# Validasi konfigurasi
cfg, _ := config.LoadConfig()
cfg.ValidateConfig()
cfg.PrintConfig() # Menampilkan config dengan data sensitif di-mask

# Health check
mongoLogger.HealthCheck(ctx)
```

## 📂 Struktur Project

```
mongo-log-module/
├── config/              # Manajemen konfigurasi environment
│   ├── config.go       # Load & validasi .env
│   └── README.md       # Dokumentasi konfigurasi
├── logger/              # Implementasi core logging
│   └── logger.go       # MongoLogger dengan semua fungsi
├── models/              # Struktur data & tipe
│   └── log.go          # BaseLog, RequestLog, ResponseLog, dll
├── utils/               # Helper utilities
│   └── utils.go        # Sanitisasi, trace ID, stack trace
├── .env.example         # Template environment
├── main.go              # Contoh implementasi lengkap
├── example_server.go    # Contoh web server dengan logging
├── USAGE_GUIDE.md       # Panduan detail dengan payload
├── QUICK_REFERENCE.md   # Kartu referensi cepat
└── README.md            # Overview project
```

## 🔧 Konfigurasi Advanced

### Environment Variables Lengkap
```bash
# MongoDB Configuration
MONGO_URI=mongodb://admin:password@host:27017/?authSource=admin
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

## 🎯 Best Practices

### 1. Request Correlation
```go
// Gunakan ID yang konsisten
requestID := fmt.Sprintf("req-%s-%d", 
    time.Now().Format("2006-01-02"), time.Now().UnixNano())

// Log request → response → error dengan ID yang sama
mongoLogger.LogRequestWithID(ctx, requestID, ...)
mongoLogger.LogResponseWithID(ctx, requestID, ...)
mongoLogger.LogErrorWithContext(ctx, requestID, ...)
```

### 2. Rich Context
```go
// Sertakan context bisnis yang relevan
errorContext := map[string]interface{}{
    "business_operation": "user_registration",
    "step":              "email_verification",
    "user_segment":      "premium",
    "feature_flags":     []string{"new_ui", "enhanced_security"},
}
```

### 3. Performance Tracking
```go
// Track fase operasi
start := time.Now()

// Fase 1: Validasi
validationStart := time.Now()
// ... logic validasi ...
validationDuration := time.Since(validationStart)

// Fase 2: Database  
dbStart := time.Now()
// ... operasi database ...
dbDuration := time.Since(dbStart)

// Log dengan metrics detail
metrics := map[string]interface{}{
    "validation_time_ms": validationDuration.Milliseconds(),
    "database_time_ms":   dbDuration.Milliseconds(),
    "total_time_ms":      time.Since(start).Milliseconds(),
}
```

## 🚀 Ready to Use!

Module ini sudah siap untuk production dengan fitur:
- ✅ **Environment configuration** dengan keamanan tinggi
- ✅ **Data sanitization** otomatis untuk field sensitif  
- ✅ **Database naming** otomatis dengan format `logs-YYYY-MM`
- ✅ **Request correlation** untuk tracking lintas service
- ✅ **Performance monitoring** dengan metrics detail
- ✅ **Audit trail** untuk tracking perubahan data
- ✅ **Error handling** dengan context yang kaya

**Mulai gunakan sekarang dengan mengikuti contoh di atas!**