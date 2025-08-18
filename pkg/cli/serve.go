package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/swartisan/gopherevals/pkg/server"
)

var (
	serverPort int
)

// serveCmd represents the serve command
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the web dashboard server",
	Long: `Start the web dashboard server for viewing evaluation results,
managing configurations, and monitoring evaluation runs in real-time.
The dashboard provides a web interface for the GopherEvals framework.`,
	Aliases: []string{"dashboard", "web"},
	Example: `  # Start dashboard on default port (8080)
  gopherevals serve

  # Start dashboard on custom port
  gopherevals serve --port 3000`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return app.serveDashboardCobra(serverPort)
	},
}

func init() {
	serveCmd.Flags().IntVarP(&serverPort, "port", "p", 8080, "Port to run server on")
}

// serveDashboardCobra starts the dashboard server using Cobra
func (app *App) serveDashboardCobra(port int) error {
	app.formatter.Header("GopherEvals Dashboard")
	app.formatter.Info(fmt.Sprintf("Starting dashboard server on port %d...", port))

	// Create and start server
	server, err := server.NewDashboardServer(port)
	if err != nil {
		app.formatter.Error(fmt.Sprintf("Failed to create dashboard server: %v", err))
		return err
	}

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle interrupt signal
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		app.formatter.Info("\nShutting down dashboard server...")
		cancel()
	}()

	app.formatter.Success(fmt.Sprintf("Dashboard available at http://localhost:%d", port))
	app.formatter.Info("Press Ctrl+C to stop the server")

	// Start server (blocks until context is cancelled)
	if err := server.Start(ctx); err != nil {
		app.formatter.Error(fmt.Sprintf("Server error: %v", err))
		return err
	}

	app.formatter.Success("Dashboard server stopped")
	return nil
}