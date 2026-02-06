# Cost-Weighted Barbell Visualization Guide

The Cost-Weighted Barbell is a compact visualization that appears in each row of the session table, providing CTOs with instant visual feedback about token dynamics and cost.

## What It Shows

Each barbell consists of three parts:
1. **Left Circle**: Input tokens
2. **Connector**: Relationship line
3. **Right Circle**: Output tokens

**Color intensity indicates cost** - brighter orange means more expensive.

## Visual Examples

### Balanced Sessions
```
●──●    Equal input/output, medium tokens, medium cost
⬤──⬤    Equal input/output, high tokens, high cost
·──·    Equal input/output, low tokens, low cost
```

### Output-Heavy Sessions (Common for generative tasks)
```
●──—⬤   Small input → Large output (e.g., code generation)
·──—⬤   Tiny input → Large output (e.g., "write a novel")
◍──—⬤   Medium input → Large output (typical chat conversation)
```

### Input-Heavy Sessions (Common for analysis tasks)
```
⬤—──●   Large input → Small output (e.g., "summarize this")
⬤—──·   Large input → Tiny output (e.g., "yes/no question")
⬤─—◍    Large input → Medium output (code review)
```

### Symmetric Sessions
```
⬤──⬤    Large input/output - conversation heavy session
◍──◍    Medium balanced session
●──●    Small balanced session
```

## Cost Indication via Color

The barbell uses an orange gradient to indicate cost:

| Color | Hex | Cost Level | Example |
|-------|-----|------------|---------|
| <span style="color:#8B4A3A">███</span> | #8B4A3A | Very Low | Quick queries, small context |
| <span style="color:#B5593D">███</span> | #B5593D | Low | Short conversations |
| <span style="color:#D96840">███</span> | #D96840 | Medium | Standard sessions |
| <span style="color:#FF6B4A">███</span> | #FF6B4A | High | Long conversations, complex tasks |
| <span style="color:#FF8A6D">███</span> | #FF8A6D | Very High | Extended sessions, large contexts |

## How to Read It Quickly

### Quick Scan Patterns

**Looking for expensive sessions?**
- Look for bright orange barbells: `⬤──⬤` in bright orange

**Looking for inefficient sessions?**
- Small circles with bright colors indicate high cost-per-token: `·──·` in bright orange

**Looking for output-heavy generation?**
- Right circle larger than left: `●──—⬤`

**Looking for input-heavy analysis?**
- Left circle larger than right: `⬤—──●`

## Example Table Row

```
1 code-review-session   claude-sonnet-4.5  5m12s  45.2K  ⬤─—●  $$$   $0.152  12  8  ● completed
2 generate-docs         gpt-4o             2m30s  28.1K  ●──—⬤ $$    $0.089   8  5  ● completed
3 quick-question        claude-haiku       0m15s  1.2K   ·──·  $     $0.003   2  2  ● completed
4 long-conversation     claude-opus        12m4s  89.3K  ⬤──⬤  $$$$$ $0.445  28 18  ● completed
```

**Reading the examples:**
1. **Code review**: Large input (code), small output (review) - input-heavy
2. **Generate docs**: Medium input (specs), large output (docs) - output-heavy
3. **Quick question**: Tiny tokens both ways, very cheap (dim orange)
4. **Long conversation**: Large balanced conversation, very expensive (bright orange)

## Design Rationale

### Why This Visualization?

1. **Space-efficient**: Takes only 7 characters (`⬤──—⬤`)
2. **Intuitive**: Physical metaphor of a barbell = weight distribution
3. **Scannable**: Unique shapes are easy to pattern-match visually
4. **Information-dense**: Communicates 4 dimensions at once:
   - Input token magnitude (left circle size)
   - Output token magnitude (right circle size)
   - Token balance (circle size comparison)
   - Total cost (color intensity)

### Cognitive Benefits

- **Pattern recognition**: CTOs can develop intuition for "good" vs "expensive" patterns
- **Anomaly detection**: Unusual patterns (e.g., tiny circles with bright color) stand out
- **Budget awareness**: Brightness = spending, easy to spot cost outliers
- **Efficiency insight**: Circle size vs color reveals cost efficiency

## Integration with $ Indicators

The barbell is placed next to the traditional $ cost indicators for dual perspective:

```
⬤──⬤  $$$$$  $0.445
```

- **Barbell**: Shows *why* it costs (token distribution + cost)
- **$ symbols**: Shows *how much* it costs (relative ranking)
- **Actual cost**: Shows *exact* cost (precise number)

This three-tier system gives complete cost context at a glance.

## Tips for CTOs

1. **Scan brightness first**: Brightest barbells = highest spend
2. **Check asymmetry**: Extreme asymmetry might indicate inefficient prompts
3. **Watch for patterns**: Consistent patterns suggest workflow efficiency
4. **Monitor small+bright**: High cost per token could mean API pricing issues
5. **Look for large+dim**: Large tokens but low cost = efficient models

## Technical Notes

- Sizes are scaled **relative to the maximum** in the current view
- Colors are scaled **relative to min/max cost** in the current view
- This means the visualization is contextual to what's on screen
- Switching filters/sorts will rescale the visualization
