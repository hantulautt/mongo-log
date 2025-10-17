package utils

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"time"
)

// GenerateTraceID generates a unique trace ID based on request ID and timestamp
func GenerateTraceID(requestID string) string {
	if requestID == "" {
		requestID = GenerateRandomID()
	}

	timestamp := time.Now().UnixNano()
	return fmt.Sprintf("%s-%d", requestID, timestamp)
}

// GenerateRandomID generates a random ID
func GenerateRandomID() string {
	bytes := make([]byte, 8)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// CalculateSize calculates the size of data in bytes
func CalculateSize(data interface{}) int64 {
	if data == nil {
		return 0
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return 0
	}

	return int64(len(jsonData))
}

// GetStatusText returns the status text for HTTP status codes
func GetStatusText(statusCode int) string {
	return http.StatusText(statusCode)
}

// GetStackTrace captures the current stack trace
func GetStackTrace(skip int) string {
	var traces []string

	for i := skip; i < skip+10; i++ {
		pc, file, line, ok := runtime.Caller(i)
		if !ok {
			break
		}

		funcName := runtime.FuncForPC(pc).Name()
		traces = append(traces, fmt.Sprintf("%s:%d %s", file, line, funcName))
	}

	return strings.Join(traces, "\n")
}

// SanitizeHeaders removes sensitive headers from logging
func SanitizeHeaders(headers map[string]string) map[string]string {
	if headers == nil {
		return nil
	}

	sanitized := make(map[string]string)
	sensitiveHeaders := map[string]bool{
		"authorization": true,
		"cookie":        true,
		"set-cookie":    true,
		"x-api-key":     true,
		"x-auth-token":  true,
		"password":      true,
		"passwd":        true,
		"secret":        true,
		"token":         true,
	}

	for key, value := range headers {
		lowerKey := strings.ToLower(key)
		if sensitiveHeaders[lowerKey] || strings.Contains(lowerKey, "password") || strings.Contains(lowerKey, "secret") {
			sanitized[key] = "[REDACTED]"
		} else {
			sanitized[key] = value
		}
	}

	return sanitized
}

// SanitizeBody removes sensitive data from request/response body
func SanitizeBody(body interface{}) interface{} {
	if body == nil {
		return nil
	}

	// Convert to map if possible
	bodyMap, ok := body.(map[string]interface{})
	if !ok {
		// Try to convert from JSON
		if bodyStr, ok := body.(string); ok {
			var tempMap map[string]interface{}
			if json.Unmarshal([]byte(bodyStr), &tempMap) == nil {
				bodyMap = tempMap
			} else {
				return body // Return as-is if can't parse
			}
		} else {
			return body // Return as-is if not a map or string
		}
	}

	sanitized := make(map[string]interface{})
	sensitiveFields := map[string]bool{
		"password":        true,
		"passwd":          true,
		"secret":          true,
		"token":           true,
		"api_key":         true,
		"apikey":          true,
		"auth_token":      true,
		"access_token":    true,
		"refresh_token":   true,
		"private_key":     true,
		"credit_card":     true,
		"ssn":             true,
		"social_security": true,
	}

	for key, value := range bodyMap {
		lowerKey := strings.ToLower(key)
		if sensitiveFields[lowerKey] || containsSensitiveKeyword(lowerKey) {
			sanitized[key] = "[REDACTED]"
		} else {
			// Recursively sanitize nested objects
			if nestedMap, ok := value.(map[string]interface{}); ok {
				sanitized[key] = SanitizeBody(nestedMap)
			} else {
				sanitized[key] = value
			}
		}
	}

	return sanitized
}

// containsSensitiveKeyword checks if a key contains sensitive keywords
func containsSensitiveKeyword(key string) bool {
	keywords := []string{"password", "secret", "token", "key", "auth", "credential"}

	for _, keyword := range keywords {
		if strings.Contains(key, keyword) {
			return true
		}
	}

	return false
}

// FormatDuration formats duration in a human-readable way
func FormatDuration(d time.Duration) string {
	if d < time.Microsecond {
		return fmt.Sprintf("%.2fns", float64(d.Nanoseconds()))
	} else if d < time.Millisecond {
		return fmt.Sprintf("%.2fμs", float64(d.Nanoseconds())/1000)
	} else if d < time.Second {
		return fmt.Sprintf("%.2fms", float64(d.Nanoseconds())/1000000)
	} else if d < time.Minute {
		return fmt.Sprintf("%.2fs", d.Seconds())
	} else {
		return d.String()
	}
}

// TruncateString truncates a string to a maximum length
func TruncateString(s string, maxLength int) string {
	if len(s) <= maxLength {
		return s
	}

	if maxLength <= 3 {
		return s[:maxLength]
	}

	return s[:maxLength-3] + "..."
}

// GetClientIP extracts client IP from various headers
func GetClientIP(headers map[string]string) string {
	// Check common headers in order of preference
	ipHeaders := []string{
		"X-Forwarded-For",
		"X-Real-IP",
		"X-Client-IP",
		"CF-Connecting-IP",
		"True-Client-IP",
	}

	for _, header := range ipHeaders {
		if ip := headers[header]; ip != "" {
			// X-Forwarded-For can contain multiple IPs, take the first one
			if strings.Contains(ip, ",") {
				ip = strings.TrimSpace(strings.Split(ip, ",")[0])
			}
			return ip
		}
	}

	return ""
}

// IsJSONContentType checks if content type is JSON
func IsJSONContentType(contentType string) bool {
	return strings.Contains(strings.ToLower(contentType), "application/json")
}

// ParseJSONBody safely parses JSON body
func ParseJSONBody(body interface{}) (map[string]interface{}, error) {
	if body == nil {
		return nil, nil
	}

	var result map[string]interface{}

	switch v := body.(type) {
	case string:
		err := json.Unmarshal([]byte(v), &result)
		return result, err
	case []byte:
		err := json.Unmarshal(v, &result)
		return result, err
	case map[string]interface{}:
		return v, nil
	default:
		// Try to marshal and unmarshal
		jsonData, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}

		err = json.Unmarshal(jsonData, &result)
		return result, err
	}
}

// ValidateLogLevel checks if log level is valid
func ValidateLogLevel(level string) bool {
	validLevels := map[string]bool{
		"DEBUG": true,
		"INFO":  true,
		"WARN":  true,
		"ERROR": true,
	}

	return validLevels[strings.ToUpper(level)]
}

// GetLogLevelPriority returns priority number for log level
func GetLogLevelPriority(level string) int {
	priorities := map[string]int{
		"DEBUG": 0,
		"INFO":  1,
		"WARN":  2,
		"ERROR": 3,
	}

	if priority, exists := priorities[strings.ToUpper(level)]; exists {
		return priority
	}

	return 1 // Default to INFO level
}

// CreateIndexes creates recommended MongoDB indexes for better performance
func GetRecommendedIndexes() []map[string]interface{} {
	return []map[string]interface{}{
		// Index on timestamp for time-based queries
		{"timestamp": 1},

		// Index on service_name and environment for filtering
		{"service_name": 1, "environment": 1},

		// Index on trace_id for tracing
		{"trace_id": 1},

		// Index on type for filtering by log type
		{"type": 1},

		// Index on level for filtering by log level
		{"level": 1},

		// Index on user_id for user-specific queries
		{"user_id": 1},

		// Compound index for common query patterns
		{"service_name": 1, "type": 1, "timestamp": -1},

		// Index on request_id for request/response correlation
		{"request_id": 1},

		// Index on error_code for error analysis
		{"error_code": 1},

		// Index on status_code for HTTP response analysis
		{"status_code": 1},
	}
}

// FormatJSON formats interface{} as pretty JSON string
func FormatJSON(data interface{}) string {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Sprintf("Error formatting JSON: %v", err)
	}
	return string(jsonData)
}
