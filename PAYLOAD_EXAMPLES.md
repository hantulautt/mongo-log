# 📋 Contoh Payload MongoDB Log Module

## 🎯 Overview

File ini berisi contoh payload lengkap yang dihasilkan oleh MongoDB Log Module untuk setiap jenis log. Semua contoh ini adalah data aktual yang akan tersimpan di MongoDB dengan format JSON.

---

## 📥 1. REQUEST LOG PAYLOAD

### Input Parameters:
```go
requestID := "req-2025-10-17-001"
method := models.POST
url := "https://api.example.com/v1/users"
path := "/v1/users"
headers := map[string]string{
    "Content-Type":    "application/json",
    "Authorization":   "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "User-Agent":      "MyApp/1.0 (iOS 15.0; iPhone13,2)",
    "X-Forwarded-For": "203.0.113.195",
    "X-API-Key":       "sk-1234567890abcdef",
    "Accept":          "application/json",
    "Cache-Control":   "no-cache",
    "X-Request-ID":    "req-2025-10-17-001",
}
body := map[string]interface{}{
    "user_id":    12345,
    "email":      "john.doe@example.com",
    "password":   "mySecretPassword123!",
    "first_name": "John",
    "last_name":  "Doe",
    "profile": map[string]interface{}{
        "age":      30,
        "country":  "Indonesia",
        "city":     "Jakarta",
        "timezone": "Asia/Jakarta",
        "phone":    "+628123456789",
        "preferences": map[string]interface{}{
            "language":     "id",
            "theme":        "dark",
            "notifications": true,
            "api_key":      "user-secret-key-789",
        },
    },
    "metadata": map[string]interface{}{
        "source":         "mobile_app",
        "campaign_id":    "camp-2025-001",
        "referrer":       "https://google.com/search?q=example",
        "utm_source":     "google",
        "utm_medium":     "cpc",
        "utm_campaign":   "user-acquisition",
        "device_info": map[string]string{
            "platform": "ios",
            "version":  "15.0",
            "model":    "iPhone13,2",
        },
    },
}
```

### Generated MongoDB Document:
```json
{
  "_id": "ObjectId('6710f8a4b4c8d9e1f2345678')",
  "timestamp": "2025-10-17T14:30:00.123Z",
  "level": "INFO",
  "service_name": "user-management-service",
  "version": "1.2.3",
  "environment": "production",
  "trace_id": "req-2025-10-17-001-1760686400123456789",
  "session_id": "session-1760686400000000000",
  "user_id": "user-67890",
  "ip_address": "192.168.1.100",
  "user_agent": "MyApp/1.0 (iOS 15.0; iPhone13,2)",
  "type": "request",
  "method": "POST",
  "url": "https://api.example.com/v1/users",
  "path": "/v1/users",
  "headers": {
    "Content-Type": "application/json",
    "Authorization": "[REDACTED]",
    "User-Agent": "MyApp/1.0 (iOS 15.0; iPhone13,2)",
    "X-Forwarded-For": "203.0.113.195",
    "X-API-Key": "[REDACTED]",
    "Accept": "application/json",
    "Cache-Control": "no-cache",
    "X-Request-ID": "req-2025-10-17-001"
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
      "phone": "+628123456789",
      "preferences": {
        "language": "id",
        "theme": "dark",
        "notifications": true,
        "api_key": "[REDACTED]"
      }
    },
    "metadata": {
      "source": "mobile_app",
      "campaign_id": "camp-2025-001",
      "referrer": "https://google.com/search?q=example",
      "utm_source": "google",
      "utm_medium": "cpc",
      "utm_campaign": "user-acquisition",
      "device_info": {
        "platform": "ios",
        "version": "15.0",
        "model": "iPhone13,2"
      }
    }
  },
  "body_size": 847,
  "content_type": "application/json"
}
```

---

## 📤 2. RESPONSE LOG PAYLOAD

### Input Parameters:
```go
requestID := "req-2025-10-17-001"
statusCode := 201
headers := map[string]string{
    "Content-Type":         "application/json; charset=utf-8",
    "X-Request-ID":         "req-2025-10-17-001",
    "Cache-Control":        "no-cache, no-store, must-revalidate",
    "Set-Cookie":           "session=abc123def456; HttpOnly; Secure; SameSite=Strict; Max-Age=3600",
    "X-Rate-Limit":         "1000",
    "X-RateLimit-Remaining": "999",
    "X-RateLimit-Reset":    "1760690000",
    "Location":             "https://api.example.com/v1/users/12345",
    "ETag":                 "\"33a64df551425fcc55e4d42a148795d9f25f89d4\"",
    "X-Response-Time":      "245ms",
    "Server":               "nginx/1.20.1",
}
body := map[string]interface{}{
    "success": true,
    "data": map[string]interface{}{
        "id":         12345,
        "email":      "john.doe@example.com",
        "first_name": "John",
        "last_name":  "Doe",
        "status":     "active",
        "profile": map[string]interface{}{
            "age":        30,
            "country":    "Indonesia",
            "city":       "Jakarta",
            "timezone":   "Asia/Jakarta",
            "phone":      "+628123456789",
            "avatar_url": "https://cdn.example.com/avatars/12345.jpg",
            "verified":   true,
            "preferences": map[string]interface{}{
                "language":      "id",
                "theme":         "dark",
                "notifications": true,
            },
        },
        "created_at": "2025-10-17T14:30:00Z",
        "updated_at": "2025-10-17T14:30:00Z",
    },
    "meta": map[string]interface{}{
        "request_id":    "req-2025-10-17-001",
        "response_time": "245ms",
        "api_version":   "v1",
        "server_id":     "web-01",
        "region":        "asia-southeast-1",
    },
}
duration := 245 * time.Millisecond
```

### Generated MongoDB Document:
```json
{
  "_id": "ObjectId('6710f8a4b4c8d9e1f2345679')",
  "timestamp": "2025-10-17T14:30:00.368Z",
  "level": "INFO",
  "service_name": "user-management-service",
  "version": "1.2.3",
  "environment": "production",
  "trace_id": "req-2025-10-17-001-1760686400368901234",
  "session_id": "session-1760686400000000000",
  "user_id": "user-67890",
  "ip_address": "192.168.1.100",
  "user_agent": "MyApp/1.0 (iOS 15.0; iPhone13,2)",
  "type": "response",
  "request_id": "req-2025-10-17-001",
  "status_code": 201,
  "status_text": "Created",
  "headers": {
    "Content-Type": "application/json; charset=utf-8",
    "X-Request-ID": "req-2025-10-17-001",
    "Cache-Control": "no-cache, no-store, must-revalidate",
    "Set-Cookie": "[REDACTED]",
    "X-Rate-Limit": "1000",
    "X-RateLimit-Remaining": "999",
    "X-RateLimit-Reset": "1760690000",
    "Location": "https://api.example.com/v1/users/12345",
    "ETag": "\"33a64df551425fcc55e4d42a148795d9f25f89d4\"",
    "X-Response-Time": "245ms",
    "Server": "nginx/1.20.1"
  },
  "body": {
    "success": true,
    "data": {
      "id": 12345,
      "email": "john.doe@example.com",
      "first_name": "John",
      "last_name": "Doe",
      "status": "active",
      "profile": {
        "age": 30,
        "country": "Indonesia",
        "city": "Jakarta",
        "timezone": "Asia/Jakarta",
        "phone": "+628123456789",
        "avatar_url": "https://cdn.example.com/avatars/12345.jpg",
        "verified": true,
        "preferences": {
          "language": "id",
          "theme": "dark",
          "notifications": true
        }
      },
      "created_at": "2025-10-17T14:30:00Z",
      "updated_at": "2025-10-17T14:30:00Z"
    },
    "meta": {
      "request_id": "req-2025-10-17-001",
      "response_time": "245ms",
      "api_version": "v1",
      "server_id": "web-01",
      "region": "asia-southeast-1"
    }
  },
  "body_size": 523,
  "content_type": "application/json; charset=utf-8",
  "duration": 245000000,
  "duration_ms": 245
}
```

---

## 🚨 3. ERROR LOG PAYLOAD

### Input Parameters:
```go
requestID := "req-2025-10-17-001"
errorCode := "DB_CONNECTION_TIMEOUT"
message := "Failed to establish database connection during user creation"
originalError := fmt.Errorf("database connection failed: timeout after 30 seconds, connection pool exhausted (active: 100, idle: 0)")
context := map[string]interface{}{
    "user_id":        "user-67890",
    "action":         "create_user",
    "operation_step": "database_insert",
    "input_data": map[string]interface{}{
        "email":      "john.doe@example.com",
        "first_name": "John",
        "last_name":  "Doe",
    },
    "database": map[string]interface{}{
        "name":         "users_db",
        "collection":   "users",
        "operation":    "insertOne",
        "query_time":   "30.000s",
        "retry_count":  3,
        "last_error":   "MongoNetworkTimeoutError",
        "connection_string": "mongodb://***:***@prod-cluster.mongodb.net:27017",
    },
    "system_info": map[string]interface{}{
        "server_id":      "web-01",
        "memory_usage":   "85%",
        "cpu_usage":      "67%",
        "disk_space":     "12GB available",
        "load_average":   "2.34",
        "active_connections": 245,
    },
    "client_info": map[string]interface{}{
        "ip_address":   "203.0.113.195",
        "user_agent":   "MyApp/1.0 (iOS 15.0; iPhone13,2)",
        "session_id":   "session-1760686400000000000",
        "request_size": 847,
    },
    "timing_info": map[string]interface{}{
        "request_start":     "2025-10-17T14:29:30.123Z",
        "validation_time":   "8ms",
        "auth_check_time":   "12ms",
        "db_connect_start":  "2025-10-17T14:29:30.143Z",
        "db_timeout_at":     "2025-10-17T14:30:00.143Z",
        "total_time":        "30.020s",
    },
    "previous_errors": []string{
        "Connection timeout at 14:29:45 (attempt 1)",
        "Connection timeout at 14:29:50 (attempt 2)",
        "Connection timeout at 14:29:55 (attempt 3)",
    },
    "correlation_data": map[string]interface{}{
        "correlation_id": "corr-789-xyz-abc",
        "transaction_id": "txn-456-def-ghi",
        "parent_span_id": "span-123-jkl-mno",
        "trace_context":  "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01",
    },
}
```

### Generated MongoDB Document:
```json
{
  "_id": "ObjectId('6710f8a4b4c8d9e1f234567a')",
  "timestamp": "2025-10-17T14:30:00.500Z",
  "level": "ERROR",
  "service_name": "user-management-service",
  "version": "1.2.3",
  "environment": "production",
  "trace_id": "req-2025-10-17-001-1760686400500123456",
  "session_id": "session-1760686400000000000",
  "user_id": "user-67890",
  "ip_address": "192.168.1.100",
  "user_agent": "MyApp/1.0 (iOS 15.0; iPhone13,2)",
  "type": "error",
  "request_id": "req-2025-10-17-001",
  "error_code": "DB_CONNECTION_TIMEOUT",
  "error_type": "*errors.errorString",
  "message": "Failed to establish database connection during user creation",
  "details": "database connection failed: timeout after 30 seconds, connection pool exhausted (active: 100, idle: 0)",
  "stack_trace": "main.createUser:123\n\t/app/handlers/user.go:123\nmain.handleUserCreation:45\n\t/app/handlers/user.go:45\nmain.handleRequest:20\n\t/app/main.go:20\nnet/http.HandlerFunc.ServeHTTP:2084\n\t/usr/local/go/src/net/http/server.go:2084\nruntime.main:255\n\t/usr/local/go/src/runtime/proc.go:255\nruntime.goexit:1614\n\t/usr/local/go/src/runtime/asm_amd64.s:1614",
  "function": "main.createUser",
  "file": "/app/handlers/user.go",
  "line": 123,
  "context": {
    "user_id": "user-67890",
    "action": "create_user",
    "operation_step": "database_insert",
    "input_data": {
      "email": "john.doe@example.com",
      "first_name": "John",
      "last_name": "Doe"
    },
    "database": {
      "name": "users_db",
      "collection": "users",
      "operation": "insertOne",
      "query_time": "30.000s",
      "retry_count": 3,
      "last_error": "MongoNetworkTimeoutError",
      "connection_string": "mongodb://***:***@prod-cluster.mongodb.net:27017"
    },
    "system_info": {
      "server_id": "web-01",
      "memory_usage": "85%",
      "cpu_usage": "67%",
      "disk_space": "12GB available",
      "load_average": "2.34",
      "active_connections": 245
    },
    "client_info": {
      "ip_address": "203.0.113.195",
      "user_agent": "MyApp/1.0 (iOS 15.0; iPhone13,2)",
      "session_id": "session-1760686400000000000",
      "request_size": 847
    },
    "timing_info": {
      "request_start": "2025-10-17T14:29:30.123Z",
      "validation_time": "8ms",
      "auth_check_time": "12ms",
      "db_connect_start": "2025-10-17T14:29:30.143Z",
      "db_timeout_at": "2025-10-17T14:30:00.143Z",
      "total_time": "30.020s"
    },
    "previous_errors": [
      "Connection timeout at 14:29:45 (attempt 1)",
      "Connection timeout at 14:29:50 (attempt 2)",
      "Connection timeout at 14:29:55 (attempt 3)"
    ],
    "correlation_data": {
      "correlation_id": "corr-789-xyz-abc",
      "transaction_id": "txn-456-def-ghi",
      "parent_span_id": "span-123-jkl-mno",
      "trace_context": "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"
    }
  },
  "recoverable": true
}
```

---

## ⚡ 4. PERFORMANCE LOG PAYLOAD

### Input Parameters:
```go
requestID := "req-2025-10-17-001"
operation := "user_creation_complete_flow"
duration := 387 * time.Millisecond
metrics := map[string]interface{}{
    // Database performance metrics
    "database": map[string]interface{}{
        "total_queries":     8,
        "total_query_time":  "123ms",
        "slowest_query":     "45ms",
        "fastest_query":     "2ms",
        "avg_query_time":    "15.4ms",
        "connection_time":   "15ms",
        "connection_pool": map[string]interface{}{
            "active":       25,
            "idle":         75,
            "max_size":     100,
            "wait_time":    "0ms",
            "created":      2,
            "closed":       0,
            "timeouts":     0,
        },
        "query_breakdown": map[string]interface{}{
            "select_queries": 3,
            "insert_queries": 1,
            "update_queries": 2,
            "delete_queries": 0,
            "index_hits":     6,
            "index_misses":   2,
        },
    },
    
    // Cache performance metrics
    "cache": map[string]interface{}{
        "redis_hits":         15,
        "redis_misses":       3,
        "hit_ratio":          0.833,
        "total_requests":     18,
        "avg_lookup_time":    "1.2ms",
        "evictions":          0,
        "memory_usage":       "45MB",
        "expired_keys":       2,
        "operations": map[string]interface{}{
            "get_operations": 18,
            "set_operations": 3,
            "del_operations": 0,
        },
    },
    
    // System resource metrics
    "system": map[string]interface{}{
        "memory_usage_mb":    256.5,
        "memory_peak_mb":     278.2,
        "memory_available_mb": 2048.0,
        "cpu_usage_percent":  23.7,
        "cpu_peak_percent":   45.2,
        "goroutines":         45,
        "goroutines_peak":    52,
        "gc_cycles":          3,
        "gc_time_ms":         12,
        "heap_size_mb":       123.4,
        "stack_size_mb":      8.7,
        "threads":            12,
        "file_descriptors":   67,
    },
    
    // Business logic metrics
    "business": map[string]interface{}{
        "records_processed":     1,
        "records_created":       1,
        "records_updated":       0,
        "records_deleted":       0,
        "validation_time_ms":    8,
        "transformation_time_ms": 5,
        "enrichment_time_ms":    12,
        "business_rules": map[string]interface{}{
            "rules_executed":    5,
            "rules_passed":      5,
            "rules_failed":      0,
            "complex_rules":     2,
        },
    },
    
    // External services performance
    "external_services": map[string]interface{}{
        "email_service": map[string]interface{}{
            "calls":           1,
            "success_count":   1,
            "failure_count":   0,
            "success_rate":    1.0,
            "avg_response":    "234ms",
            "min_response":    "234ms",
            "max_response":    "234ms",
            "timeout_count":   0,
            "retry_count":     0,
        },
        "payment_service": map[string]interface{}{
            "calls":           0,
            "success_count":   0,
            "failure_count":   0,
            "success_rate":    0.0,
            "avg_response":    "0ms",
            "timeout_count":   0,
            "retry_count":     0,
        },
        "notification_service": map[string]interface{}{
            "calls":           1,
            "success_count":   1,
            "failure_count":   0,
            "success_rate":    1.0,
            "avg_response":    "89ms",
            "min_response":    "89ms",
            "max_response":    "89ms",
            "timeout_count":   0,
            "retry_count":     0,
        },
        "user_service": map[string]interface{}{
            "calls":           2,
            "success_count":   2,
            "failure_count":   0,
            "success_rate":    1.0,
            "avg_response":    "45ms",
            "min_response":    "23ms",
            "max_response":    "67ms",
            "timeout_count":   0,
            "retry_count":     0,
        },
    },
    
    // Network I/O metrics
    "network": map[string]interface{}{
        "bytes_sent":        1024,
        "bytes_received":    2048,
        "packets_sent":      15,
        "packets_received":  18,
        "requests_out":      3,
        "responses_in":      3,
        "avg_latency_ms":    45,
        "connection_reused": 2,
        "connection_new":    1,
    },
    
    // Request processing phases
    "phases": map[string]interface{}{
        "authentication":  "12ms",
        "authorization":   "5ms",
        "validation":      "8ms",
        "business_logic":  "145ms",
        "database":        "123ms",
        "cache_ops":       "18ms",
        "external_calls":  "234ms",
        "response_build":  "7ms",
        "serialization":   "3ms",
    },
}
```

### Generated MongoDB Document:
```json
{
  "_id": "ObjectId('6710f8a4b4c8d9e1f234567b')",
  "timestamp": "2025-10-17T14:30:00.650Z",
  "level": "INFO",
  "service_name": "user-management-service",
  "version": "1.2.3",
  "environment": "production",
  "trace_id": "req-2025-10-17-001-1760686400650789012",
  "session_id": "session-1760686400000000000",
  "user_id": "user-67890",
  "ip_address": "192.168.1.100",
  "user_agent": "MyApp/1.0 (iOS 15.0; iPhone13,2)",
  "type": "performance",
  "request_id": "req-2025-10-17-001",
  "operation": "user_creation_complete_flow",
  "duration": 387000000,
  "duration_ms": 387,
  "metrics": {
    "database": {
      "total_queries": 8,
      "total_query_time": "123ms",
      "slowest_query": "45ms",
      "fastest_query": "2ms",
      "avg_query_time": "15.4ms",
      "connection_time": "15ms",
      "connection_pool": {
        "active": 25,
        "idle": 75,
        "max_size": 100,
        "wait_time": "0ms",
        "created": 2,
        "closed": 0,
        "timeouts": 0
      },
      "query_breakdown": {
        "select_queries": 3,
        "insert_queries": 1,
        "update_queries": 2,
        "delete_queries": 0,
        "index_hits": 6,
        "index_misses": 2
      }
    },
    "cache": {
      "redis_hits": 15,
      "redis_misses": 3,
      "hit_ratio": 0.833,
      "total_requests": 18,
      "avg_lookup_time": "1.2ms",
      "evictions": 0,
      "memory_usage": "45MB",
      "expired_keys": 2,
      "operations": {
        "get_operations": 18,
        "set_operations": 3,
        "del_operations": 0
      }
    },
    "system": {
      "memory_usage_mb": 256.5,
      "memory_peak_mb": 278.2,
      "memory_available_mb": 2048.0,
      "cpu_usage_percent": 23.7,
      "cpu_peak_percent": 45.2,
      "goroutines": 45,
      "goroutines_peak": 52,
      "gc_cycles": 3,
      "gc_time_ms": 12,
      "heap_size_mb": 123.4,
      "stack_size_mb": 8.7,
      "threads": 12,
      "file_descriptors": 67
    },
    "business": {
      "records_processed": 1,
      "records_created": 1,
      "records_updated": 0,
      "records_deleted": 0,
      "validation_time_ms": 8,
      "transformation_time_ms": 5,
      "enrichment_time_ms": 12,
      "business_rules": {
        "rules_executed": 5,
        "rules_passed": 5,
        "rules_failed": 0,
        "complex_rules": 2
      }
    },
    "external_services": {
      "email_service": {
        "calls": 1,
        "success_count": 1,
        "failure_count": 0,
        "success_rate": 1.0,
        "avg_response": "234ms",
        "min_response": "234ms",
        "max_response": "234ms",
        "timeout_count": 0,
        "retry_count": 0
      },
      "payment_service": {
        "calls": 0,
        "success_count": 0,
        "failure_count": 0,
        "success_rate": 0.0,
        "avg_response": "0ms",
        "timeout_count": 0,
        "retry_count": 0
      },
      "notification_service": {
        "calls": 1,
        "success_count": 1,
        "failure_count": 0,
        "success_rate": 1.0,
        "avg_response": "89ms",
        "min_response": "89ms",
        "max_response": "89ms",
        "timeout_count": 0,
        "retry_count": 0
      },
      "user_service": {
        "calls": 2,
        "success_count": 2,
        "failure_count": 0,
        "success_rate": 1.0,
        "avg_response": "45ms",
        "min_response": "23ms",
        "max_response": "67ms",
        "timeout_count": 0,
        "retry_count": 0
      }
    },
    "network": {
      "bytes_sent": 1024,
      "bytes_received": 2048,
      "packets_sent": 15,
      "packets_received": 18,
      "requests_out": 3,
      "responses_in": 3,
      "avg_latency_ms": 45,
      "connection_reused": 2,
      "connection_new": 1
    },
    "phases": {
      "authentication": "12ms",
      "authorization": "5ms",
      "validation": "8ms",
      "business_logic": "145ms",
      "database": "123ms",
      "cache_ops": "18ms",
      "external_calls": "234ms",
      "response_build": "7ms",
      "serialization": "3ms"
    }
  }
}
```

---

## 📋 5. AUDIT LOG PAYLOAD

### Input Parameters:
```go
userID := "admin-user-789"
action := "UPDATE_USER_PROFILE"
resource := "user"
oldValue := map[string]interface{}{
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
    "permissions": []string{"read_profile", "update_profile"},
    "subscription": map[string]interface{}{
        "plan":       "free",
        "expires_at": nil,
        "features":   []string{"basic_features"},
    },
    "metadata": map[string]interface{}{
        "created_at":     "2024-10-01T10:00:00Z",
        "updated_at":     "2024-10-01T10:00:00Z",
        "last_login":     "2024-10-15T14:30:00Z",
        "login_count":    45,
        "account_source": "direct_signup",
        "ip_created":     "203.0.113.100",
    },
}
newValue := map[string]interface{}{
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
    "permissions": []string{"read_profile", "update_profile", "admin_access"}, // Changed
    "subscription": map[string]interface{}{
        "plan":       "premium", // Changed
        "expires_at": "2026-10-17T14:30:00Z", // Changed
        "features":   []string{"basic_features", "premium_features", "analytics"}, // Changed
    },
    "metadata": map[string]interface{}{
        "created_at":     "2024-10-01T10:00:00Z",
        "updated_at":     "2025-10-17T14:30:00Z", // Changed
        "last_login":     "2025-10-17T14:25:00Z", // Changed
        "login_count":    46, // Changed
        "account_source": "direct_signup",
        "ip_created":     "203.0.113.100",
        "premium_since":  "2025-10-17T14:30:00Z", // New field
        "updated_by":     "admin-user-789", // New field
    },
}
```

### Generated MongoDB Document:
```json
{
  "_id": "ObjectId('6710f8a4b4c8d9e1f234567c')",
  "timestamp": "2025-10-17T14:30:00.800Z",
  "level": "INFO",
  "service_name": "user-management-service",
  "version": "1.2.3",
  "environment": "production",
  "trace_id": "audit-1760686400000000000",
  "session_id": "session-1760686400000000000",
  "user_id": "admin-user-789",
  "ip_address": "192.168.1.100",
  "user_agent": "AdminPanel/2.1 (Web; Chrome/118.0.0.0)",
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
    "permissions": ["read_profile", "update_profile"],
    "subscription": {
      "plan": "free",
      "expires_at": null,
      "features": ["basic_features"]
    },
    "metadata": {
      "created_at": "2024-10-01T10:00:00Z",
      "updated_at": "2024-10-01T10:00:00Z",
      "last_login": "2024-10-15T14:30:00Z",
      "login_count": 45,
      "account_source": "direct_signup",
      "ip_created": "203.0.113.100"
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
    "permissions": ["read_profile", "update_profile", "admin_access"],
    "subscription": {
      "plan": "premium",
      "expires_at": "2026-10-17T14:30:00Z",
      "features": ["basic_features", "premium_features", "analytics"]
    },
    "metadata": {
      "created_at": "2024-10-01T10:00:00Z",
      "updated_at": "2025-10-17T14:30:00Z",
      "last_login": "2025-10-17T14:25:00Z",
      "login_count": 46,
      "account_source": "direct_signup",
      "ip_created": "203.0.113.100",
      "premium_since": "2025-10-17T14:30:00Z",
      "updated_by": "admin-user-789"
    }
  },
  "result": "success"
}
```

---

## 🔍 Field Explanations & Auto-Generated Values

### ✅ Always Auto-Generated Fields:
- `_id`: MongoDB ObjectId
- `timestamp`: Current UTC timestamp
- `level`: Log level (INFO/WARN/ERROR)
- `trace_id`: Unique correlation ID for request tracking
- `service_name`, `version`, `environment`: From configuration
- `body_size`: Calculated from request/response body
- `duration_ms`: Converted from nanoseconds duration
- `status_text`: HTTP status text (e.g., "Created" for 201)
- `stack_trace`, `function`, `file`, `line`: Error location info

### 🔧 Context-Dependent Fields:
- `user_id`, `ip_address`, `session_id`: Set via logger methods
- `user_agent`: From HTTP headers or manually set
- `request_id`: From function parameters for correlation

### 📝 User-Provided Fields:
- `headers`, `body`: HTTP request/response data
- `error_code`, `message`, `context`: Error-specific data
- `metrics`: Performance measurement data
- `old_value`, `new_value`: Audit trail data

### 🛡️ Security Sanitization:
**Headers yang di-redact:**
- `Authorization`, `Cookie`, `Set-Cookie`, `X-API-Key`, `X-Auth-Token`

**Body fields yang di-redact:**
- `password`, `secret`, `token`, `api_key`, `credit_card`, `ssn`

Semua field sensitif otomatis diganti dengan `[REDACTED]` untuk keamanan.

---

## 📊 Database Storage Format

Semua payload di atas disimpan di MongoDB dengan:
- **Database**: `logs-2025-10` (format: logs-YYYY-MM)
- **Collection**: `logs` (default, dapat dikonfigurasi)
- **Indexes**: Otomatis dibuat untuk `timestamp`, `trace_id`, `user_id`, `type`

Struktur ini memungkinkan query yang efisien dan analytics yang mendalam untuk monitoring dan debugging aplikasi.