# Basic CLI Usage Example

This example demonstrates the simplest way to use GopherEvals via the command-line interface with configuration files.

## Files

- `config.yaml` - Basic evaluation configuration
- `simple_dataset.jsonl` - Sample test dataset
- `run.sh` - Convenience script to run the evaluation

## Usage

```bash
# Run with the CLI binary
../../gopherevals run -c config.yaml

# Or use the convenience script
./run.sh
```

## Configuration

The `config.yaml` file shows a minimal configuration with:
- Mock model for testing (no API keys needed)
- Rule-based evaluators (JSON validity, length constraints)
- Simple dataset format
- Basic output settings

## Expected Output

You should see:
- Test case results with pass/fail status
- Individual metric scores and explanations
- Overall summary statistics
- Execution timing information

## Next Steps

- Try modifying the test cases in `simple_dataset.jsonl`
- Add more evaluators to `config.yaml`
- Explore provider-specific examples in `../openai_provider/` or `../bedrock_provider/`