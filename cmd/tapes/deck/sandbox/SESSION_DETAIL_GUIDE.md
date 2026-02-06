# Session Detail View Guide

The Session Detail View provides comprehensive debugging context for a single conversation session. It's designed for CTOs and developers to deeply understand session behavior, cost dynamics, and conversation flow.

## Overview

The detail view consists of four main components:
1. **Metrics Section** - High-level session statistics
2. **Conversation Timeline** - Visual waveform showing token flow
3. **Conversation Table** - Turn-by-turn breakdown
4. **Message Detail Pane** - Deep dive into selected message

## Layout

```
┌─────────────────────────────────────────────────────────────────────┐
│ tapes > session-name                            session-id · status  │
├─────────────────────────────────────────────────────────────────────┤
│                                                                       │
│ TOTAL COST        │  TOKENS USED              │  AGENT TIME  │  ... │
│ $0.152            │  12.5K in / 28.3K out     │  5m12s       │  ... │
│ ↑ 3.2% vs avg     │  ↓ 12.1% vs avg           │  ↑ 8.5% ...  │  ... │
│ $0.145 avg        │  42.3K avg                │  4m48s avg   │  ... │
│                                                                       │
│ input  ███████████████░░░░░░░░░░░░░░░░░░░░░░░░  36%                │
│ output █████████████████████░░░░░░░░░░░░░░░░░░  64%                │
│                                                                       │
├─────────────────────────────────────────────────────────────────────┤
│                                                                       │
│ CONVERSATION TIMELINE                                                │
│     ▂▅█▇▅▃▂▁▂▅██▇▅▃▂▁▂▅█▇▅▃▂▁▂▅██▇▅▃▂                              │
│       ⚡    ⚡  ⚡                                                    │
│     1   5    10 15  20                                               │
│                                                                       │
│     ▇ user  ▇ assistant  ⚡ tools  ▇ current                        │
│                                                                       │
├─────────────────────────────────────────────────────────────────────┤
│                                                                       │
│ CONVERSATION TABLE              │  MESSAGE DETAIL PANE               │
│                                 │                                    │
│ #   role     time      tokens  │  Role: User                        │
│ 1   user     15:04:05    2.1K  │  Time: 15:04:05                    │
│ 2   asst     15:04:12    8.5K ⚡│                                    │
│ > 3 user     15:04:45    1.2K  │  Tokens:                           │
│ 4   asst     15:05:02   12.3K ⚡│    Input:  1,245 tokens            │
│ 5   user     15:06:10    0.8K  │    Output: 0 tokens                │
│ 6   asst     15:06:18    6.2K  │    Total:  1,245 tokens            │
│                                 │                                    │
│ showing 1-6 of 12               │  Cost:                             │
│                                 │    Input:  $0.004                  │
│                                 │    Output: $0.000                  │
│                                 │    Total:  $0.004                  │
│                                 │                                    │
│                                 │  Message:                          │
│                                 │  Can you help me debug this...     │
│                                 │                                    │
└─────────────────────────────────┴────────────────────────────────────┘
```

## 1. Metrics Section

### Purpose
Provides immediate understanding of session-level costs, token usage, and efficiency with comparisons to overall averages.

### Information Displayed

The metrics section uses a **columnar layout** matching the overview page style:

**Primary Metrics (4 columns):**
1. **TOTAL COST**
   - Main value: Total session cost
   - Comparison: Percentage vs overall average (↑ or ↓)
   - Secondary: Average cost across all sessions

2. **TOKENS USED**
   - Main value: Input/output token breakdown
   - Comparison: Percentage vs overall average
   - Secondary: Average tokens across all sessions

3. **AGENT TIME**
   - Main value: Total session duration
   - Comparison: Percentage vs overall average
   - Secondary: Average duration across all sessions

4. **TOOL CALLS**
   - Main value: Total tool calls in session
   - Comparison: Percentage vs overall average
   - Secondary: Tools per turn ratio

**Visual Elements:**
- Column labels in muted gray (#8A8079)
- Main values in bright text (BoneParchment)
- Comparison arrows colored by direction:
  - Green (↑) = positive change (more work/usage)
  - Orange (↓) = negative change (less cost is better for cost metric)
- Vertical separators (│) between columns

**Cost Distribution Bars:**
- Left-aligned orange bars showing input/output split
- Input: percentage of cost from input tokens
- Output: percentage of cost from output tokens
- Both bars start at same position (left edge)
- Orange (#FF6B4A) for filled portion
- Dim gray for unfilled portion

### Usage
Scan this section first to understand:
- Whether the session was expensive relative to average
- Token balance (input-heavy vs output-heavy)
- How this session compares to typical sessions
- Efficiency metrics in context

## 2. Conversation Timeline (Waveform)

### Purpose
Provides a visual "sound wave" representation of the conversation flow, showing token volume over time.

### Visualization

```
    ▂▅█▇▅▃▂▁▂▅██▇▅▃▂▁▂▅█▇▅▃▂▁▂▅██▇▅▃▂
      ⚡    ⚡  ⚡
    1   5    10 15  20

    ▇ user  ▇ assistant  ⚡ tools  ▇ current
```

**Components:**
- **Waveform bars**: Height = token volume (1-8 levels)
- **Colors**:
  - Cyan (Electric Cyan #4EB1E9) = User messages
  - Orange (Vibrant Orange #FF6B4A) = Assistant messages
  - Bold/Highlighted = Current message
- **Tool markers**: ⚡ (Caution Gold) appears below messages with tool calls
- **Message numbers**: Every 5th message + current position

### How to Read

**Bar Heights:**
- `▁` Very small message (< 12.5% of max)
- `▂` Small message (12.5-25%)
- `▃` Low-medium message (25-37.5%)
- `▄` Medium message (37.5-50%)
- `▅` Medium-high message (50-62.5%)
- `▆` High message (62.5-75%)
- `▇` Very high message (75-87.5%)
- `█` Maximum message (> 87.5%)

**Patterns to Look For:**
- **Spikes**: Large token bursts (usually assistant responses)
- **Regular rhythm**: Consistent back-and-forth conversation
- **Tool clusters**: Multiple ⚡ markers = tool-heavy interaction
- **Color alternation**: Good user/assistant balance
- **Color dominance**: One party dominating the conversation

### Navigation
- The highlighted bar shows your current position in the conversation
- Use ↑↓ keys to move through messages
- The timeline acts as a mini-map for the conversation

## 3. Conversation Table

### Purpose
Provides turn-by-turn breakdown with key metrics for each message.

### Columns

| Column | Description | Example |
|--------|-------------|---------|
| `#` | Message number | 1, 2, 3... |
| `role` | user or asst | user / asst |
| `time` | Timestamp | 15:04:05 |
| `tokens` | Total tokens (compact) | 2.1K, 8.5K |
| `cost` | Message cost | $0.004 |
| `delta` | Time since previous | +7s |
| `⚡` | Tool indicator | ⚡ (if tools used) |

### Colors & Styling

- **User messages**: Cyan text for role
- **Assistant messages**: Orange text for role
- **Current message**:
  - `>` cursor indicator
  - Highlighted background
  - Bold in timeline
- **Tool indicator**: Yellow ⚡ appears on right

### Controls

- `↑` / `k` - Move up in conversation
- `↓` / `j` - Move down in conversation
- `s` - Cycle sort order (time, tokens, cost, delta)
- `h` / `esc` - Return to overview

### Sorting Options

1. **time** (default): Chronological order
2. **tokens**: Highest token messages first
3. **cost**: Most expensive messages first
4. **delta**: Longest delays first

Use sorting to find:
- Most expensive turns (sort: cost)
- Longest messages (sort: tokens)
- Slowest responses (sort: delta)

### Position Indicator

When the conversation has more messages than can fit on screen:
```
showing 1-6 of 12
```

This tells you:
- What range you're viewing (1-6)
- Total message count (12)

## 4. Message Detail Pane

### Purpose
Provides comprehensive information about the currently selected message.

### Information Displayed

**Role & Timing:**
```
Role: User
Time: 15:04:05  (+7s)
```
- Role with color (cyan for user, orange for assistant)
- Timestamp of message
- Delta from previous message (if > 0)

**Token Breakdown:**
```
Tokens:
  Input:  1,245 tokens
  Output: 0 tokens
  Total:  1,245 tokens
```
- Detailed token counts
- For user messages, output is typically 0
- For assistant messages, shows generation tokens

**Cost Breakdown:**
```
Cost:
  Input:  $0.004
  Output: $0.000
  Total:  $0.004
```
- Precise cost per token type
- Total highlighted in vibrant orange

**Tools Used:**
```
Tools:
  Read, Bash, Edit
```
- List of all tools called in this turn
- Shown in Caution Gold
- Wraps to multiple lines if many tools

**Message Preview:**
```
Message:
Can you help me debug this function? I'm getting
an error when I try to call it with...
```
- First few lines of actual message content
- Wraps to pane width
- Truncates with `...` if too long

### Usage Patterns

**Debugging Expensive Messages:**
1. Sort conversation by cost (`s` until sort: cost)
2. Navigate to expensive message
3. Check detail pane for:
   - Token breakdown (is it unusually large?)
   - Tools used (expensive operations?)
   - Message content (what was asked?)

**Understanding Tool Usage:**
1. Look for ⚡ markers in timeline and table
2. Navigate to those messages
3. Detail pane shows which tools were called
4. Correlate with token/cost impact

**Finding Performance Issues:**
1. Sort by delta (`s` until sort: delta)
2. Navigate to slow messages
3. Check if high tokens, many tools, or complex operations

## Keyboard Controls

### Global
- `q` / `ctrl+c` - Quit
- `h` / `esc` - Back to overview
- `?` - Help (shows keybindings)

### Navigation
- `j` / `↓` - Move down (next message)
- `k` / `↑` - Move up (previous message)
- `s` - Cycle sort order

### Session View
- `r` - Replay mode (auto-advances through messages)

## Design Rationale

### Why This Layout?

**Top-to-Bottom Information Flow:**
1. Start with high-level metrics (overview)
2. See visual pattern (timeline)
3. Dive into details (table + pane)

This matches natural debugging flow: "Is this expensive? Why? Where specifically?"

**Waveform as Mini-Map:**
- Provides spatial awareness in long conversations
- Shows patterns that tables can't (rhythm, clusters)
- Acts as navigation reference point

**Split Table/Detail:**
- Table = scannable list
- Pane = deep dive on selection
- Classic master-detail pattern
- Efficient use of horizontal space

**Color Coding:**
- Consistent with overview (orange = accent/cost)
- User (cyan) vs Assistant (orange) distinction
- Tool markers (gold) stand out
- Status colors (green/orange/gold) semantic

## Tips for CTOs

### Quick Session Triage

1. **Look at metrics first**:
   - Total cost in orange - is it within budget?
   - Token split - balanced or one-sided?
   - Tools per turn - appropriate for task?

2. **Scan the waveform**:
   - Smooth wave = normal conversation
   - Giant spikes = generation tasks
   - Many ⚡ = tool-heavy session
   - Color pattern = conversation balance

3. **Sample the table**:
   - Sort by cost to find expensive turns
   - Check if expense is justified
   - Look for outliers

### Debugging Cost Issues

**High cost per message?**
- Check token distribution in metrics
- Look for large spikes in waveform
- Sort by cost, examine top messages
- Verify prompt efficiency

**High cost per minute?**
- Long duration but low messages = slow responses
- Check delta times in table
- May indicate backend issues

**High tools per turn?**
- Count ⚡ markers in timeline
- Check if tools are necessary
- Look for retry patterns (multiple tools for same goal)

### Performance Analysis

**Finding Bottlenecks:**
1. Sort by delta
2. Identify long delays
3. Check if correlated with:
   - High token counts
   - Tool usage
   - Specific message types

**Identifying Patterns:**
1. Observe waveform rhythm
2. Regular pattern = good conversation flow
3. Erratic pattern = user interruptions or retries
4. Increasing heights = context growth

## Examples

### Example 1: Code Generation Session

```
METRICS:
Model: claude-sonnet   Duration: 3m45s   Total: $0.234

TIMELINE:
    ▃███▇▃▂██▇▃
     ⚡  ⚡  ⚡
    1 5   10

Reading: Small user prompt → Large generation → Tool calls → More generation
Pattern: Typical code generation with multiple tool uses
```

### Example 2: Long Conversation

```
METRICS:
Model: gpt-4o   Duration: 18m22s   Total: $1.245

TIMELINE:
    ▅▆▆▅▆▇▆▅▇▆▅▆▇█▇▆▅▇▆▅▆▇▆▅▆▅▆▇▆

Reading: Sustained conversation, growing context (note increasing heights)
Pattern: Extended back-and-forth, context accumulation
```

### Example 3: Tool-Heavy Analysis

```
METRICS:
Model: claude-opus   Duration: 8m15s   Total: $0.892

TIMELINE:
    ▃█▅█▄█▅█▄█▅█▄█▅
     ⚡ ⚡ ⚡ ⚡ ⚡ ⚡ ⚡

Reading: Alternating small prompts with large tool-heavy responses
Pattern: Iterative analysis with heavy tool usage
```

## Technical Notes

- Timeline scales relative to session's max token message
- Changing sort doesn't change timeline (always chronological)
- Replay mode (`r`) auto-advances through messages for demos
- All token/cost values are precise, not rounded estimates
