package main

import (
	"fmt"
	"strings"

	"github.com/swartisan/gopherevals/pkg/models/bedrock"
)

func main() {
	fmt.Println("🚀 GopherEvals - AWS Bedrock Provider Example")
	fmt.Println(strings.Repeat("=", 50))
	
	// Configure AWS Bedrock client for Claude
	// This example demonstrates the configuration structure
	config := bedrock.Config{
		Region:    "us-west-2",
		ModelID:   "anthropic.claude-3-sonnet-20240229-v1:0",
		MaxTokens: 1000,
	}

	fmt.Printf("✅ Configuration for AWS Bedrock:\n")
	fmt.Printf("   Region: %s\n", config.Region)
	fmt.Printf("   Model ID: %s\n", config.ModelID)
	fmt.Printf("   Max Tokens: %d\n", config.MaxTokens)

	// Note: Actual client creation requires AWS credentials
	// See the configuration files for complete setup examples
	fmt.Println("\n📖 For complete AWS Bedrock setup:")
	fmt.Println("   1. Configure AWS credentials (AWS CLI or environment variables)")
	fmt.Println("   2. Set appropriate IAM permissions for Bedrock access")
	fmt.Println("   3. Use the configuration files in this directory")
	fmt.Println("\n🔧 Configuration Files:")
	fmt.Println("   - llama-config.yaml: Meta Llama model configuration")
	fmt.Println("   - titan-config.yaml: Amazon Titan model configuration")
	
	fmt.Println("\n✅ Bedrock provider example completed!")
	fmt.Println("💡 See README.md for detailed setup instructions")
}