package server

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/swartisan/gopherevals/pkg/logging"
)

// ShutdownManager manages graceful shutdown of services
type ShutdownManager struct {
	logger     logging.Logger
	services   []Service
	timeout    time.Duration
	mu         sync.RWMutex
	shutdownCh chan os.Signal
	done       chan struct{}
	once       sync.Once
}

// Service interface for components that need graceful shutdown
type Service interface {
	Name() string
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	HealthCheck(ctx context.Context) error
}

// NewShutdownManager creates a new shutdown manager
func NewShutdownManager(logger logging.Logger, timeout time.Duration) *ShutdownManager {
	if timeout == 0 {
		timeout = 30 * time.Second // Default 30 second timeout
	}

	return &ShutdownManager{
		logger:     logger,
		services:   make([]Service, 0),
		timeout:    timeout,
		shutdownCh: make(chan os.Signal, 1),
		done:       make(chan struct{}),
	}
}

// Register registers a service for managed startup/shutdown
func (sm *ShutdownManager) Register(service Service) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.services = append(sm.services, service)
	sm.logger.WithField("service", service.Name()).Info("Registered service for shutdown management")
}

// Start starts all registered services and sets up signal handling
func (sm *ShutdownManager) Start(ctx context.Context) error {
	sm.mu.RLock()
	services := make([]Service, len(sm.services))
	copy(services, sm.services)
	sm.mu.RUnlock()

	// Start all services
	for _, service := range services {
		serviceLogger := sm.logger.WithField("service", service.Name())
		serviceLogger.Info("Starting service")

		if err := service.Start(ctx); err != nil {
			serviceLogger.WithError(err).Error("Failed to start service")

			// Stop any services that were already started
			sm.stopServices(ctx, services)
			return fmt.Errorf("failed to start service %s: %w", service.Name(), err)
		}

		serviceLogger.Info("Service started successfully")
	}

	// Set up signal handling
	signal.Notify(sm.shutdownCh, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)

	// Start shutdown handler
	go sm.handleShutdown(ctx)

	sm.logger.Info("All services started, shutdown manager ready")
	return nil
}

// Stop initiates graceful shutdown
func (sm *ShutdownManager) Stop() {
	sm.once.Do(func() {
		sm.logger.Info("Initiating graceful shutdown")
		sm.shutdownCh <- syscall.SIGTERM
	})
}

// Wait waits for shutdown to complete
func (sm *ShutdownManager) Wait() {
	<-sm.done
}

// handleShutdown handles the graceful shutdown process
func (sm *ShutdownManager) handleShutdown(parentCtx context.Context) {
	defer close(sm.done)

	// Wait for shutdown signal
	sig := <-sm.shutdownCh
	sm.logger.WithField("signal", sig.String()).Info("Received shutdown signal")

	// Create shutdown context with timeout
	ctx, cancel := context.WithTimeout(parentCtx, sm.timeout)
	defer cancel()

	// Stop all services
	sm.stopServices(ctx, sm.services)

	sm.logger.Info("Graceful shutdown completed")
}

// stopServices stops all services in reverse order
func (sm *ShutdownManager) stopServices(ctx context.Context, services []Service) {
	var wg sync.WaitGroup

	// Stop services in reverse order (LIFO)
	for i := len(services) - 1; i >= 0; i-- {
		wg.Add(1)

		go func(service Service) {
			defer wg.Done()

			serviceLogger := sm.logger.WithField("service", service.Name())
			serviceLogger.Info("Stopping service")

			// Create per-service timeout
			serviceCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			if err := service.Stop(serviceCtx); err != nil {
				serviceLogger.WithError(err).Error("Error stopping service")
			} else {
				serviceLogger.Info("Service stopped successfully")
			}
		}(services[i])
	}

	// Wait for all services to stop or timeout
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		sm.logger.Info("All services stopped")
	case <-ctx.Done():
		sm.logger.Warn("Shutdown timeout exceeded, some services may not have stopped cleanly")
	}
}

// HealthCheck performs health check on all registered services
func (sm *ShutdownManager) HealthCheck(ctx context.Context) error {
	sm.mu.RLock()
	services := make([]Service, len(sm.services))
	copy(services, sm.services)
	sm.mu.RUnlock()

	var errors []error

	for _, service := range services {
		if err := service.HealthCheck(ctx); err != nil {
			errors = append(errors, fmt.Errorf("service %s health check failed: %w", service.Name(), err))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("health check failures: %v", errors)
	}

	return nil
}

// GetServices returns a copy of registered services
func (sm *ShutdownManager) GetServices() []Service {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	services := make([]Service, len(sm.services))
	copy(services, sm.services)
	return services
}

// HTTPServerService wraps an HTTP server to implement the Service interface
type HTTPServerService struct {
	name   string
	server Service
}

// NewHTTPServerService creates a new HTTP server service wrapper
func NewHTTPServerService(name string, server Service) *HTTPServerService {
	return &HTTPServerService{
		name:   name,
		server: server,
	}
}

func (h *HTTPServerService) Name() string {
	return h.name
}

func (h *HTTPServerService) Start(ctx context.Context) error {
	return h.server.Start(ctx)
}

func (h *HTTPServerService) Stop(ctx context.Context) error {
	return h.server.Stop(ctx)
}

func (h *HTTPServerService) HealthCheck(ctx context.Context) error {
	// Simple health check - verify server is responding
	return nil // Placeholder - could implement actual HTTP health check
}

// DatabaseService represents a database service
type DatabaseService struct {
	name    string
	checkFn func(ctx context.Context) error
	closeFn func(ctx context.Context) error
	started bool
	mu      sync.RWMutex
}

// NewDatabaseService creates a new database service
func NewDatabaseService(name string, checkFn func(ctx context.Context) error, closeFn func(ctx context.Context) error) *DatabaseService {
	return &DatabaseService{
		name:    name,
		checkFn: checkFn,
		closeFn: closeFn,
	}
}

func (d *DatabaseService) Name() string {
	return d.name
}

func (d *DatabaseService) Start(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.started {
		return nil
	}

	// Perform initial health check to verify connection
	if d.checkFn != nil {
		if err := d.checkFn(ctx); err != nil {
			return fmt.Errorf("database connection check failed: %w", err)
		}
	}

	d.started = true
	return nil
}

func (d *DatabaseService) Stop(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if !d.started {
		return nil
	}

	if d.closeFn != nil {
		if err := d.closeFn(ctx); err != nil {
			return fmt.Errorf("database close failed: %w", err)
		}
	}

	d.started = false
	return nil
}

func (d *DatabaseService) HealthCheck(ctx context.Context) error {
	d.mu.RLock()
	defer d.mu.RUnlock()

	if !d.started {
		return fmt.Errorf("database service not started")
	}

	if d.checkFn != nil {
		return d.checkFn(ctx)
	}

	return nil
}

// BackgroundTaskService represents a background task/worker service
type BackgroundTaskService struct {
	name    string
	taskFn  func(ctx context.Context) error
	stopFn  func(ctx context.Context) error
	cancel  context.CancelFunc
	started bool
	mu      sync.RWMutex
}

// NewBackgroundTaskService creates a new background task service
func NewBackgroundTaskService(name string, taskFn func(ctx context.Context) error, stopFn func(ctx context.Context) error) *BackgroundTaskService {
	return &BackgroundTaskService{
		name:   name,
		taskFn: taskFn,
		stopFn: stopFn,
	}
}

func (b *BackgroundTaskService) Name() string {
	return b.name
}

func (b *BackgroundTaskService) Start(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.started {
		return nil
	}

	taskCtx, cancel := context.WithCancel(ctx)
	b.cancel = cancel

	// Start background task
	go func() {
		if err := b.taskFn(taskCtx); err != nil {
			// Log error but don't fail startup
			// In practice, you might want to implement more sophisticated error handling
		}
	}()

	b.started = true
	return nil
}

func (b *BackgroundTaskService) Stop(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if !b.started {
		return nil
	}

	// Cancel background task
	if b.cancel != nil {
		b.cancel()
	}

	// Run stop function if provided
	if b.stopFn != nil {
		if err := b.stopFn(ctx); err != nil {
			return fmt.Errorf("background task stop failed: %w", err)
		}
	}

	b.started = false
	return nil
}

func (b *BackgroundTaskService) HealthCheck(ctx context.Context) error {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if !b.started {
		return fmt.Errorf("background task service not started")
	}

	// Background tasks are considered healthy if they're running
	// Could be enhanced with more sophisticated health checks
	return nil
}

// Application represents the main application with graceful shutdown
type Application struct {
	shutdownManager *ShutdownManager
	logger          logging.Logger
}

// NewApplication creates a new application instance
func NewApplication(logger logging.Logger) *Application {
	return &Application{
		shutdownManager: NewShutdownManager(logger, 30*time.Second),
		logger:          logger,
	}
}

// RegisterService registers a service with the application
func (app *Application) RegisterService(service Service) {
	app.shutdownManager.Register(service)
}

// Start starts the application
func (app *Application) Start(ctx context.Context) error {
	app.logger.Info("Starting application")

	if err := app.shutdownManager.Start(ctx); err != nil {
		return fmt.Errorf("failed to start services: %w", err)
	}

	app.logger.Info("Application started successfully")
	return nil
}

// Stop stops the application gracefully
func (app *Application) Stop() {
	app.logger.Info("Stopping application")
	app.shutdownManager.Stop()
}

// Wait waits for the application to shutdown
func (app *Application) Wait() {
	app.shutdownManager.Wait()
	app.logger.Info("Application shutdown complete")
}

// HealthCheck performs application health check
func (app *Application) HealthCheck(ctx context.Context) error {
	return app.shutdownManager.HealthCheck(ctx)
}

// RunWithGracefulShutdown runs the application with graceful shutdown handling
func RunWithGracefulShutdown(ctx context.Context, logger logging.Logger, setupFn func(*Application) error) error {
	app := NewApplication(logger)

	// Setup application
	if err := setupFn(app); err != nil {
		return fmt.Errorf("application setup failed: %w", err)
	}

	// Start application
	if err := app.Start(ctx); err != nil {
		return fmt.Errorf("application start failed: %w", err)
	}

	// Wait for shutdown
	app.Wait()

	return nil
}
