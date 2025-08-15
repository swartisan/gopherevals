# Conversational Evaluation with GopherEval API

This example demonstrates how to evaluate multi-turn conversations using the GopherEvals framework with the DeepEval-inspired GopherEval API. It shows comprehensive evaluation of conversational AI systems.

## Features Demonstrated

### Conversational Test Cases
- **Multi-turn conversations**: Realistic dialogue sequences
- **Role-based interactions**: Customer service, technical support, education, role-play
- **Context preservation**: Evaluating knowledge retention across turns
- **Metadata tracking**: Additional context for evaluation

### Conversational Metrics
- **Knowledge Retention**: Measures how well information is retained across conversation turns
- **Role Adherence**: Evaluates consistency with assigned role (customer service rep, tutor, etc.)
- **Conversation Coherence**: Assesses logical flow and natural progression

## Example Scenarios

### 1. Customer Service Conversation
Evaluates a customer complaint resolution scenario:
- Order delay issue
- Professional response handling
- Problem resolution with service upgrades
- Customer satisfaction tracking

### 2. Technical Support Multi-Turn
Complex troubleshooting scenario:
- Software crash diagnosis
- Step-by-step problem solving
- Knowledge application
- Successful issue resolution

### 3. Educational Tutoring Session
Learning-focused conversation:
- Math concept explanation (quadratic equations)
- Interactive problem solving
- Student progress tracking
- Pedagogical effectiveness

### 4. Role-Playing Scenario
Restaurant dining simulation:
- Server-customer interaction
- Menu recommendations
- Local sourcing information
- Service quality evaluation

## Key API Features

### ConversationalTestCase Structure
```go
type ConversationalTestCase struct {
    Turns    []ConversationTurn // The conversation sequence
    Metadata map[string]any     // Additional context
}

type ConversationTurn struct {
    Role    string // "user", "assistant", "system"
    Content string // The message content
}
```

### Conversational Metrics
```go
// Knowledge retention across turns
gophereval.KnowledgeRetention(0.7, judgeModel)

// Role consistency evaluation
gophereval.RoleAdherence(0.8, judgeModel, "customer service representative", "Professional support agent")

// Conversation flow and coherence
gophereval.ConversationCoherence(0.7, judgeModel)
```

### Evaluation API
```go
// Evaluate conversational test cases
gophereval.AssertConversation(t, conversation, metrics...)
```

## Usage

```bash
# Set API key for LLM-based evaluations (optional)
export OPENAI_API_KEY="your-api-key-here"

# Run the conversational evaluation examples
go run main.go
```

## Output

The example provides comprehensive output including:

1. **Scenario Description**: Context for each conversation type
2. **Evaluation Results**: Pass/fail status for each metric
3. **Detailed Scores**: Numerical scores and explanations
4. **Performance Metrics**: Duration and execution details
5. **Summary Reports**: Overall conversation quality assessment

## Customization

### Adding New Conversation Types
```go
conversation := gophereval.ConversationalTestCase{
    Turns: []gophereval.ConversationTurn{
        {Role: "user", Content: "Your user message"},
        {Role: "assistant", Content: "AI response"},
        // Add more turns...
    },
    Metadata: map[string]any{
        "scenario": "your_scenario",
        "context":  "additional_context",
    },
}
```

### Custom Conversational Metrics
The framework supports extensible conversational metrics that can be tailored to specific use cases:

- Customer service quality assessment
- Educational effectiveness measurement
- Technical support competency evaluation
- Role-playing accuracy assessment

## Integration with Testing Framework

This example demonstrates integration with Go's testing framework using the `TestingT` interface, making it easy to incorporate conversational evaluation into existing test suites:

```go
func TestCustomerServiceBot(t *testing.T) {
    conversation := createCustomerServiceScenario()
    gophereval.AssertConversation(t, conversation,
        gophereval.KnowledgeRetention(0.8),
        gophereval.RoleAdherence(0.9, "support agent"),
    )
}
```

This provides a production-ready approach to evaluating conversational AI systems with the familiar Go testing experience.