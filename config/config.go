package config

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// MongoConfig holds MongoDB configuration
type MongoConfig struct {
	URI            string
	Database       string
	Collection     string
	ConnectTimeout time.Duration
	MaxPoolSize    uint64
	MinPoolSize    uint64
}

// LoggerConfig holds general logger configuration
type LoggerConfig struct {
	ServiceName   string
	Version       string
	Environment   string
	EnableConsole bool
	LogLevel      string
	BufferSize    int
	FlushInterval time.Duration
	RetryAttempts int
	RetryDelay    time.Duration
}

// Config holds all configuration for the logger
type Config struct {
	Mongo  MongoConfig
	Logger LoggerConfig
}

// LoadConfig loads configuration from .env file

func LoadConfig() (*Config, error) {
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		log.Printf("Warning: Error loading .env file: %v. Using environment variables.", err)
	}

	// Parse MongoDB configuration
	mongoConfig, err := parseMongoConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to parse MongoDB config: %w", err)
	}

	// Parse Logger configuration
	loggerConfig, err := parseLoggerConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to parse Logger config: %w", err)
	}

	return &Config{
		Mongo:  mongoConfig,
		Logger: loggerConfig,
	}, nil
}

// DefaultConfig returns a fallback configuration (deprecated, use LoadConfig instead)
func DefaultConfig() *Config {
	config, err := LoadConfig()
	if err != nil {
		log.Printf("Warning: Failed to load config from .env: %v. Using hardcoded defaults.", err)
		return &Config{
			Mongo: MongoConfig{
				URI:            getEnvOrDefault("MONGO_URI", "mongodb://localhost:27017"),
				Database:       getEnvOrDefault("MONGO_DATABASE", "application_logs"),
				Collection:     getEnvOrDefault("MONGO_COLLECTION", "logs"),
				ConnectTimeout: 10 * time.Second,
				MaxPoolSize:    100,
				MinPoolSize:    5,
			},
			Logger: LoggerConfig{
				ServiceName:   getEnvOrDefault("SERVICE_NAME", "default-service"),
				Version:       getEnvOrDefault("SERVICE_VERSION", "1.0.0"),
				Environment:   getEnvOrDefault("ENVIRONMENT", "development"),
				EnableConsole: true,
				LogLevel:      getEnvOrDefault("LOG_LEVEL", "INFO"),
				BufferSize:    1000,
				FlushInterval: 5 * time.Second,
				RetryAttempts: 3,
				RetryDelay:    1 * time.Second,
			},
		}
	}
	return config
}

// parseMongoConfig parses MongoDB configuration from environment variables
func parseMongoConfig() (MongoConfig, error) {
	config := MongoConfig{
		URI:        getEnvOrDefault("MONGO_URI", "mongodb://localhost:27017"),
		Database:   getEnvOrDefault("MONGO_DATABASE", "application_logs"),
		Collection: getEnvOrDefault("MONGO_COLLECTION", "logs"),
	}

	// Parse timeout
	timeoutStr := getEnvOrDefault("MONGO_CONNECT_TIMEOUT", "10")
	timeout, err := strconv.Atoi(timeoutStr)
	if err != nil {
		return config, fmt.Errorf("invalid MONGO_CONNECT_TIMEOUT: %w", err)
	}
	config.ConnectTimeout = time.Duration(timeout) * time.Second

	// Parse pool sizes
	maxPoolStr := getEnvOrDefault("MONGO_MAX_POOL_SIZE", "100")
	maxPool, err := strconv.ParseUint(maxPoolStr, 10, 64)
	if err != nil {
		return config, fmt.Errorf("invalid MONGO_MAX_POOL_SIZE: %w", err)
	}
	config.MaxPoolSize = maxPool

	minPoolStr := getEnvOrDefault("MONGO_MIN_POOL_SIZE", "5")
	minPool, err := strconv.ParseUint(minPoolStr, 10, 64)
	if err != nil {
		return config, fmt.Errorf("invalid MONGO_MIN_POOL_SIZE: %w", err)
	}
	config.MinPoolSize = minPool

	return config, nil
}

// parseLoggerConfig parses Logger configuration from environment variables
func parseLoggerConfig() (LoggerConfig, error) {
	config := LoggerConfig{
		ServiceName: getEnvOrDefault("SERVICE_NAME", "default-service"),
		Version:     getEnvOrDefault("SERVICE_VERSION", "1.0.0"),
		Environment: getEnvOrDefault("ENVIRONMENT", "development"),
		LogLevel:    getEnvOrDefault("LOG_LEVEL", "INFO"),
	}

	// Parse boolean values
	enableConsoleStr := getEnvOrDefault("ENABLE_CONSOLE", "true")
	enableConsole, err := strconv.ParseBool(enableConsoleStr)
	if err != nil {
		return config, fmt.Errorf("invalid ENABLE_CONSOLE: %w", err)
	}
	config.EnableConsole = enableConsole

	// Parse numeric values
	bufferSizeStr := getEnvOrDefault("BUFFER_SIZE", "1000")
	bufferSize, err := strconv.Atoi(bufferSizeStr)
	if err != nil {
		return config, fmt.Errorf("invalid BUFFER_SIZE: %w", err)
	}
	config.BufferSize = bufferSize

	flushIntervalStr := getEnvOrDefault("FLUSH_INTERVAL", "5")
	flushInterval, err := strconv.Atoi(flushIntervalStr)
	if err != nil {
		return config, fmt.Errorf("invalid FLUSH_INTERVAL: %w", err)
	}
	config.FlushInterval = time.Duration(flushInterval) * time.Second

	retryAttemptsStr := getEnvOrDefault("RETRY_ATTEMPTS", "3")
	retryAttempts, err := strconv.Atoi(retryAttemptsStr)
	if err != nil {
		return config, fmt.Errorf("invalid RETRY_ATTEMPTS: %w", err)
	}
	config.RetryAttempts = retryAttempts

	retryDelayStr := getEnvOrDefault("RETRY_DELAY", "1")
	retryDelay, err := strconv.Atoi(retryDelayStr)
	if err != nil {
		return config, fmt.Errorf("invalid RETRY_DELAY: %w", err)
	}
	config.RetryDelay = time.Duration(retryDelay) * time.Second

	return config, nil
}

// getEnvOrDefault gets environment variable or returns default value
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// ValidateConfig validates the configuration
func (c *Config) ValidateConfig() error {
	// Validate MongoDB config
	if c.Mongo.URI == "" {
		return fmt.Errorf("MONGO_URI is required")
	}
	if c.Mongo.Database == "" {
		return fmt.Errorf("MONGO_DATABASE is required")
	}
	if c.Mongo.Collection == "" {
		return fmt.Errorf("MONGO_COLLECTION is required")
	}

	// Validate Logger config
	if c.Logger.ServiceName == "" {
		return fmt.Errorf("SERVICE_NAME is required")
	}
	if c.Logger.Version == "" {
		return fmt.Errorf("SERVICE_VERSION is required")
	}
	if c.Logger.Environment == "" {
		return fmt.Errorf("ENVIRONMENT is required")
	}

	// Validate numeric values
	if c.Logger.BufferSize <= 0 {
		return fmt.Errorf("BUFFER_SIZE must be greater than 0")
	}
	if c.Logger.RetryAttempts < 0 {
		return fmt.Errorf("RETRY_ATTEMPTS must be >= 0")
	}

	return nil
}

// PrintConfig prints current configuration (without sensitive data)
func (c *Config) PrintConfig() {
	log.Println("📋 Current Configuration:")
	log.Println("========================")

	// MongoDB config (hide sensitive data)
	mongoURI := c.Mongo.URI
	if len(mongoURI) > 20 {
		mongoURI = mongoURI[:10] + "***" + mongoURI[len(mongoURI)-7:]
	}
	log.Printf("🗄️  MongoDB:")
	log.Printf("   URI: %s", mongoURI)
	log.Printf("   Database: %s", c.Mongo.Database)
	log.Printf("   Collection: %s", c.Mongo.Collection)
	log.Printf("   Connect Timeout: %v", c.Mongo.ConnectTimeout)
	log.Printf("   Max Pool Size: %d", c.Mongo.MaxPoolSize)
	log.Printf("   Min Pool Size: %d", c.Mongo.MinPoolSize)

	// Logger config
	log.Printf("📝 Logger:")
	log.Printf("   Service Name: %s", c.Logger.ServiceName)
	log.Printf("   Version: %s", c.Logger.Version)
	log.Printf("   Environment: %s", c.Logger.Environment)
	log.Printf("   Enable Console: %t", c.Logger.EnableConsole)
	log.Printf("   Log Level: %s", c.Logger.LogLevel)
	log.Printf("   Buffer Size: %d", c.Logger.BufferSize)
	log.Printf("   Flush Interval: %v", c.Logger.FlushInterval)
	log.Printf("   Retry Attempts: %d", c.Logger.RetryAttempts)
	log.Printf("   Retry Delay: %v", c.Logger.RetryDelay)
}

// MongoDB connection manager
type MongoDB struct {
	Client     *mongo.Client
	Database   *mongo.Database
	Collection *mongo.Collection
	Config     MongoConfig
}

// NewMongoDB creates a new MongoDB connection
func NewMongoDB(config MongoConfig) (*MongoDB, error) {
	// Set client options
	clientOptions := options.Client().
		ApplyURI(config.URI).
		SetMaxPoolSize(config.MaxPoolSize).
		SetMinPoolSize(config.MinPoolSize).
		SetConnectTimeout(config.ConnectTimeout)

	// Connect to MongoDB
	ctx, cancel := context.WithTimeout(context.Background(), config.ConnectTimeout)
	defer cancel()

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Ping the database to verify connection
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	log.Printf("Successfully connected to MongoDB at %s", config.URI)

	database := client.Database(config.Database)
	collection := database.Collection(config.Collection)

	return &MongoDB{
		Client:     client,
		Database:   database,
		Collection: collection,
		Config:     config,
	}, nil
}

// Close closes the MongoDB connection
func (m *MongoDB) Close(ctx context.Context) error {
	if m.Client != nil {
		return m.Client.Disconnect(ctx)
	}
	return nil
}

// Ping checks if the MongoDB connection is alive
func (m *MongoDB) Ping(ctx context.Context) error {
	return m.Client.Ping(ctx, readpref.Primary())
}

// HealthCheck performs a comprehensive health check
func (m *MongoDB) HealthCheck(ctx context.Context) error {
	// Test ping
	if err := m.Ping(ctx); err != nil {
		return fmt.Errorf("ping failed: %w", err)
	}

	// Test write capability
	testDoc := map[string]interface{}{
		"test":      true,
		"timestamp": time.Now(),
	}

	_, err := m.Collection.InsertOne(ctx, testDoc)
	if err != nil {
		return fmt.Errorf("write test failed: %w", err)
	}

	// Clean up test document
	_, err = m.Collection.DeleteOne(ctx, map[string]interface{}{"test": true})
	if err != nil {
		log.Printf("Warning: failed to clean up test document: %v", err)
	}

	return nil
}

// GetStats returns MongoDB connection statistics
func (m *MongoDB) GetStats(ctx context.Context) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Get database stats
	var dbStats map[string]interface{}
	err := m.Database.RunCommand(ctx, map[string]interface{}{"dbStats": 1}).Decode(&dbStats)
	if err != nil {
		return nil, fmt.Errorf("failed to get database stats: %w", err)
	}

	stats["database"] = dbStats

	// Get collection stats
	var collStats map[string]interface{}
	err = m.Database.RunCommand(ctx, map[string]interface{}{"collStats": m.Config.Collection}).Decode(&collStats)
	if err != nil {
		// Collection might not exist yet, which is okay
		stats["collection"] = map[string]interface{}{"exists": false}
	} else {
		stats["collection"] = collStats
	}

	return stats, nil
}
