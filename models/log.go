package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// LogLevel represents the severity level of a log entry
type LogLevel string

const (
	LogLevelInfo  LogLevel = "INFO"
	LogLevelWarn  LogLevel = "WARN"
	LogLevelError LogLevel = "ERROR"
	LogLevelDebug LogLevel = "DEBUG"
)

// HTTPMethod represents HTTP methods
type HTTPMethod string

const (
	GET    HTTPMethod = "GET"
	POST   HTTPMethod = "POST"
	PUT    HTTPMethod = "PUT"
	DELETE HTTPMethod = "DELETE"
	PATCH  HTTPMethod = "PATCH"
)

// BaseLog contains common fields for all log types
type BaseLog struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Timestamp   time.Time          `bson:"timestamp" json:"timestamp"`
	Level       LogLevel           `bson:"level" json:"level"`
	ServiceName string             `bson:"service_name" json:"service_name"`
	Version     string             `bson:"version" json:"version"`
	Environment string             `bson:"environment" json:"environment"`
	TraceID     string             `bson:"trace_id" json:"trace_id"`
	SessionID   string             `bson:"session_id,omitempty" json:"session_id,omitempty"`
	UserID      string             `bson:"user_id,omitempty" json:"user_id,omitempty"`
	IPAddress   string             `bson:"ip_address,omitempty" json:"ip_address,omitempty"`
	UserAgent   string             `bson:"user_agent,omitempty" json:"user_agent,omitempty"`
}

// RequestLog represents HTTP request logging
type RequestLog struct {
	BaseLog     `bson:",inline"`
	Type        string                 `bson:"type" json:"type"` // "request"
	Method      HTTPMethod             `bson:"method" json:"method"`
	URL         string                 `bson:"url" json:"url"`
	Path        string                 `bson:"path" json:"path"`
	QueryParams map[string]interface{} `bson:"query_params,omitempty" json:"query_params,omitempty"`
	Headers     map[string]string      `bson:"headers,omitempty" json:"headers,omitempty"`
	Body        interface{}            `bson:"body,omitempty" json:"body,omitempty"`
	BodySize    int64                  `bson:"body_size" json:"body_size"`
	ContentType string                 `bson:"content_type,omitempty" json:"content_type,omitempty"`
}

// ResponseLog represents HTTP response logging
type ResponseLog struct {
	BaseLog        `bson:",inline"`
	Type           string            `bson:"type" json:"type"` // "response"
	RequestID      string            `bson:"request_id" json:"request_id"`
	StatusCode     int               `bson:"status_code" json:"status_code"`
	StatusText     string            `bson:"status_text" json:"status_text"`
	Headers        map[string]string `bson:"headers,omitempty" json:"headers,omitempty"`
	Body           interface{}       `bson:"body,omitempty" json:"body,omitempty"`
	BodySize       int64             `bson:"body_size" json:"body_size"`
	ContentType    string            `bson:"content_type,omitempty" json:"content_type,omitempty"`
	Duration       time.Duration     `bson:"duration" json:"duration"`
	DurationMs     int64             `bson:"duration_ms" json:"duration_ms"`
	ProcessingTime map[string]int64  `bson:"processing_time,omitempty" json:"processing_time,omitempty"`
}

// ErrorLog represents error logging with detailed context
type ErrorLog struct {
	BaseLog     `bson:",inline"`
	Type        string                 `bson:"type" json:"type"` // "error"
	RequestID   string                 `bson:"request_id,omitempty" json:"request_id,omitempty"`
	ErrorCode   string                 `bson:"error_code" json:"error_code"`
	ErrorType   string                 `bson:"error_type" json:"error_type"`
	Message     string                 `bson:"message" json:"message"`
	Details     string                 `bson:"details,omitempty" json:"details,omitempty"`
	StackTrace  string                 `bson:"stack_trace,omitempty" json:"stack_trace,omitempty"`
	Function    string                 `bson:"function,omitempty" json:"function,omitempty"`
	File        string                 `bson:"file,omitempty" json:"file,omitempty"`
	Line        int                    `bson:"line,omitempty" json:"line,omitempty"`
	Context     map[string]interface{} `bson:"context,omitempty" json:"context,omitempty"`
	HTTPMethod  HTTPMethod             `bson:"http_method,omitempty" json:"http_method,omitempty"`
	HTTPPath    string                 `bson:"http_path,omitempty" json:"http_path,omitempty"`
	StatusCode  int                    `bson:"status_code,omitempty" json:"status_code,omitempty"`
	Recoverable bool                   `bson:"recoverable" json:"recoverable"`
}

// PerformanceLog represents performance metrics
type PerformanceLog struct {
	BaseLog       `bson:",inline"`
	Type          string                 `bson:"type" json:"type"` // "performance"
	RequestID     string                 `bson:"request_id,omitempty" json:"request_id,omitempty"`
	Operation     string                 `bson:"operation" json:"operation"`
	Duration      time.Duration          `bson:"duration" json:"duration"`
	DurationMs    int64                  `bson:"duration_ms" json:"duration_ms"`
	MemoryUsage   int64                  `bson:"memory_usage,omitempty" json:"memory_usage,omitempty"`
	CPUUsage      float64                `bson:"cpu_usage,omitempty" json:"cpu_usage,omitempty"`
	DatabaseCalls int                    `bson:"database_calls,omitempty" json:"database_calls,omitempty"`
	CacheHits     int                    `bson:"cache_hits,omitempty" json:"cache_hits,omitempty"`
	CacheMisses   int                    `bson:"cache_misses,omitempty" json:"cache_misses,omitempty"`
	Metrics       map[string]interface{} `bson:"metrics,omitempty" json:"metrics,omitempty"`
}

// AuditLog represents audit trail logging
type AuditLog struct {
	BaseLog    `bson:",inline"`
	Type       string                 `bson:"type" json:"type"` // "audit"
	Action     string                 `bson:"action" json:"action"`
	Resource   string                 `bson:"resource" json:"resource"`
	ResourceID string                 `bson:"resource_id,omitempty" json:"resource_id,omitempty"`
	OldValue   interface{}            `bson:"old_value,omitempty" json:"old_value,omitempty"`
	NewValue   interface{}            `bson:"new_value,omitempty" json:"new_value,omitempty"`
	Result     string                 `bson:"result" json:"result"` // "success", "failure", "partial"
	Reason     string                 `bson:"reason,omitempty" json:"reason,omitempty"`
	Context    map[string]interface{} `bson:"context,omitempty" json:"context,omitempty"`
}

// LogEntry is a generic log entry that can hold any type of log
type LogEntry struct {
	RequestLog     *RequestLog     `bson:"request,omitempty" json:"request,omitempty"`
	ResponseLog    *ResponseLog    `bson:"response,omitempty" json:"response,omitempty"`
	ErrorLog       *ErrorLog       `bson:"error,omitempty" json:"error,omitempty"`
	PerformanceLog *PerformanceLog `bson:"performance,omitempty" json:"performance,omitempty"`
	AuditLog       *AuditLog       `bson:"audit,omitempty" json:"audit,omitempty"`
}
