// The package app provides startup and lifecycle management of the main application, including configuration loading, service initialization, external resource configuration, and graceful shutdown.
package app

import (
	"fmt"
	"log/slog"

	bootstrap_database "github.com/KennedyJCodes/ecommerce-platform/internal/bootstrap/database"
	"github.com/KennedyJCodes/ecommerce-platform/internal/config"
	application_logger "github.com/KennedyJCodes/ecommerce-platform/internal/logger"
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"
)

// The application encapsulates the application lifecycle:
// load configuration, configure common services, initialize
// the database and Redis, and clean up resources upon completion.

// The idea is that the startup order is:
// 1. Load configuration
// 2. Configure the database
// 3. Configure Redis
// and upon completion or during shutdown, call Close.
type Application struct {
	config      *config.AppConfig // app configuration (e.g. port, DSNs, flags)
	db          *sqlx.DB          // connection to the main database
	redisClient *redis.Client     // Redis client for cache/sessions
}

// NewApplication creates and returns an empty Application instance.
// It does not perform any initialization that depends on the configuration.
// (That's why LoadConfig and the specific Setup commands run separately).
func NewConfigApplication() *Application {
	return &Application{}
}

// LoadConfig initializes the application configuration and validates
// the required parameters needed for startup.
// Must be run before any Setup that depends on the configuration.
// Side effects:
// - assigns a valid instance to a.config.
func (a *Application) LoadConfig() error {
	a.config = config.NewAppConfig()
	slog.SetDefault(application_logger.New(
		a.config.GetLogLevel(),
		a.config.GetString("ENV"),
	))

	return config.ValidateRequiredConfig(a.config.GetConfig())
}

// SetupDatabase establishes the primary connection to the database (MySQL)
// and registers it with the application for later use.
// Returns an error if a connection cannot be established; the caller must decide whether to abort the startup or retry.
// Side effects:
// - assigns the obtained connection to a.db.
func (a *Application) SetupDatabase() error {
	db, err := bootstrap_database.SetupDatabaseMySQL(a.config)
	if err != nil {
		return fmt.Errorf("error connecting to database: %w", err)
	}
	a.db = db
	return nil
}

// SetupRedis initializes the Redis connection/client used by the application
// (cache, sessions, lightweight queues, etc.). Returns an error if initialization fails.
// Side effects:
// - assigns a.redisClient a ready-to-use client.
func (a *Application) SetupRedis() error {
	redisConfig := a.config.GetRedisConfig()
	client, err := bootstrap_database.SetupRedis(redisConfig)
	if err != nil {
		return fmt.Errorf("error connecting to Redis: %w", err)
	}
	a.redisClient = client
	return nil
}

// GetPort returns the port configured for the server. It is provided
// as a method to encapsulate the source of the value (internal configuration).
// It does not perform any validations; it assumes that LoadConfig has already populated the value.
func (a *Application) GetPort() string {
	return a.config.GetPort()
}

// Environment returns the normalized environment label used in startup logs.
func (a *Application) Environment() string {
	return a.config.Environment()
}

// EnvironmentMode returns the configured environment name for diagnostics.
func (a *Application) EnvironmentMode() string {
	return a.config.EnvironmentMode()
}

// IsProduction returns true if the application is running in production mode.
func (a *Application) IsProduction() bool {
	return a.config.IsProduction()
}

// IsSSLEnabled returns whether SSL/TLS should be used.
func (a *Application) IsSSLEnabled() bool {
	return a.config.IsSSLEnabled()
}

// GetSSLCertFile returns the path to the SSL certificate file.
func (a *Application) GetSSLCertFile() string {
	return a.config.GetSSLCertFile()
}

// GetSSLKeyFile returns the path to the SSL private key file.
func (a *Application) GetSSLKeyFile() string {
	return a.config.GetSSLKeyFile()
}

// Close releases external resources opened by the application, such as the
// database connection and the Redis client. It is idempotent in that it checks for nil before closing each resource.
// You must call Close in the shutdown flow to prevent resource leaks.
func (a *Application) Close() {
	if a.db != nil {
		if err := a.db.Close(); err != nil {
			slog.Error("error closing database", slog.Any("error", err))
		}
	}
	if a.redisClient != nil {
		if err := a.redisClient.Close(); err != nil {
			slog.Error("error closing Redis client", slog.Any("error", err))
		}
	}
}
