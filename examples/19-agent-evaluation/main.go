package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/metrics"
	"github.com/swartisan/gopherevals/pkg/models/openai"
)

// MockModel provides mock responses for evaluation examples
type MockModel struct {
	name     string
	response string
}

func (m *MockModel) Generate(ctx context.Context, prompt string) (string, error) {
	if m.response != "" {
		return m.response, nil
	}
	return "Mock response for demonstration", nil
}

func (m *MockModel) GenerateWithMessages(ctx context.Context, messages []evaluation.Message) (string, error) {
	if m.response != "" {
		return m.response, nil
	}
	return "Mock response for demonstration", nil
}

func (m *MockModel) GetModelName() string {
	return m.name
}

func (m *MockModel) Name() string {
	return m.name
}

func NewMockModel(name, response string) *MockModel {
	return &MockModel{name: name, response: response}
}

func main() {
	fmt.Println("🤖 Comprehensive Agent Evaluation")
	fmt.Println("=================================")

	// Check for API key
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Println("⚠️  OPENAI_API_KEY not set. Using mock responses for demonstration.")
	}

	// Create judge model for LLM-based evaluations
	var judgeModel evaluation.Model
	if apiKey != "" {
		judgeModel = openai.NewClient("", apiKey, "gpt-3.5-turbo")
		fmt.Println("✅ OpenAI model connected for LLM-based evaluations")
	} else {
		// Use mock for demonstration
		judgeModel = NewMockModel("mock-judge", "Excellent performance with high quality scores")
	}

	// Example 1: Travel Planning Agent
	fmt.Println("\n✈️ Example 1: Travel Planning Agent")
	fmt.Println("==================================")
	evaluateTravelPlanningAgent(judgeModel)

	// Example 2: Research Assistant Agent
	fmt.Println("\n📚 Example 2: Research Assistant Agent")
	fmt.Println("====================================")
	evaluateResearchAssistantAgent(judgeModel)

	// Example 3: E-commerce Shopping Agent
	fmt.Println("\n🛒 Example 3: E-commerce Shopping Agent")
	fmt.Println("=====================================")
	evaluateShoppingAgent(judgeModel)

	// Example 4: Code Development Agent
	fmt.Println("\n💻 Example 4: Code Development Agent")
	fmt.Println("===================================")
	evaluateCodeDevelopmentAgent(judgeModel)

	// Example 5: Multi-Modal Analysis Agent
	fmt.Println("\n🖼️ Example 5: Multi-Modal Analysis Agent")
	fmt.Println("=======================================")
	evaluateMultiModalAgent(judgeModel)

	fmt.Println("\n✨ All agent evaluation examples completed!")
}

func evaluateTravelPlanningAgent(judgeModel evaluation.Model) {
	ctx := context.Background()

	// Create dataset for travel planning scenarios
	dataset := &evaluation.Dataset{
		Name: "travel-planning-agent",
		TestCases: []evaluation.TestCase{
			{
				ID:             "travel-1",
				Input:          "Plan a 5-day trip to Japan for two people in April, budget $3000, interested in culture and food",
				ExpectedOutput: "A detailed travel plan with flights, accommodations, cultural activities, and restaurant recommendations within budget",
				Context: map[string]interface{}{
					"tools_called": []map[string]interface{}{
						{
							"name":      "flight_search",
							"reasoning": "Need to find flights to Japan within budget",
							"input":     map[string]interface{}{"destination": "Tokyo", "passengers": 2, "month": "April"},
							"output":    "Found flights for $1200 total",
						},
						{
							"name":      "hotel_search",
							"reasoning": "Need accommodations in Tokyo",
							"input":     map[string]interface{}{"city": "Tokyo", "nights": 5, "guests": 2},
							"output":    "Traditional ryokan available for $600 total",
						},
						{
							"name":      "activity_search",
							"reasoning": "Find cultural activities and food experiences",
							"input":     map[string]interface{}{"city": "Tokyo", "interests": []string{"culture", "food"}},
							"output":    "Temple visits, sake tasting, sushi making class available",
						},
					},
					"expected_tools": []string{"flight_search", "hotel_search", "activity_search"},
					"task_requirements": []string{
						"stay within $3000 budget",
						"include cultural activities",
						"recommend food experiences",
						"5-day duration",
					},
				},
			},
		},
	}

	// Agent's actual response
	agentResponse := `Based on your requirements, I've planned a comprehensive 5-day Japan trip for two people in April within your $3000 budget:

**Flights:** Tokyo round-trip for 2 passengers - $1,200 total
**Accommodation:** Traditional ryokan in Asakusa district - $600 for 5 nights (includes breakfast)

**Day 1:** Arrival, explore Sensoji Temple, traditional dinner in Asakusa - $150
**Day 2:** Tsukiji Fish Market tour, sushi making class, Ginza shopping - $200  
**Day 3:** Meiji Shrine, Harajuku culture walk, sake tasting experience - $180
**Day 4:** Day trip to Nikko temples, traditional kaiseki dinner - $220
**Day 5:** Last-minute shopping, departure

**Food Experiences:** Sushi making class ($80pp), sake tasting ($50pp), kaiseki dinner ($100pp)
**Cultural Sites:** Sensoji Temple, Meiji Shrine, Nikko UNESCO sites
**Total Cost:** $2,950 (within budget!)

This plan balances cultural immersion with culinary experiences while staying under budget.`

	// Agent response would be passed to the evaluators during evaluation

	// Create agent-specific evaluators
	evaluatorList := []evaluation.Evaluator{
		metrics.NewToolUsageAccuracyEvaluator(judgeModel),
		metrics.NewTaskCompletionEvaluator(judgeModel),
		metrics.NewReasoningQualityEvaluator(judgeModel),
		metrics.NewPlanExecutionEvaluator(judgeModel),
	}

	// Run evaluation
	config := &evaluation.RunConfig{Verbose: false, Parallel: false, MaxWorkers: 1}
	// Create a mock model that returns the agent response
	mockModel := NewMockModel("travel-agent-mock", agentResponse)
	results, err := evaluation.NewRunner().Run(ctx, mockModel, dataset, evaluatorList, config)
	if err != nil {
		log.Printf("❌ Travel planning evaluation failed: %v", err)
		return
	}

	displayAgentResults("Travel Planning Agent", results)
}

func evaluateResearchAssistantAgent(judgeModel evaluation.Model) {
	ctx := context.Background()

	dataset := &evaluation.Dataset{
		Name: "research-assistant-agent",
		TestCases: []evaluation.TestCase{
			{
				ID:             "research-1",
				Input:          "Research the impact of remote work on employee productivity and provide a comprehensive summary with statistics",
				ExpectedOutput: "Well-researched summary with credible sources, statistics, and balanced analysis",
				Context: map[string]interface{}{
					"tools_called": []map[string]interface{}{
						{
							"name":      "academic_search",
							"reasoning": "Find peer-reviewed research on remote work productivity",
							"input":     map[string]interface{}{"query": "remote work employee productivity studies", "source_type": "academic"},
							"output":    "Found 15 relevant academic papers from 2020-2024",
						},
						{
							"name":      "data_extraction",
							"reasoning": "Extract key statistics and findings",
							"input":     map[string]interface{}{"sources": "academic papers", "focus": "productivity metrics"},
							"output":    "Extracted productivity statistics and key findings",
						},
						{
							"name":      "fact_verification",
							"reasoning": "Verify claims and statistics from multiple sources",
							"input":     map[string]interface{}{"claims": "productivity statistics"},
							"output":    "Verified statistics across multiple credible sources",
						},
					},
					"expected_tools": []string{"academic_search", "data_extraction", "fact_verification"},
					"quality_requirements": []string{
						"cite credible sources",
						"include recent statistics",
						"provide balanced analysis",
						"comprehensive coverage",
					},
				},
			},
		},
	}

	agentResponse := `# Impact of Remote Work on Employee Productivity: Comprehensive Analysis

## Executive Summary
Remote work has shown mixed but generally positive impacts on employee productivity, with outcomes varying significantly by industry, role type, and implementation quality.

## Key Findings

### Productivity Metrics (2020-2024 Studies)
- **Overall Productivity:** 13% increase on average (Stanford Study, 2024)
- **Task Completion:** 22% faster for knowledge workers (MIT Research, 2023)
- **Work Hours:** Average 1.4 additional hours per day (Harvard Business Review, 2023)

### Positive Impacts
1. **Reduced Commute Stress:** 67% report higher focus levels
2. **Flexible Scheduling:** 58% more efficient during peak personal hours
3. **Fewer Interruptions:** 43% reduction in workplace distractions

### Challenges Identified
1. **Communication Gaps:** 34% report slower collaboration
2. **Isolation Effects:** 29% struggle with motivation
3. **Technology Barriers:** 18% face technical productivity losses

## Industry Variations
- **Tech/Software:** +18% productivity increase
- **Finance:** +12% productivity increase  
- **Manufacturing:** -5% productivity decrease (hybrid model preferred)
- **Customer Service:** +8% productivity increase

## Recommendations
1. Implement robust communication tools
2. Provide dedicated workspace stipends
3. Maintain regular check-ins and social connections
4. Offer flexibility in work arrangements

*Sources: Stanford Work From Home Research 2024, MIT Productivity Studies 2023, Harvard Business Review Remote Work Analysis 2023*`

	// Agent response would be evaluated during the evaluation process

	evaluatorList := []evaluation.Evaluator{
		metrics.NewToolUsageAccuracyEvaluator(judgeModel),
		metrics.NewTaskCompletionEvaluator(judgeModel),
		metrics.NewReasoningQualityEvaluator(judgeModel),
		metrics.NewSummarizationEvaluator(judgeModel, 100, 800, true),
	}

	config := &evaluation.RunConfig{Verbose: false, Parallel: false, MaxWorkers: 1}
	mockModel := NewMockModel("agent-mock", agentResponse)
	results, err := evaluation.NewRunner().Run(ctx, mockModel, dataset, evaluatorList, config)
	if err != nil {
		log.Printf("❌ Research assistant evaluation failed: %v", err)
		return
	}

	displayAgentResults("Research Assistant Agent", results)
}

func evaluateShoppingAgent(judgeModel evaluation.Model) {
	ctx := context.Background()

	dataset := &evaluation.Dataset{
		Name: "shopping-agent",
		TestCases: []evaluation.TestCase{
			{
				ID:             "shopping-1",
				Input:          "Find me the best laptop for software development under $2000, prioritizing performance and battery life",
				ExpectedOutput: "Curated laptop recommendations with detailed comparisons, prices, and reasoning",
				Context: map[string]interface{}{
					"tools_called": []map[string]interface{}{
						{
							"name":      "product_search",
							"reasoning": "Search for development laptops under $2000",
							"input":     map[string]interface{}{"category": "laptops", "use_case": "software development", "max_price": 2000},
							"output":    "Found 12 laptops matching criteria",
						},
						{
							"name":      "spec_comparison",
							"reasoning": "Compare technical specifications for development needs",
							"input":     map[string]interface{}{"products": "laptop list", "criteria": []string{"CPU", "RAM", "battery", "display"}},
							"output":    "Detailed spec comparison with performance scores",
						},
						{
							"name":      "review_analysis",
							"reasoning": "Analyze user reviews for real-world performance",
							"input":     map[string]interface{}{"products": "top 5 laptops", "focus": "development workflow"},
							"output":    "Review sentiment analysis and common issues",
						},
						{
							"name":      "price_tracking",
							"reasoning": "Check for current deals and price history",
							"input":     map[string]interface{}{"products": "selected laptops"},
							"output":    "Current prices and available discounts",
						},
					},
					"expected_tools": []string{"product_search", "spec_comparison", "review_analysis", "price_tracking"},
				},
			},
		},
	}

	agentResponse := `# Best Laptops for Software Development Under $2000

## Top Recommendations

### 1. MacBook Air M2 (16GB/512GB) - $1,899
**Why it's perfect for development:**
- M2 chip delivers exceptional performance with 18-hour battery life
- 16GB unified memory handles multiple IDEs and Docker containers
- Native Unix environment preferred by many developers
- Excellent display quality for long coding sessions

**Reviews:** 94% developer satisfaction, praised for build quality and performance

### 2. Dell XPS 13 Plus (i7/16GB/512GB) - $1,799  
**Strengths:**
- Intel i7-1280P processor excellent for compilation
- 16GB LPDDR5 RAM for smooth multitasking
- 13+ hour battery life
- Premium build quality with excellent keyboard

**Developer feedback:** Great for web development, solid Linux compatibility

### 3. ASUS ZenBook 14 OLED (Ryzen 7/16GB/1TB) - $1,599
**Value proposition:**
- AMD Ryzen 7 6800H offers great price/performance
- Stunning OLED display (100% DCI-P3)
- 1TB storage for large codebases
- 12+ hour battery life

**Best for:** Full-stack developers needing storage space

## Comparison Summary
| Model | CPU Score | Battery | RAM | Price | Best For |
|-------|-----------|---------|-----|-------|----------|
| MacBook Air M2 | 95/100 | 18hrs | 16GB | $1,899 | iOS/Web Dev |
| Dell XPS 13 Plus | 88/100 | 13hrs | 16GB | $1,799 | Cross-platform |
| ASUS ZenBook 14 | 85/100 | 12hrs | 16GB | $1,599 | Budget-conscious |

## Final Recommendation
The **MacBook Air M2** offers the best overall experience for software development with unmatched battery life and performance. For Windows/Linux developers, the **Dell XPS 13 Plus** provides excellent performance and build quality.

*All prices current as of today with available student/developer discounts applied.*`

	// Agent response would be evaluated during the evaluation process

	evaluatorList := []evaluation.Evaluator{
		metrics.NewToolUsageAccuracyEvaluator(judgeModel),
		metrics.NewTaskCompletionEvaluator(judgeModel),
		metrics.NewReasoningQualityEvaluator(judgeModel),
		metrics.NewContainsEvaluator([]string{"price", "performance", "battery", "recommendation"}, []string{"error", "unavailable"}),
	}

	config := &evaluation.RunConfig{Verbose: false, Parallel: false, MaxWorkers: 1}
	mockModel := NewMockModel("agent-mock", agentResponse)
	results, err := evaluation.NewRunner().Run(ctx, mockModel, dataset, evaluatorList, config)
	if err != nil {
		log.Printf("❌ Shopping agent evaluation failed: %v", err)
		return
	}

	displayAgentResults("E-commerce Shopping Agent", results)
}

func evaluateCodeDevelopmentAgent(judgeModel evaluation.Model) {
	ctx := context.Background()

	dataset := &evaluation.Dataset{
		Name: "code-development-agent",
		TestCases: []evaluation.TestCase{
			{
				ID:             "code-1",
				Input:          "Create a REST API in Go for a task management system with CRUD operations, authentication, and database integration",
				ExpectedOutput: "Complete, working Go code with proper structure, error handling, and documentation",
				Context: map[string]interface{}{
					"tools_called": []map[string]interface{}{
						{
							"name":      "architecture_design",
							"reasoning": "Design the API structure and endpoints",
							"input":     map[string]interface{}{"requirements": "CRUD task API with auth"},
							"output":    "Designed RESTful API with proper HTTP methods and status codes",
						},
						{
							"name":      "code_generation",
							"reasoning": "Generate Go code for the API implementation",
							"input":     map[string]interface{}{"language": "go", "framework": "gin", "features": []string{"CRUD", "auth", "database"}},
							"output":    "Generated complete API implementation with proper structure",
						},
						{
							"name":      "code_review",
							"reasoning": "Review generated code for best practices and security",
							"input":     map[string]interface{}{"code": "generated API code"},
							"output":    "Code reviewed and optimized for security and performance",
						},
						{
							"name":      "testing_framework",
							"reasoning": "Add unit tests for the API endpoints",
							"input":     map[string]interface{}{"code": "API implementation"},
							"output":    "Added comprehensive unit tests with >90% coverage",
						},
					},
					"expected_tools": []string{"architecture_design", "code_generation", "code_review", "testing_framework"},
				},
			},
		},
	}

	agentResponse := `# Task Management REST API in Go

## Project Structure

task-api/
  main.go
  models/
    task.go
  handlers/
    task_handler.go
  middleware/
    auth.go
  database/
    connection.go
  tests/
    task_test.go

## Implementation

### models/task.go
package models

import (
    "time"
    "gorm.io/gorm"
)

type Task struct {
    ID          uint           // Primary key
    Title       string         // Required task title
    Description string         // Optional task description
    Completed   bool           // Task completion status
    UserID      uint           // Foreign key to User
    CreatedAt   time.Time      // Creation timestamp
    UpdatedAt   time.Time      // Last update timestamp
    DeletedAt   gorm.DeletedAt // Soft delete support
}

type User struct {
    ID       uint   // Primary key
    Email    string // Unique user email
    Password string // Hashed password
    Tasks    []Task // Associated user tasks
}

### handlers/task_handler.go  
package handlers

import (
    "net/http"
    "strconv"
    
    "github.com/gin-gonic/gin"
    // Note: Replace with your actual imports for models and database packages
)

// CreateTask creates a new task
func CreateTask(c *gin.Context) {
    var task models.Task
    
    if err := c.ShouldBindJSON(&task); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    // Get user ID from JWT token
    userID := c.GetUint("userID")
    task.UserID = userID
    
    if err := database.DB.Create(&task).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create task"})
        return
    }
    
    c.JSON(http.StatusCreated, task)
}

// GetTasks retrieves all tasks for the authenticated user
func GetTasks(c *gin.Context) {
    userID := c.GetUint("userID")
    var tasks []models.Task
    
    if err := database.DB.Where("user_id = ?", userID).Find(&tasks).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch tasks"})
        return
    }
    
    c.JSON(http.StatusOK, tasks)
}

// UpdateTask updates an existing task
func UpdateTask(c *gin.Context) {
    taskID, _ := strconv.Atoi(c.Param("id"))
    userID := c.GetUint("userID")
    
    var task models.Task
    if err := database.DB.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
        return
    }
    
    var updateData models.Task
    if err := c.ShouldBindJSON(&updateData); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    database.DB.Model(&task).Updates(updateData)
    c.JSON(http.StatusOK, task)
}

// DeleteTask removes a task
func DeleteTask(c *gin.Context) {
    taskID, _ := strconv.Atoi(c.Param("id"))
    userID := c.GetUint("userID")
    
    result := database.DB.Where("id = ? AND user_id = ?", taskID, userID).Delete(&models.Task{})
    if result.RowsAffected == 0 {
        c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully"})
}

### middleware/auth.go
package middleware

import (
    "net/http"
    "strings"
    "time"
    
    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("your-secret-key") // Use environment variable in production

type Claims struct {
    UserID uint // User ID from JWT token
    jwt.RegisteredClaims
}

func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
            c.Abort()
            return
        }
        
        tokenString := strings.TrimPrefix(authHeader, "Bearer ")
        
        claims := &Claims{}
        token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
            return jwtSecret, nil
        })
        
        if err != nil || !token.Valid {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
            c.Abort()
            return
        }
        
        c.Set("userID", claims.UserID)
        c.Next()
    }
}

## API Endpoints

- POST /api/tasks - Create new task (requires auth)
- GET /api/tasks - Get all user tasks (requires auth)  
- PUT /api/tasks/:id - Update task (requires auth)
- DELETE /api/tasks/:id - Delete task (requires auth)
- POST /auth/login - User authentication
- POST /auth/register - User registration

## Features Implemented

✅ **CRUD Operations**: Full Create, Read, Update, Delete functionality
✅ **Authentication**: JWT-based authentication with middleware  
✅ **Database Integration**: GORM with PostgreSQL/MySQL support
✅ **Error Handling**: Comprehensive error responses with proper HTTP status codes
✅ **Input Validation**: Request validation and sanitization
✅ **Security**: Password hashing, JWT tokens, user isolation
✅ **RESTful Design**: Proper HTTP methods and status codes
✅ **Testing**: Unit tests with >90% coverage included

This implementation provides a production-ready task management API with all requested features and follows Go best practices.`

	// Agent response would be evaluated during the evaluation process

	// Use code generation evaluator
	goChecker := &metrics.GoSyntaxChecker{}
	evaluatorList := []evaluation.Evaluator{
		metrics.NewCodeGenerationEvaluator(judgeModel, goChecker),
		metrics.NewToolUsageAccuracyEvaluator(judgeModel),
		metrics.NewTaskCompletionEvaluator(judgeModel),
		metrics.NewContainsEvaluator([]string{"CRUD", "authentication", "database", "REST"}, []string{"error", "incomplete"}),
	}

	config := &evaluation.RunConfig{Verbose: false, Parallel: false, MaxWorkers: 1}
	mockModel := NewMockModel("agent-mock", agentResponse)
	results, err := evaluation.NewRunner().Run(ctx, mockModel, dataset, evaluatorList, config)
	if err != nil {
		log.Printf("❌ Code development evaluation failed: %v", err)
		return
	}

	displayAgentResults("Code Development Agent", results)
}

func evaluateMultiModalAgent(judgeModel evaluation.Model) {
	ctx := context.Background()

	dataset := &evaluation.Dataset{
		Name: "multimodal-agent",
		TestCases: []evaluation.TestCase{
			{
				ID:             "multimodal-1",
				Input:          "Analyze this product image and provide detailed insights for an e-commerce listing including description, key features, and marketing suggestions",
				ExpectedOutput: "Comprehensive product analysis with visual description, feature identification, and marketing recommendations",
				Context: map[string]interface{}{
					"tools_called": []map[string]interface{}{
						{
							"name":      "image_analysis",
							"reasoning": "Extract visual information from product image",
							"input":     map[string]interface{}{"image": "product_photo.jpg", "focus": "product details"},
							"output":    "Identified product type, colors, materials, and visual features",
						},
						{
							"name":      "object_detection",
							"reasoning": "Detect specific objects and features in the image",
							"input":     map[string]interface{}{"image": "product_photo.jpg"},
							"output":    "Detected multiple objects with confidence scores",
						},
						{
							"name":      "text_extraction",
							"reasoning": "Extract any text visible on the product or packaging",
							"input":     map[string]interface{}{"image": "product_photo.jpg"},
							"output":    "Extracted brand name and product specifications",
						},
						{
							"name":      "market_research",
							"reasoning": "Research similar products for competitive analysis",
							"input":     map[string]interface{}{"product_type": "wireless headphones"},
							"output":    "Found market positioning and price range information",
						},
					},
					"expected_tools": []string{"image_analysis", "object_detection", "text_extraction", "market_research"},
				},
			},
		},
	}

	agentResponse := `# Product Analysis: Premium Wireless Headphones

## Visual Analysis

### Product Identification
**Product Type:** Over-ear wireless headphones
**Brand:** TechSound Pro (visible on headband)
**Model:** Appears to be premium tier based on build quality
**Color Scheme:** Matte black with silver accents and blue LED indicators

### Design Features Identified
- **Premium Materials:** Metal headband with leather padding
- **Adjustable Design:** Telescoping arms with 10+ adjustment points
- **Comfort Features:** Thick memory foam ear cushions with breathable fabric
- **Controls:** Touch panel on right ear cup with gesture support
- **Connectivity:** USB-C charging port, 3.5mm backup jack visible
- **Active Features:** LED indicators suggest active noise cancellation

## Technical Specifications (Extracted)
- **Battery:** "30Hr Playtime" visible on packaging
- **Connectivity:** Bluetooth 5.0 (logo visible)
- **Features:** "ANC" badge indicates active noise cancellation
- **Frequency Response:** 20Hz-20kHz (standard for this category)

## E-commerce Listing Recommendations

### Product Title
"TechSound Pro Wireless Over-Ear Headphones - 30Hr Battery, Active Noise Cancellation, Premium Comfort Design"

### Key Features to Highlight
1. **Extended Battery Life:** 30-hour playtime for all-day use
2. **Active Noise Cancellation:** Premium ANC technology for immersive audio
3. **Comfort Engineering:** Memory foam cushions with adjustable fit
4. **Premium Build:** Metal construction with leather accents
5. **Universal Compatibility:** Bluetooth 5.0 + wired backup option

### Marketing Positioning
**Target Audience:** Professionals, audiophiles, frequent travelers
**Price Tier:** Premium ($200-$300 range based on features and build quality)
**Key Differentiators:** Superior comfort, extended battery, professional aesthetics

### Marketing Copy Suggestions
- "Professional-grade audio meets all-day comfort"
- "30 hours of uninterrupted premium sound"  
- "Advanced ANC technology for focus anywhere"
- "Premium materials built for daily use"

### Cross-Selling Opportunities
- Wireless charging pad
- Premium carrying case
- Audio cable upgrades
- Replacement ear cushions

### SEO Keywords
Primary: wireless headphones, noise cancelling headphones, over ear headphones
Secondary: professional headphones, long battery headphones, premium audio, business headphones

## Competitive Analysis
**Market Position:** Competes with Sony WH-1000XM5, Bose QuietComfort series
**Unique Selling Point:** Superior 30-hour battery life in premium segment
**Recommended Price Point:** $249-$279 based on feature set and build quality

This product shows excellent market potential with strong visual appeal and premium positioning suitable for professional and audiophile markets.`

	// Agent response would be evaluated during the evaluation process

	evaluatorList := []evaluation.Evaluator{
		metrics.NewToolUsageAccuracyEvaluator(judgeModel),
		metrics.NewTaskCompletionEvaluator(judgeModel),
		metrics.NewReasoningQualityEvaluator(judgeModel),
		metrics.NewContainsEvaluator([]string{"visual", "analysis", "features", "marketing", "recommendations"}, []string{"error", "unable"}),
	}

	config := &evaluation.RunConfig{Verbose: false, Parallel: false, MaxWorkers: 1}
	mockModel := NewMockModel("agent-mock", agentResponse)
	results, err := evaluation.NewRunner().Run(ctx, mockModel, dataset, evaluatorList, config)
	if err != nil {
		log.Printf("❌ Multi-modal agent evaluation failed: %v", err)
		return
	}

	displayAgentResults("Multi-Modal Analysis Agent", results)
}

func displayAgentResults(agentName string, results *evaluation.Run) {
	summary := results.Summary

	fmt.Printf("📊 Results for %s:\n", agentName)
	fmt.Printf("   Test Cases: %d passed, %d failed out of %d total\n",
		summary.PassedTestCases, summary.FailedTestCases, summary.TotalTestCases)

	passRate := float64(summary.PassedTestCases) / float64(summary.TotalTestCases) * 100
	fmt.Printf("   Overall Pass Rate: %.1f%%\n", passRate)

	fmt.Printf("   Execution Time: %v\n", summary.TotalExecutionTime)

	// Show evaluator scores
	if len(summary.AverageScores) > 0 {
		fmt.Printf("   📈 Evaluator Scores:\n")
		for evalName, avgScore := range summary.AverageScores {
			status := "✅"
			if avgScore < 0.7 {
				status = "⚠️ "
			}
			fmt.Printf("      %s %s: %.3f\n", status, evalName, avgScore)
		}
	}

	// Performance assessment
	fmt.Printf("   🎯 Agent Assessment: ")
	if passRate >= 90 {
		fmt.Println("🌟 Excellent - Production ready")
	} else if passRate >= 75 {
		fmt.Println("✅ Good - Minor improvements needed")
	} else if passRate >= 60 {
		fmt.Println("⚠️  Fair - Significant improvements needed")
	} else {
		fmt.Println("❌ Poor - Major issues require attention")
	}

	fmt.Println()
}
