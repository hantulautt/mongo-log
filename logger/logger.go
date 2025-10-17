package logger

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"runtime"
	"sync"
	"time"

	"github.com/hantulautt/mongo-log/config"
	"github.com/hantulautt/mongo-log/models"
	"github.com/hantulautt/mongo-log/utils"
)

// Logger interface defines the logging contract
type Logger interface {
	// Request logging
	LogRequest(ctx context.Context, req *models.RequestLog) error
	LogRequestWithID(ctx context.Context, requestID string, method models.HTTPMethod, url, path string, headers map[string]string, body interface{}) error

	// Response logging
	LogResponse(ctx context.Context, resp *models.ResponseLog) error
	LogResponseWithID(ctx context.Context, requestID string, statusCode int, headers map[string]string, body interface{}, duration time.Duration) error

	// Error logging
	LogError(ctx context.Context, err *models.ErrorLog) error
	LogErrorWithContext(ctx context.Context, requestID, errorCode, message string, err error, context map[string]interface{}) error

	// Performance logging
	LogPerformance(ctx context.Context, perf *models.PerformanceLog) error
	LogPerformanceWithMetrics(ctx context.Context, requestID, operation string, duration time.Duration, metrics map[string]interface{}) error

	// Audit logging
	LogAudit(ctx context.Context, audit *models.AuditLog) error
	LogAuditAction(ctx context.Context, userID, action, resource string, oldValue, newValue interface{}) error

	// Utility methods
	SetTraceID(traceID string)
	SetSessionID(sessionID string)
	SetUserID(userID string)
	Close() error
	HealthCheck(ctx context.Context) error
}

// MongoLogger implements Logger interface with MongoDB backend
type MongoLogger struct {
	mongodb   *config.MongoDB
	config    *config.Config
	buffer    chan interface{}
	wg        sync.WaitGroup
	ctx       context.Context
	cancel    context.CancelFunc
	mu        sync.RWMutex
	traceID   string
	sessionID string
	userID    string
	ipAddress string
	userAgent string
}

// NewMongoLogger creates a new MongoDB logger instance
func NewMongoLogger(cfg *config.Config) (*MongoLogger, error) {
	mongodb, err := config.NewMongoDB(cfg.Mongo)
	if err != nil {
		return nil, fmt.Errorf("failed to create MongoDB connection: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	logger := &MongoLogger{
		mongodb: mongodb,
		config:  cfg,
		buffer:  make(chan interface{}, cfg.Logger.BufferSize),
		ctx:     ctx,
		cancel:  cancel,
	}

	// Start background worker for batch processing
	logger.wg.Add(1)
	go logger.worker()

	return logger, nil
}

// worker processes logs in background
func (l *MongoLogger) worker() {
	defer l.wg.Done()

	ticker := time.NewTicker(l.config.Logger.FlushInterval)
	defer ticker.Stop()

	batch := make([]interface{}, 0, 100)

	for {
		select {
		case <-l.ctx.Done():
			// Flush remaining logs before shutdown
			l.flushBatch(batch)
			return

		case logEntry := <-l.buffer:
			batch = append(batch, logEntry)

			// Flush when batch is full
			if len(batch) >= 100 {
				l.flushBatch(batch)
				batch = batch[:0]
			}

		case <-ticker.C:
			// Periodic flush
			if len(batch) > 0 {
				l.flushBatch(batch)
				batch = batch[:0]
			}
		}
	}
}

// flushBatch writes batch of logs to MongoDB
func (l *MongoLogger) flushBatch(batch []interface{}) {
	if len(batch) == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	for attempt := 0; attempt < l.config.Logger.RetryAttempts; attempt++ {
		_, err := l.mongodb.Collection.InsertMany(ctx, batch)
		if err == nil {
			break
		}

		log.Printf("Failed to insert logs (attempt %d/%d): %v",
			attempt+1, l.config.Logger.RetryAttempts, err)

		if attempt < l.config.Logger.RetryAttempts-1 {
			time.Sleep(l.config.Logger.RetryDelay)
		}
	}
}

// addToBuffer adds log entry to buffer
func (l *MongoLogger) addToBuffer(entry interface{}) error {
	select {
	case l.buffer <- entry:
		return nil
	default:
		return fmt.Errorf("log buffer is full")
	}
}

// populateBaseLog fills common fields for all log types
func (l *MongoLogger) populateBaseLog(base *models.BaseLog) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if base.Timestamp.IsZero() {
		base.Timestamp = time.Now()
	}

	base.ServiceName = l.config.Logger.ServiceName
	base.Version = l.config.Logger.Version
	base.Environment = l.config.Logger.Environment

	if base.TraceID == "" && l.traceID != "" {
		base.TraceID = l.traceID
	}
	if base.SessionID == "" && l.sessionID != "" {
		base.SessionID = l.sessionID
	}
	if base.UserID == "" && l.userID != "" {
		base.UserID = l.userID
	}
	if base.IPAddress == "" && l.ipAddress != "" {
		base.IPAddress = l.ipAddress
	}
	if base.UserAgent == "" && l.userAgent != "" {
		base.UserAgent = l.userAgent
	}
}

// LogRequest logs an HTTP request
func (l *MongoLogger) LogRequest(ctx context.Context, req *models.RequestLog) error {
	req.Type = "request"
	req.Level = models.LogLevelInfo
	l.populateBaseLog(&req.BaseLog)

	// Sanitize sensitive data
	req.Headers = utils.SanitizeHeaders(req.Headers)
	req.Body = utils.SanitizeBody(req.Body)

	if req.BodySize == 0 && req.Body != nil {
		req.BodySize = utils.CalculateSize(req.Body)
	}

	if l.config.Logger.EnableConsole {
		l.logToConsole("REQUEST", req)
	}

	return l.addToBuffer(req)
}

// LogRequestWithID is a convenience method for logging requests
func (l *MongoLogger) LogRequestWithID(ctx context.Context, requestID string, method models.HTTPMethod, url, path string, headers map[string]string, body interface{}) error {
	req := &models.RequestLog{
		BaseLog: models.BaseLog{
			TraceID: utils.GenerateTraceID(requestID),
		},
		Method:  method,
		URL:     url,
		Path:    path,
		Headers: headers,
		Body:    body,
	}

	if headers != nil {
		req.ContentType = headers["Content-Type"]
		req.UserAgent = headers["User-Agent"]
	}

	return l.LogRequest(ctx, req)
}

// LogResponse logs an HTTP response
func (l *MongoLogger) LogResponse(ctx context.Context, resp *models.ResponseLog) error {
	resp.Type = "response"
	resp.Level = models.LogLevelInfo
	l.populateBaseLog(&resp.BaseLog)

	// Sanitize sensitive data
	resp.Headers = utils.SanitizeHeaders(resp.Headers)
	resp.Body = utils.SanitizeBody(resp.Body)

	if resp.BodySize == 0 && resp.Body != nil {
		resp.BodySize = utils.CalculateSize(resp.Body)
	}

	resp.DurationMs = resp.Duration.Milliseconds()
	resp.StatusText = utils.GetStatusText(resp.StatusCode)

	if l.config.Logger.EnableConsole {
		l.logToConsole("RESPONSE", resp)
	}

	return l.addToBuffer(resp)
}

// LogResponseWithID is a convenience method for logging responses
func (l *MongoLogger) LogResponseWithID(ctx context.Context, requestID string, statusCode int, headers map[string]string, body interface{}, duration time.Duration) error {
	resp := &models.ResponseLog{
		BaseLog: models.BaseLog{
			TraceID: utils.GenerateTraceID(requestID),
		},
		RequestID:  requestID,
		StatusCode: statusCode,
		Headers:    headers,
		Body:       body,
		Duration:   duration,
	}

	if headers != nil {
		resp.ContentType = headers["Content-Type"]
	}

	return l.LogResponse(ctx, resp)
}

// LogError logs an error with detailed context
func (l *MongoLogger) LogError(ctx context.Context, errLog *models.ErrorLog) error {
	errLog.Type = "error"
	errLog.Level = models.LogLevelError
	l.populateBaseLog(&errLog.BaseLog)

	// Capture stack trace if not provided
	if errLog.StackTrace == "" {
		errLog.StackTrace = utils.GetStackTrace(2)
	}

	// Get caller information if not provided
	if errLog.Function == "" || errLog.File == "" {
		pc, file, line, ok := runtime.Caller(2)
		if ok {
			errLog.Function = runtime.FuncForPC(pc).Name()
			errLog.File = file
			errLog.Line = line
		}
	}

	if l.config.Logger.EnableConsole {
		l.logToConsole("ERROR", errLog)
	}

	return l.addToBuffer(errLog)
}

// LogErrorWithContext is a convenience method for logging errors
func (l *MongoLogger) LogErrorWithContext(ctx context.Context, requestID, errorCode, message string, err error, context map[string]interface{}) error {
	errorLog := &models.ErrorLog{
		BaseLog: models.BaseLog{
			TraceID: utils.GenerateTraceID(requestID),
		},
		RequestID:   requestID,
		ErrorCode:   errorCode,
		Message:     message,
		Context:     context,
		Recoverable: true,
	}

	if err != nil {
		errorLog.Details = err.Error()
		errorLog.ErrorType = fmt.Sprintf("%T", err)
	}

	return l.LogError(ctx, errorLog)
}

// LogPerformance logs performance metrics
func (l *MongoLogger) LogPerformance(ctx context.Context, perf *models.PerformanceLog) error {
	perf.Type = "performance"
	perf.Level = models.LogLevelInfo
	l.populateBaseLog(&perf.BaseLog)

	perf.DurationMs = perf.Duration.Milliseconds()

	if l.config.Logger.EnableConsole {
		l.logToConsole("PERFORMANCE", perf)
	}

	return l.addToBuffer(perf)
}

// LogPerformanceWithMetrics is a convenience method for logging performance
func (l *MongoLogger) LogPerformanceWithMetrics(ctx context.Context, requestID, operation string, duration time.Duration, metrics map[string]interface{}) error {
	perf := &models.PerformanceLog{
		BaseLog: models.BaseLog{
			TraceID: utils.GenerateTraceID(requestID),
		},
		RequestID: requestID,
		Operation: operation,
		Duration:  duration,
		Metrics:   metrics,
	}

	return l.LogPerformance(ctx, perf)
}

// LogAudit logs audit trail information
func (l *MongoLogger) LogAudit(ctx context.Context, audit *models.AuditLog) error {
	audit.Type = "audit"
	audit.Level = models.LogLevelInfo
	l.populateBaseLog(&audit.BaseLog)

	if l.config.Logger.EnableConsole {
		l.logToConsole("AUDIT", audit)
	}

	return l.addToBuffer(audit)
}

// LogAuditAction is a convenience method for logging audit actions
func (l *MongoLogger) LogAuditAction(ctx context.Context, userID, action, resource string, oldValue, newValue interface{}) error {
	audit := &models.AuditLog{
		BaseLog: models.BaseLog{
			UserID: userID,
		},
		Action:   action,
		Resource: resource,
		OldValue: oldValue,
		NewValue: newValue,
		Result:   "success",
	}

	return l.LogAudit(ctx, audit)
}

// SetTraceID sets the trace ID for all subsequent logs
func (l *MongoLogger) SetTraceID(traceID string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.traceID = traceID
}

// SetSessionID sets the session ID for all subsequent logs
func (l *MongoLogger) SetSessionID(sessionID string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.sessionID = sessionID
}

// SetUserID sets the user ID for all subsequent logs
func (l *MongoLogger) SetUserID(userID string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.userID = userID
}

// SetIPAddress sets the IP address for all subsequent logs
func (l *MongoLogger) SetIPAddress(ipAddress string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.ipAddress = ipAddress
}

// SetUserAgent sets the user agent for all subsequent logs
func (l *MongoLogger) SetUserAgent(userAgent string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.userAgent = userAgent
}

// logToConsole outputs log to console for debugging
func (l *MongoLogger) logToConsole(logType string, entry interface{}) {
	jsonData, _ := json.MarshalIndent(entry, "", "  ")
	log.Printf("[%s] %s", logType, string(jsonData))
}

// Close gracefully shuts down the logger
func (l *MongoLogger) Close() error {
	l.cancel()
	l.wg.Wait()
	close(l.buffer)

	if l.mongodb != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return l.mongodb.Close(ctx)
	}

	return nil
}

// HealthCheck performs a health check on the logger
func (l *MongoLogger) HealthCheck(ctx context.Context) error {
	if l.mongodb == nil {
		return fmt.Errorf("MongoDB connection is nil")
	}

	return l.mongodb.HealthCheck(ctx)
}
