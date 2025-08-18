# Evaluator Name Migration Guide

## Overview

GopherEvals has standardized all evaluator names to use `snake_case` convention for consistency and clarity. This guide helps you migrate from legacy PascalCase names to the new standardized names.

## ✅ What's Changed

- **Before**: Mixed naming conventions (`JSONValidity`, `ExactMatch`, `AnswerRelevancy`)
- **After**: Consistent `snake_case` (`json_validity`, `exact_match`, `answer_relevancy`)

## 🔄 Migration Mapping

### Rule-based Evaluators
| Legacy Name      | New Name (Recommended) | Status |
|------------------|------------------------|---------|
| `JSONValidity`   | `json_validity`        | ✅ Compatible |
| `ExactMatch`     | `exact_match`          | ✅ Compatible |
| `ExecutionTime`  | `execution_time`       | ✅ Compatible |
| `RegexMatch`     | `regex_match`          | ✅ Compatible |
| `Contains`       | `contains`             | ✅ Compatible |
| `Length`         | `length`               | ✅ Compatible |

### LLM-as-Judge Evaluators
| Legacy Name        | New Name (Recommended) | Status |
|--------------------|------------------------|---------|
| `Faithfulness`     | `faithfulness`         | ✅ Compatible |
| `AnswerRelevancy`  | `answer_relevancy`     | ✅ Compatible |
| `Toxicity`         | `toxicity`             | ✅ Compatible |
| `Coherence`        | `coherence`            | ✅ Compatible |
| `Bias`             | `bias`                 | ✅ Compatible |

### RAG-Specific Evaluators
| Legacy Name          | New Name (Recommended)  | Status |
|----------------------|-------------------------|---------|
| `ContextPrecision`   | `context_precision`     | ✅ Compatible |
| `ContextRecall`      | `context_recall`        | ✅ Compatible |
| `ContextUtilization` | `context_utilization`   | ✅ Compatible |
| `Groundedness`       | `groundedness`          | ✅ Compatible |
| `RetrievalRelevancy` | `retrieval_relevancy`   | ✅ Compatible |
| `SemanticSimilarity` | `semantic_similarity`   | ✅ Compatible |

### Agent Evaluators
| Legacy Name           | New Name (Recommended)   | Status |
|-----------------------|--------------------------|---------|
| `TrajectoryMatch`     | `trajectory_match`       | ✅ Compatible |
| `ToolUsageAccuracy`   | `tool_usage_accuracy`    | ✅ Compatible |
| `TaskCompletion`      | `task_completion`        | ✅ Compatible |
| `ReasoningQuality`    | `reasoning_quality`      | ✅ Compatible |
| `PlanExecution`       | `plan_execution`         | ✅ Compatible |

### Domain-Specific Evaluators
| Legacy Name         | New Name (Recommended) | Status |
|---------------------|------------------------|---------|
| `CodeGeneration`    | `code_generation`      | ✅ Compatible |
| `Summarization`     | `summarization`        | ✅ Compatible |
| `QuestionAnswering` | `question_answering`   | ✅ Compatible |
| `MathReasoning`     | `math_reasoning`       | ✅ Compatible |
| `Translation`       | `translation`          | ✅ Compatible |
| `CreativeWriting`   | `creative_writing`     | ✅ Compatible |

## 🔧 How to Migrate

### Step 1: Update Configuration Files

**Before (Legacy):**
```yaml
evaluators:
  - name: JSONValidity
  - name: ExactMatch
    config:
      ignore_case: true
  - name: AnswerRelevancy
  - name: Faithfulness
```

**After (Recommended):**
```yaml
evaluators:
  - name: json_validity
  - name: exact_match
    config:
      ignore_case: true
  - name: answer_relevancy
  - name: faithfulness
```

### Step 2: Update Code References

**Before (Legacy):**
```go
// GopherEval API
gophereval.AnswerRelevancy(0.7, judgeModel)
gophereval.JSONValidity()
```

**After (Recommended):**
```go
// GopherEval API
gophereval.AnswerRelevancy(0.7, judgeModel) // Still works
gophereval.JsonValidity() // Recommended
```

### Step 3: Verify Migration

Test your configurations with both old and new names:

```bash
# Test legacy names (should work)
gopherevals validate -c legacy-config.yaml

# Test new names (recommended)
gopherevals validate -c new-config.yaml
```

## 🛡️ Backward Compatibility

**Good news!** GopherEvals maintains full backward compatibility:

- ✅ **Legacy names continue to work** - No immediate migration required
- ✅ **Case-insensitive matching** - `JsonValidity`, `jsonvalidity`, and `json_validity` all work
- ✅ **Automatic normalization** - Legacy names are internally converted to standard names
- ✅ **No breaking changes** - Existing configurations continue to function

## 📚 Benefits of Migration

### 1. Consistency
```yaml
# Before: Mixed conventions
evaluators:
  - name: JSONValidity      # PascalCase
  - name: exact_match       # snake_case  
  - name: AnswerRelevancy   # PascalCase

# After: Consistent convention
evaluators:
  - name: json_validity     # snake_case
  - name: exact_match       # snake_case
  - name: answer_relevancy  # snake_case
```

### 2. Clarity
- More readable in configuration files
- Consistent with CLI output and documentation
- Easier to remember and type

### 3. Future-Proof
- All new evaluators will use snake_case
- Documentation and examples use standardized names
- Better IDE autocompletion support

## 🚀 Migration Tools

### Automated Migration Script

```bash
# Download the migration script
curl -O https://raw.githubusercontent.com/swartisan/gopherevals/main/scripts/migrate-evaluator-names.sh

# Make it executable
chmod +x migrate-evaluator-names.sh

# Run on your config files
./migrate-evaluator-names.sh path/to/your/configs/
```

### Manual Find & Replace

For quick manual migration, use these sed commands:

```bash
# In your config files
sed -i 's/"JSONValidity"/"json_validity"/g' *.yaml
sed -i 's/"ExactMatch"/"exact_match"/g' *.yaml
sed -i 's/"AnswerRelevancy"/"answer_relevancy"/g' *.yaml
# ... etc for other evaluators
```

## ❓ FAQ

### Q: Do I need to migrate immediately?
**A:** No! Legacy names continue to work. Migration is recommended but not required.

### Q: Will my existing configs break?
**A:** No! All existing configurations continue to work exactly as before.

### Q: Can I mix old and new names?
**A:** Yes! You can use any combination:
```yaml
evaluators:
  - name: JSONValidity     # Legacy (works)
  - name: exact_match      # New (recommended)
  - name: AnswerRelevancy  # Legacy (works)
```

### Q: How do I know which names are standardized?
**A:** Use `gopherevals list evaluators` to see all standardized names.

### Q: Will there be more naming changes?
**A:** No! This is a one-time standardization. All future evaluators will use snake_case.

## 📞 Need Help?

- **Documentation**: Check the updated [README.md](../README.md)
- **Examples**: See [examples/](../examples/) for standardized configurations
- **Issues**: Report problems at [GitHub Issues](https://github.com/swartisan/gopherevals/issues)
- **CLI Help**: Run `gopherevals help` or `gopherevals list evaluators`

---

**Remember**: Migration improves consistency but is optional. Your existing configurations will continue to work!