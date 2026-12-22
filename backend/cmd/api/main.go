// The main package is the entry point for the sales application.
// Configures and initializes all necessary services, including the database,
// Redis, HTTP router, and signal handling for elegant shutdown.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/KennedyJCodes/ecommerce-platform/internal/app"
	_ "github.com/go-sql-driver/mysql"
)

// Set at build time with -ldflags. Defaults keep local builds identifiable.
var (
	version = "dev"
	commit  = "unknown"
)

// main initializes and runs the web application.

// Performs the following operations in order:
//  1. Creates the application instance
//  2. Loads the configuration from environment variables or files
//  3. Establishes a connection to the MySQL database
//  4. Establishes a connection to Redis for caching
//  5. Builds the HTTP router with all routes
//  6. Applies security middleware
//  7. Starts the HTTP server
//  8. Waits for an interrupt signal for a graceful shutdown

// The function terminates program execution if any initialization step fails.
// The server gracefully stops upon receiving a SIGINT or SIGTERM,
// allowing up to 30 seconds to complete ongoing requests.

func main() {
	slog.Info("starting application",
		slog.String("version", version),
		slog.String("commit", commit),
	)

	// Create application instance.
	application := app.NewConfigApplication()
	slog.Debug("application instance created")

	// Load configuration from environment variables or config files
	slog.Info("loading configuration")
	if err := application.LoadConfig(); err != nil {
		slog.Error("failed to load config", slog.Any("error", err))
		os.Exit(1)
	}
	slog.Info("configuration loaded",
		slog.String("env", application.Environment()),
		slog.String("mode", application.EnvironmentMode()),
		slog.String("port", application.GetPort()),
	)

	// Establish a connection to a MySQL database
	slog.Info("connecting to database")
	if err := application.SetupDatabase(); err != nil {
		slog.Error("failed to setup database", slog.Any("error", err))
		os.Exit(1)
	}
	slog.Info("database connected")
	defer application.Close()

	// Establish a connection with Redis for caching and sessions
	slog.Info("connecting to Redis")
	if err := application.SetupRedis(); err != nil {
		slog.Error("failed to setup Redis", slog.Any("error", err))
		os.Exit(1)
	}
	slog.Info("Redis connected")

	// Build router with all routes and handlers
	slog.Info("building router")
	router, err := application.BuildRouter()
	if err != nil {
		slog.Error("failed to build router", slog.Any("error", err))
		os.Exit(1)
	}
	slog.Info("router built")

	// Apply security middleware (CORS, rate limiting, etc.)
	slog.Info("applying security middleware")
	isDevelopment := !application.IsProduction()
	securedHandler := app.WrapWithSecurityMiddleware(router, isDevelopment)
	slog.Info("security middleware applied")

	port := application.GetPort()

	// Configure HTTP server with appropriate timeouts
	server := &http.Server{
		Addr:           ":" + port,
		Handler:        securedHandler,
		ReadTimeout:    15 * time.Second,
		WriteTimeout:   15 * time.Second,
		IdleTimeout:    60 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	// Channel for receiving interruption signals
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	// Start server in separate goroutine
	go func() {
		if application.IsSSLEnabled() {
			slog.Info("server started", slog.String("url", "https://localhost:"+port))
			certFile := application.GetSSLCertFile()
			keyFile := application.GetSSLKeyFile()
			if err := server.ListenAndServeTLS(certFile, keyFile); err != nil && err != http.ErrServerClosed {
				slog.Error("server failed", slog.Any("error", err))
				os.Exit(1)
			}
		} else {
			slog.Info("server started", slog.String("url", "http://localhost:"+port))
			if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				slog.Error("server failed", slog.Any("error", err))
				os.Exit(1)
			}
		}
		slog.Debug("server is waiting for shutdown signal")
	}()

	// Wait for interrupt signal
	<-quit
	slog.Info("shutting down server gracefully")

	// Create context with 30-second timeout for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Attempt to shut down the server gracefully
	if err := server.Shutdown(ctx); err != nil {
		slog.Error("server forced to shutdown", slog.Any("error", err))
	}

	slog.Info("server stopped gracefully")
}
