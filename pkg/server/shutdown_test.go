package server

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/swartisan/gopherevals/pkg/logging"
)

func TestNewShutdownManager(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	sm := NewShutdownManager(logger, 10*time.Second)
	assert.NotNil(t, sm)
	assert.Equal(t, 10*time.Second, sm.timeout)
	assert.Empty(t, sm.services)
}

func TestShutdownManagerDefaultTimeout(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	sm := NewShutdownManager(logger, 0) // Should use default
	assert.Equal(t, 30*time.Second, sm.timeout)
}

func TestShutdownManagerRegister(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	sm := NewShutdownManager(logger, 5*time.Second)

	service := &mockService{name: "test-service"}
	sm.Register(service)

	services := sm.GetServices()
	assert.Len(t, services, 1)
	assert.Equal(t, "test-service", services[0].Name())
}

func TestShutdownManagerStartStop(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	sm := NewShutdownManager(logger, 5*time.Second)

	service1 := &mockService{name: "service1"}
	service2 := &mockService{name: "service2"}

	sm.Register(service1)
	sm.Register(service2)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Start services
	err = sm.Start(ctx)
	assert.NoError(t, err)

	// Verify services were started
	assert.True(t, service1.started)
	assert.True(t, service2.started)

	// Stop services
	go func() {
		time.Sleep(100 * time.Millisecond)
		sm.Stop()
	}()

	sm.Wait()

	// Verify services were stopped
	assert.True(t, service1.stopped)
	assert.True(t, service2.stopped)
}

func TestShutdownManagerStartError(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	sm := NewShutdownManager(logger, 5*time.Second)

	service1 := &mockService{name: "service1"}
	service2 := &mockService{name: "service2", startError: errors.New("start failed")}

	sm.Register(service1)
	sm.Register(service2)

	ctx := context.Background()

	err = sm.Start(ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to start service service2")

	// service1 should have been started and then stopped due to service2 failure
	assert.True(t, service1.started)
	assert.True(t, service1.stopped)
	assert.False(t, service2.started)
}

func TestShutdownManagerHealthCheck(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	sm := NewShutdownManager(logger, 5*time.Second)

	service1 := &mockService{name: "service1", started: true}
	service2 := &mockService{name: "service2", started: true, healthError: errors.New("unhealthy")}

	sm.Register(service1)
	sm.Register(service2)

	ctx := context.Background()
	err = sm.HealthCheck(ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "service service2 health check failed")
}

func TestHTTPServerService(t *testing.T) {
	mockServer := &MockMonitoringServer{}
	service := NewHTTPServerService("http-server", mockServer)

	assert.Equal(t, "http-server", service.Name())

	ctx := context.Background()

	// Test start
	err := service.Start(ctx)
	assert.NoError(t, err)
	assert.True(t, mockServer.started)

	// Test health check
	err = service.HealthCheck(ctx)
	assert.NoError(t, err)

	// Test stop
	err = service.Stop(ctx)
	assert.NoError(t, err)
	assert.True(t, mockServer.stopped)
}

func TestDatabaseService(t *testing.T) {
	var checkCalled, closeCalled bool

	checkFn := func(ctx context.Context) error {
		checkCalled = true
		return nil
	}

	closeFn := func(ctx context.Context) error {
		closeCalled = true
		return nil
	}

	service := NewDatabaseService("database", checkFn, closeFn)
	assert.Equal(t, "database", service.Name())

	ctx := context.Background()

	// Test start
	err := service.Start(ctx)
	assert.NoError(t, err)
	assert.True(t, checkCalled)
	assert.True(t, service.started)

	// Test health check
	err = service.HealthCheck(ctx)
	assert.NoError(t, err)

	// Test stop
	err = service.Stop(ctx)
	assert.NoError(t, err)
	assert.True(t, closeCalled)
	assert.False(t, service.started)
}

func TestDatabaseServiceWithErrors(t *testing.T) {
	checkErr := errors.New("connection failed")
	closeErr := errors.New("close failed")

	checkFn := func(ctx context.Context) error {
		return checkErr
	}

	closeFn := func(ctx context.Context) error {
		return closeErr
	}

	service := NewDatabaseService("database", checkFn, closeFn)
	ctx := context.Background()

	// Test start error
	err := service.Start(ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "database connection check failed")

	// Force start for close test
	service.started = true

	// Test stop error
	err = service.Stop(ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "database close failed")
}

func TestBackgroundTaskService(t *testing.T) {
	var taskCalled, stopCalled bool
	var taskCtx context.Context
	var mu sync.Mutex

	taskFn := func(ctx context.Context) error {
		mu.Lock()
		taskCalled = true
		taskCtx = ctx
		mu.Unlock()
		<-ctx.Done() // Wait for cancellation
		return nil
	}

	stopFn := func(ctx context.Context) error {
		stopCalled = true
		return nil
	}

	service := NewBackgroundTaskService("background-task", taskFn, stopFn)
	assert.Equal(t, "background-task", service.Name())

	ctx := context.Background()

	// Test start
	err := service.Start(ctx)
	assert.NoError(t, err)
	assert.True(t, service.started)

	// Wait a bit for task to start
	time.Sleep(50 * time.Millisecond)

	mu.Lock()
	assert.True(t, taskCalled)
	assert.NotNil(t, taskCtx)
	mu.Unlock()

	// Test health check
	err = service.HealthCheck(ctx)
	assert.NoError(t, err)

	// Test stop
	err = service.Stop(ctx)
	assert.NoError(t, err)
	assert.True(t, stopCalled)
	assert.False(t, service.started)

	// Wait for task to finish
	time.Sleep(50 * time.Millisecond)
}

func TestApplication(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	app := NewApplication(logger)
	assert.NotNil(t, app)

	service := &mockService{name: "test-service"}
	app.RegisterService(service)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Start application
	err = app.Start(ctx)
	assert.NoError(t, err)
	assert.True(t, service.started)

	// Health check
	err = app.HealthCheck(ctx)
	assert.NoError(t, err)

	// Stop application
	go func() {
		time.Sleep(100 * time.Millisecond)
		app.Stop()
	}()

	app.Wait()
	assert.True(t, service.stopped)
}

func TestRunWithGracefulShutdown(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	var setupCalled bool
	setupFn := func(app *Application) error {
		setupCalled = true
		service := &mockService{name: "test-service"}
		app.RegisterService(service)

		// Stop the application after a short delay
		go func() {
			time.Sleep(100 * time.Millisecond)
			app.Stop()
		}()

		return nil
	}

	ctx := context.Background()
	err = RunWithGracefulShutdown(ctx, logger, setupFn)
	assert.NoError(t, err)
	assert.True(t, setupCalled)
}

func TestRunWithGracefulShutdownSetupError(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	setupErr := errors.New("setup failed")
	setupFn := func(app *Application) error {
		return setupErr
	}

	ctx := context.Background()
	err = RunWithGracefulShutdown(ctx, logger, setupFn)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "application setup failed")
}

// Mock implementations for testing

type mockService struct {
	name        string
	started     bool
	stopped     bool
	startError  error
	stopError   error
	healthError error
	mu          sync.RWMutex
}

func (m *mockService) Name() string {
	return m.name
}

func (m *mockService) Start(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.startError != nil {
		return m.startError
	}

	m.started = true
	return nil
}

func (m *mockService) Stop(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.stopError != nil {
		return m.stopError
	}

	m.stopped = true
	return nil
}

func (m *mockService) HealthCheck(ctx context.Context) error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.healthError != nil {
		return m.healthError
	}

	if !m.started {
		return errors.New("service not started")
	}

	return nil
}

type MockMonitoringServer struct {
	started bool
	stopped bool
	mu      sync.RWMutex
}

func (m *MockMonitoringServer) Name() string {
	return "mock-monitoring-server"
}

func (m *MockMonitoringServer) Start(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.started = true
	return nil
}

func (m *MockMonitoringServer) Stop(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stopped = true
	return nil
}

func (m *MockMonitoringServer) HealthCheck(ctx context.Context) error {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if !m.started {
		return fmt.Errorf("mock monitoring server not started")
	}
	return nil
}

// Benchmark tests

func BenchmarkShutdownManagerStartStop(b *testing.B) {
	logger, err := logging.NewLogger(nil)
	require.NoError(b, err)

	for i := 0; i < b.N; i++ {
		sm := NewShutdownManager(logger, 5*time.Second)

		for j := 0; j < 10; j++ {
			service := &mockService{name: "service"}
			sm.Register(service)
		}

		ctx := context.Background()
		sm.Start(ctx)
		sm.Stop()
		sm.Wait()
	}
}

func BenchmarkHealthCheck(b *testing.B) {
	logger, err := logging.NewLogger(nil)
	require.NoError(b, err)

	sm := NewShutdownManager(logger, 5*time.Second)

	for i := 0; i < 100; i++ {
		service := &mockService{name: "service", started: true}
		sm.Register(service)
	}

	ctx := context.Background()

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		sm.HealthCheck(ctx)
	}
}
