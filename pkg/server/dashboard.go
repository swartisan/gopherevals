package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/swartisan/gopherevals/pkg/experiments"
	"github.com/swartisan/gopherevals/pkg/results"
)

// DashboardServer provides web interface for evaluation results
type DashboardServer struct {
	server         *http.Server
	resultsManager *results.Manager
	tracker        *experiments.ExperimentTracker
	port           int
}

// NewDashboardServer creates a new dashboard server
func NewDashboardServer(port int) (*DashboardServer, error) {
	// Initialize results manager
	resultsManager, err := results.NewManager()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize results manager: %w", err)
	}

	// Get experiment tracker from results manager
	tracker := resultsManager.GetExperimentTracker()

	return &DashboardServer{
		resultsManager: resultsManager,
		tracker:        tracker,
		port:           port,
	}, nil
}

// Start starts the dashboard server
func (ds *DashboardServer) Start(ctx context.Context) error {
	mux := http.NewServeMux()

	// API endpoints
	mux.HandleFunc("/api/results", ds.handleAPIResults)
	mux.HandleFunc("/api/results/", ds.handleAPIResult)
	mux.HandleFunc("/api/compare", ds.handleAPICompare)
	mux.HandleFunc("/api/experiments", ds.handleAPIExperiments)
	mux.HandleFunc("/api/health", ds.handleHealth)

	// Web UI endpoints
	mux.HandleFunc("/", ds.handleIndex)
	mux.HandleFunc("/results", ds.handleResults)
	mux.HandleFunc("/compare", ds.handleCompare)
	mux.HandleFunc("/experiments", ds.handleExperiments)

	// Static assets (embedded CSS/JS)
	mux.HandleFunc("/static/", ds.handleStatic)

	ds.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", ds.port),
		Handler: mux,
	}

	// Start server in goroutine
	go func() {
		if err := ds.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "Dashboard server error: %v\n", err)
		}
	}()

	fmt.Printf("Dashboard server started at http://localhost:%d\n", ds.port)

	// Wait for context cancellation
	<-ctx.Done()

	// Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return ds.server.Shutdown(shutdownCtx)
}

// Stop stops the dashboard server
func (ds *DashboardServer) Stop() error {
	if ds.server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return ds.server.Shutdown(ctx)
	}
	return nil
}

// API Handlers

func (ds *DashboardServer) handleAPIResults(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	results, err := ds.resultsManager.ListResults()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to list results: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

func (ds *DashboardServer) handleAPIResult(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract filename from path
	filename := filepath.Base(r.URL.Path)
	if filename == "" {
		http.Error(w, "Result filename required", http.StatusBadRequest)
		return
	}

	// Build full path
	homeDir, _ := os.UserHomeDir()
	resultPath := filepath.Join(homeDir, ".gopherevals", "results", filename)

	// Load result
	run, err := ds.resultsManager.LoadRunResult(resultPath)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to load result: %v", err), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(run)
}

func (ds *DashboardServer) handleAPICompare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		Paths []string `json:"paths"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if len(request.Paths) < 2 {
		http.Error(w, "At least 2 paths required for comparison", http.StatusBadRequest)
		return
	}

	comparison, err := ds.resultsManager.CompareRuns(r.Context(), request.Paths)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to compare: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(comparison)
}

func (ds *DashboardServer) handleAPIExperiments(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// List experiments from tracker
	experiments, err := ds.tracker.ListExperiments(r.Context(), experiments.ExperimentFilters{})
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to list experiments: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(experiments)
}

func (ds *DashboardServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
	})
}

// Web UI Handlers

func (ds *DashboardServer) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>GopherEvals Dashboard</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; background: #f5f5f5; }
        .header { background: #2c3e50; color: white; padding: 20px; }
        .header h1 { font-size: 24px; }
        .nav { background: #34495e; padding: 0 20px; }
        .nav ul { list-style: none; display: flex; }
        .nav li { margin-right: 20px; }
        .nav a { color: white; text-decoration: none; display: block; padding: 15px 0; }
        .nav a:hover { color: #3498db; }
        .container { max-width: 1200px; margin: 20px auto; padding: 0 20px; }
        .card { background: white; border-radius: 8px; padding: 20px; margin-bottom: 20px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        .stats { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 20px; margin-bottom: 30px; }
        .stat-card { background: white; border-radius: 8px; padding: 20px; text-align: center; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        .stat-value { font-size: 36px; font-weight: bold; color: #2c3e50; }
        .stat-label { color: #7f8c8d; margin-top: 5px; }
    </style>
</head>
<body>
    <div class="header">
        <h1>GopherEvals Dashboard</h1>
    </div>
    <nav class="nav">
        <ul>
            <li><a href="/">Overview</a></li>
            <li><a href="/results">Results</a></li>
            <li><a href="/compare">Compare</a></li>
            <li><a href="/experiments">Experiments</a></li>
        </ul>
    </nav>
    <div class="container">
        <div class="stats" id="stats"></div>
        <div class="card">
            <h2>Recent Evaluations</h2>
            <div id="recent-results"></div>
        </div>
    </div>
    <script>
        async function loadDashboard() {
            try {
                const response = await fetch('/api/results');
                const results = await response.json();
                
                // Update stats
                const stats = document.getElementById('stats');
                const totalRuns = results.length;
                const avgPassRate = results.reduce((sum, r) => sum + r.pass_rate, 0) / results.length * 100 || 0;
                
                stats.innerHTML = ` + "`" + `
                    <div class="stat-card">
                        <div class="stat-value">${totalRuns}</div>
                        <div class="stat-label">Total Runs</div>
                    </div>
                    <div class="stat-card">
                        <div class="stat-value">${avgPassRate.toFixed(1)}%</div>
                        <div class="stat-label">Avg Pass Rate</div>
                    </div>
                ` + "`" + `;
                
                // Update recent results
                const recentDiv = document.getElementById('recent-results');
                if (results.length === 0) {
                    recentDiv.innerHTML = '<p>No evaluation results yet.</p>';
                } else {
                    const table = ` + "`" + `
                        <table style="width: 100%; margin-top: 15px;">
                            <thead>
                                <tr style="text-align: left; border-bottom: 2px solid #ecf0f1;">
                                    <th style="padding: 10px;">Run ID</th>
                                    <th style="padding: 10px;">Model</th>
                                    <th style="padding: 10px;">Dataset</th>
                                    <th style="padding: 10px;">Pass Rate</th>
                                    <th style="padding: 10px;">Time</th>
                                </tr>
                            </thead>
                            <tbody>
                                ${results.slice(0, 10).map(r => ` + "`" + `
                                    <tr style="border-bottom: 1px solid #ecf0f1;">
                                        <td style="padding: 10px;">${r.run_id.substring(0, 8)}</td>
                                        <td style="padding: 10px;">${r.model_name}</td>
                                        <td style="padding: 10px;">${r.dataset}</td>
                                        <td style="padding: 10px;">${(r.pass_rate * 100).toFixed(1)}%</td>
                                        <td style="padding: 10px;">${new Date(r.timestamp).toLocaleDateString()}</td>
                                    </tr>
                                ` + "`" + `).join('')}
                            </tbody>
                        </table>
                    ` + "`" + `;
                    recentDiv.innerHTML = table;
                }
            } catch (error) {
                console.error('Failed to load dashboard:', error);
            }
        }
        
        loadDashboard();
        setInterval(loadDashboard, 30000); // Refresh every 30 seconds
    </script>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

func (ds *DashboardServer) handleResults(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Results - GopherEvals Dashboard</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; background: #f5f5f5; }
        .header { background: #2c3e50; color: white; padding: 20px; }
        .header h1 { font-size: 24px; }
        .nav { background: #34495e; padding: 0 20px; }
        .nav ul { list-style: none; display: flex; }
        .nav li { margin-right: 20px; }
        .nav a { color: white; text-decoration: none; display: block; padding: 15px 0; }
        .nav a:hover, .nav a.active { color: #3498db; }
        .container { max-width: 1200px; margin: 20px auto; padding: 0 20px; }
        .card { background: white; border-radius: 8px; padding: 20px; margin-bottom: 20px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        table { width: 100%; border-collapse: collapse; }
        th, td { padding: 12px; text-align: left; border-bottom: 1px solid #ecf0f1; }
        th { background: #f8f9fa; font-weight: 600; }
        tr:hover { background: #f8f9fa; }
        .btn { background: #3498db; color: white; padding: 8px 16px; border: none; border-radius: 4px; cursor: pointer; text-decoration: none; display: inline-block; }
        .btn:hover { background: #2980b9; }
    </style>
</head>
<body>
    <div class="header">
        <h1>GopherEvals Dashboard</h1>
    </div>
    <nav class="nav">
        <ul>
            <li><a href="/">Overview</a></li>
            <li><a href="/results" class="active">Results</a></li>
            <li><a href="/compare">Compare</a></li>
            <li><a href="/experiments">Experiments</a></li>
        </ul>
    </nav>
    <div class="container">
        <div class="card">
            <h2>Evaluation Results</h2>
            <div id="results-table" style="margin-top: 20px;"></div>
        </div>
    </div>
    <script>
        async function loadResults() {
            try {
                const response = await fetch('/api/results');
                const results = await response.json();
                
                const tableDiv = document.getElementById('results-table');
                if (results.length === 0) {
                    tableDiv.innerHTML = '<p>No evaluation results found.</p>';
                    return;
                }
                
                const table = ` + "`" + `
                    <table>
                        <thead>
                            <tr>
                                <th>Run ID</th>
                                <th>Model</th>
                                <th>Dataset</th>
                                <th>Test Cases</th>
                                <th>Pass Rate</th>
                                <th>Timestamp</th>
                                <th>Actions</th>
                            </tr>
                        </thead>
                        <tbody>
                            ${results.map(r => ` + "`" + `
                                <tr>
                                    <td><code>${r.run_id.substring(0, 8)}</code></td>
                                    <td>${r.model_name}</td>
                                    <td>${r.dataset}</td>
                                    <td>${r.test_cases}</td>
                                    <td><strong>${(r.pass_rate * 100).toFixed(1)}%</strong></td>
                                    <td>${new Date(r.timestamp).toLocaleString()}</td>
                                    <td>
                                        <button class="btn" onclick="viewResult('${r.filename}')">View</button>
                                    </td>
                                </tr>
                            ` + "`" + `).join('')}
                        </tbody>
                    </table>
                ` + "`" + `;
                tableDiv.innerHTML = table;
            } catch (error) {
                console.error('Failed to load results:', error);
                document.getElementById('results-table').innerHTML = '<p>Error loading results.</p>';
            }
        }
        
        async function viewResult(filename) {
            try {
                const response = await fetch(` + "`" + `/api/results/${filename}` + "`" + `);
                const result = await response.json();
                
                // For now, just show in console - could open modal or new page
                console.log('Result details:', result);
                alert(` + "`" + `Result loaded! Check console for details.\nRun ID: ${result.id}\nModel: ${result.model_name}\nPassed: ${result.summary.passed_test_cases}/${result.summary.total_test_cases}` + "`" + `);
            } catch (error) {
                console.error('Failed to load result:', error);
                alert('Failed to load result details');
            }
        }
        
        loadResults();
    </script>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

func (ds *DashboardServer) handleCompare(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Compare - GopherEvals Dashboard</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; background: #f5f5f5; }
        .header { background: #2c3e50; color: white; padding: 20px; }
        .header h1 { font-size: 24px; }
        .nav { background: #34495e; padding: 0 20px; }
        .nav ul { list-style: none; display: flex; }
        .nav li { margin-right: 20px; }
        .nav a { color: white; text-decoration: none; display: block; padding: 15px 0; }
        .nav a:hover, .nav a.active { color: #3498db; }
        .container { max-width: 1200px; margin: 20px auto; padding: 0 20px; }
        .card { background: white; border-radius: 8px; padding: 20px; margin-bottom: 20px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        .selection { margin: 20px 0; }
        .selection label { display: block; margin-bottom: 5px; font-weight: 600; }
        .selection select { width: 100%; padding: 8px; border: 1px solid #ddd; border-radius: 4px; }
        .btn { background: #3498db; color: white; padding: 10px 20px; border: none; border-radius: 4px; cursor: pointer; margin-top: 10px; }
        .btn:hover { background: #2980b9; }
        .comparison-result { margin-top: 30px; }
        .metric-row { display: flex; justify-content: space-between; padding: 10px; border-bottom: 1px solid #ecf0f1; }
        .metric-name { font-weight: 600; }
    </style>
</head>
<body>
    <div class="header">
        <h1>GopherEvals Dashboard</h1>
    </div>
    <nav class="nav">
        <ul>
            <li><a href="/">Overview</a></li>
            <li><a href="/results">Results</a></li>
            <li><a href="/compare" class="active">Compare</a></li>
            <li><a href="/experiments">Experiments</a></li>
        </ul>
    </nav>
    <div class="container">
        <div class="card">
            <h2>Compare Evaluation Runs</h2>
            <div class="selection">
                <label>Select runs to compare (hold Ctrl/Cmd to select multiple):</label>
                <select id="run-select" multiple size="10" style="height: 200px;">
                </select>
                <button class="btn" onclick="compareRuns()">Compare Selected Runs</button>
            </div>
            <div id="comparison-result" class="comparison-result"></div>
        </div>
    </div>
    <script>
        let allResults = [];
        
        async function loadRuns() {
            try {
                const response = await fetch('/api/results');
                allResults = await response.json();
                
                const select = document.getElementById('run-select');
                select.innerHTML = allResults.map(r => ` + "`" + `
                    <option value="${r.path}">
                        ${r.run_id.substring(0, 8)} - ${r.model_name} - ${r.dataset} - ${(r.pass_rate * 100).toFixed(1)}%
                    </option>
                ` + "`" + `).join('');
            } catch (error) {
                console.error('Failed to load runs:', error);
            }
        }
        
        async function compareRuns() {
            const select = document.getElementById('run-select');
            const selected = Array.from(select.selectedOptions).map(opt => opt.value);
            
            if (selected.length < 2) {
                alert('Please select at least 2 runs to compare');
                return;
            }
            
            try {
                const response = await fetch('/api/compare', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ paths: selected })
                });
                
                const comparison = await response.json();
                displayComparison(comparison);
            } catch (error) {
                console.error('Failed to compare runs:', error);
                alert('Failed to compare runs');
            }
        }
        
        function displayComparison(comparison) {
            const resultDiv = document.getElementById('comparison-result');
            
            let html = ` + "`" + `
                <h3>Comparison Results</h3>
                <div style="margin: 20px 0;">
                    <p><strong>Models:</strong> ${comparison.models.join(', ')}</p>
                    <p><strong>Datasets:</strong> ${comparison.datasets.join(', ')}</p>
                    <p><strong>Best Run:</strong> ${comparison.best_run.substring(0, 8)}</p>
                </div>
                <h4>Metrics Comparison</h4>
            ` + "`" + `;
            
            for (const [metric, data] of Object.entries(comparison.metrics)) {
                html += ` + "`" + `
                    <div class="metric-row">
                        <span class="metric-name">${metric}</span>
                        <span>
                            Mean: ${data.mean.toFixed(3)}, 
                            StdDev: ${data.std_dev.toFixed(3)}, 
                            Range: [${data.min.toFixed(3)}, ${data.max.toFixed(3)}]
                        </span>
                    </div>
                ` + "`" + `;
            }
            
            html += ` + "`" + `<div style="margin-top: 20px; padding: 15px; background: #f8f9fa; border-radius: 4px;">
                <strong>Summary:</strong> ${comparison.summary}
            </div>` + "`" + `;
            
            resultDiv.innerHTML = html;
        }
        
        loadRuns();
    </script>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

func (ds *DashboardServer) handleExperiments(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Experiments - GopherEvals Dashboard</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; background: #f5f5f5; }
        .header { background: #2c3e50; color: white; padding: 20px; }
        .header h1 { font-size: 24px; }
        .nav { background: #34495e; padding: 0 20px; }
        .nav ul { list-style: none; display: flex; }
        .nav li { margin-right: 20px; }
        .nav a { color: white; text-decoration: none; display: block; padding: 15px 0; }
        .nav a:hover, .nav a.active { color: #3498db; }
        .container { max-width: 1200px; margin: 20px auto; padding: 0 20px; }
        .card { background: white; border-radius: 8px; padding: 20px; margin-bottom: 20px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        .experiment { border: 1px solid #ecf0f1; border-radius: 4px; padding: 15px; margin-bottom: 15px; }
        .experiment h3 { color: #2c3e50; margin-bottom: 10px; }
        .experiment-meta { color: #7f8c8d; font-size: 14px; }
        .status { display: inline-block; padding: 2px 8px; border-radius: 3px; font-size: 12px; font-weight: 600; }
        .status.active { background: #27ae60; color: white; }
        .status.completed { background: #3498db; color: white; }
        .status.failed { background: #e74c3c; color: white; }
    </style>
</head>
<body>
    <div class="header">
        <h1>GopherEvals Dashboard</h1>
    </div>
    <nav class="nav">
        <ul>
            <li><a href="/">Overview</a></li>
            <li><a href="/results">Results</a></li>
            <li><a href="/compare">Compare</a></li>
            <li><a href="/experiments" class="active">Experiments</a></li>
        </ul>
    </nav>
    <div class="container">
        <div class="card">
            <h2>Experiments</h2>
            <div id="experiments-list" style="margin-top: 20px;"></div>
        </div>
    </div>
    <script>
        async function loadExperiments() {
            try {
                const response = await fetch('/api/experiments');
                const experiments = await response.json();
                
                const listDiv = document.getElementById('experiments-list');
                
                if (!experiments || experiments.length === 0) {
                    listDiv.innerHTML = '<p>No experiments found.</p>';
                    return;
                }
                
                const html = experiments.map(exp => ` + "`" + `
                    <div class="experiment">
                        <h3>${exp.name} <span class="status ${exp.status.toLowerCase()}">${exp.status}</span></h3>
                        <p>${exp.description || 'No description'}</p>
                        <div class="experiment-meta">
                            <p>Created: ${new Date(exp.created_at).toLocaleString()}</p>
                            <p>Runs: ${exp.run_count}</p>
                            ${exp.tags && exp.tags.length > 0 ? ` + "`" + `<p>Tags: ${exp.tags.join(', ')}</p>` + "`" + ` : ''}
                        </div>
                    </div>
                ` + "`" + `).join('');
                
                listDiv.innerHTML = html;
            } catch (error) {
                console.error('Failed to load experiments:', error);
                document.getElementById('experiments-list').innerHTML = '<p>Error loading experiments.</p>';
            }
        }
        
        loadExperiments();
    </script>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

func (ds *DashboardServer) handleStatic(w http.ResponseWriter, r *http.Request) {
	// For now, we're embedding CSS/JS inline
	// This handler is for future static asset serving
	http.NotFound(w, r)
}

// DashboardConfig represents dashboard configuration
type DashboardConfig struct {
	Port           int    `json:"port" yaml:"port"`
	Host           string `json:"host" yaml:"host"`
	EnableMetrics  bool   `json:"enable_metrics" yaml:"enable_metrics"`
	EnableTracing  bool   `json:"enable_tracing" yaml:"enable_tracing"`
	Authentication bool   `json:"authentication" yaml:"authentication"`
}