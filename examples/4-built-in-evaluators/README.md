# Built-in Evaluators Showcase

This example demonstrates all the built-in evaluators available in the GopherEvals framework. It showcases:

## Rule-Based Evaluators

- **JSON Validity**: Checks if output is valid JSON
- **Exact Match**: Compares output exactly with expected result
- **Length**: Validates output length within specified bounds
- **Contains**: Checks for required/forbidden keywords
- **Regex Match**: Validates output against regex patterns

## LLM-as-Judge Evaluators

- **Faithfulness**: Measures factual consistency with provided context
- **Answer Relevancy**: Evaluates how relevant the response is to the question
- **Coherence**: Assesses logical flow and structure of the response

## RAG-Specific Evaluators

- **Context Precision**: Measures relevance of retrieved context
- **Context Recall**: Evaluates completeness of context coverage
- **Groundedness**: Checks if response is grounded in provided context

## Domain-Specific Evaluators

- **Code Generation**: Evaluates generated code quality with syntax checking
- **Summarization**: Measures summary quality and information preservation
- **Question Answering**: Assesses QA accuracy and completeness
- **Math Reasoning**: Evaluates mathematical problem-solving with step verification

## Agent Evaluators

- **Tool Usage Accuracy**: Evaluates correct usage of tools/functions
- **Task Completion**: Measures whether the agent completed the requested task
- **Reasoning Quality**: Assesses the quality of agent reasoning process

## Usage

```bash
# Set your OpenAI API key for LLM-as-judge evaluators
export OPENAI_API_KEY="your-api-key-here"

# Run the showcase
go run main.go
```

## Requirements

- OpenAI API key for LLM-as-judge evaluators
- Go 1.24+ for range-over-func support

This example provides a comprehensive overview of all evaluation capabilities in GopherEvals, helping you understand which evaluators to use for different scenarios.