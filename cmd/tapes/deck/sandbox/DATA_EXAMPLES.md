# Mock Data Examples

Examples for customizing the mock data to test different UI scenarios.

## Testing Different Scenarios

### High-Cost Session (Testing Large Numbers)

```go
{
    ID:           "sess_expensive",
    Label:        "Long-running optimization",
    Model:        "claude-opus-4.6",
    Status:       deck.StatusCompleted,
    StartTime:    now.Add(-6 * time.Hour),
    EndTime:      now.Add(-1 * time.Hour),
    Duration:     5 * time.Hour,
    InputTokens:  2500000,  // 2.5M tokens
    OutputTokens: 1000000,  // 1M tokens
    InputCost:    37.50,
    OutputCost:   150.00,
    TotalCost:    187.50,   // Test how UI handles $187.50
    ToolCalls:    250,
    MessageCount: 120,
},
```

### Minimal Session (Testing Lower Bounds)

```go
{
    ID:           "sess_quick",
    Label:        "Quick question",
    Model:        "claude-haiku-4.5",
    Status:       deck.StatusCompleted,
    StartTime:    now.Add(-5 * time.Minute),
    EndTime:      now.Add(-4 * time.Minute),
    Duration:     30 * time.Second,
    InputTokens:  150,
    OutputTokens: 80,
    InputCost:    0.0001,
    OutputCost:   0.0001,
    TotalCost:    0.0002,  // Test tiny costs
    ToolCalls:    0,
    MessageCount: 2,
},
```

### Failed Session with Tool Errors

```go
{
    ID:           "sess_failed",
    Label:        "Attempted file operation",
    Model:        "gpt-4o",
    Status:       deck.StatusFailed,
    StartTime:    now.Add(-2 * time.Hour),
    EndTime:      now.Add(-2*time.Hour + 5*time.Minute),
    Duration:     5 * time.Minute,
    InputTokens:  12000,
    OutputTokens: 3000,
    InputCost:    0.030,
    OutputCost:   0.045,
    TotalCost:    0.075,
    ToolCalls:    8,
    MessageCount: 6,
},
```

### Abandoned Session (Testing Status Display)

```go
{
    ID:           "sess_abandoned",
    Label:        "Started but interrupted",
    Model:        "claude-sonnet-4.5",
    Status:       deck.StatusAbandoned,
    StartTime:    now.Add(-10 * time.Hour),
    EndTime:      now.Add(-10*time.Hour + 2*time.Minute),
    Duration:     2 * time.Minute,
    InputTokens:  5000,
    OutputTokens: 0,  // No output - abandoned
    InputCost:    0.015,
    OutputCost:   0.000,
    TotalCost:    0.015,
    ToolCalls:    0,
    MessageCount: 1,
},
```

### Long Label (Testing Truncation)

```go
{
    ID:           "sess_longname",
    Label:        "This is an extremely long session label that will definitely need to be truncated in the UI display because it's way too long to fit",
    Model:        "claude-sonnet-4.5",
    Status:       deck.StatusCompleted,
    StartTime:    now.Add(-3 * time.Hour),
    EndTime:      now.Add(-2 * time.Hour),
    Duration:     1 * time.Hour,
    InputTokens:  100000,
    OutputTokens: 50000,
    InputCost:    0.300,
    OutputCost:   0.750,
    TotalCost:    1.050,
    ToolCalls:    15,
    MessageCount: 10,
},
```

### Heavy Tool Usage

```go
{
    ID:           "sess_toolheavy",
    Label:        "Automated refactoring",
    Model:        "claude-sonnet-4.5",
    Status:       deck.StatusCompleted,
    StartTime:    now.Add(-4 * time.Hour),
    EndTime:      now.Add(-2 * time.Hour),
    Duration:     2 * time.Hour,
    InputTokens:  890000,
    OutputTokens: 234000,
    InputCost:    2.670,
    OutputCost:   3.510,
    TotalCost:    6.180,
    ToolCalls:    456,  // Very high tool usage
    MessageCount: 180,
},
```

## Testing Model Distribution

### Adding Various Models

To test the "cost by model" section, ensure you have good distribution:

```go
// In NewMockQuery(), add sessions with different models:
models := []string{
    "claude-sonnet-4.5",
    "claude-opus-4.6",
    "claude-haiku-4.5",
    "gpt-4o",
    "gpt-4o-mini",
    "gemini-2.0-flash",
}

// Distribute sessions across models to test the chart
```

## Testing Detailed Messages

### Rich Message Data

To test the session detail view, add detailed messages:

```go
details["sess_custom"] = &deck.SessionDetail{
    Summary: sessions[0], // Reference one of your sessions
    Messages: []deck.SessionMessage{
        {
            Hash:         "msg_001",
            Role:         "user",
            Model:        "claude-sonnet-4.5",
            Timestamp:    baseTime,
            Delta:        0,
            InputTokens:  8000,
            OutputTokens: 0,
            TotalTokens:  8000,
            InputCost:    0.024,
            OutputCost:   0.000,
            TotalCost:    0.024,
            ToolCalls:    []string{},
            Text:         "Your user message here - can be quite long to test wrapping. This should wrap nicely in the UI when displayed in the detail pane.",
        },
        {
            Hash:         "msg_002",
            Role:         "assistant",
            Model:        "claude-sonnet-4.5",
            Timestamp:    baseTime.Add(5 * time.Second),
            Delta:        5 * time.Second,
            InputTokens:  15000,
            OutputTokens: 12000,
            TotalTokens:  27000,
            InputCost:    0.045,
            OutputCost:   0.180,
            TotalCost:    0.225,
            ToolCalls:    []string{"read", "glob", "grep"},  // Multiple tools
            Text:         "Assistant response with tool usage. This shows how the UI displays tool calls inline with the message.",
        },
        // Add more messages to test scrolling
    },
    ToolFrequency: map[string]int{
        "read":  12,
        "write": 8,
        "edit":  15,
        "bash":  6,
        "glob":  4,
        "grep":  3,
    },
}
```

## Extreme Edge Cases

### Zero Everything

```go
{
    ID:           "sess_empty",
    Label:        "Empty session",
    Model:        "",
    Status:       deck.StatusUnknown,
    StartTime:    now,
    EndTime:      now,
    Duration:     0,
    InputTokens:  0,
    OutputTokens: 0,
    InputCost:    0,
    OutputCost:   0,
    TotalCost:    0,
    ToolCalls:    0,
    MessageCount: 0,
},
```

### Maximum Values

```go
{
    ID:           "sess_huge",
    Label:        "Massive processing job",
    Model:        "claude-opus-4.6",
    Status:       deck.StatusCompleted,
    StartTime:    now.Add(-24 * time.Hour),
    EndTime:      now,
    Duration:     24 * time.Hour,
    InputTokens:  10000000,  // 10M tokens
    OutputTokens: 5000000,   // 5M tokens
    InputCost:    150.00,
    OutputCost:   750.00,
    TotalCost:    900.00,    // Test $900
    ToolCalls:    2000,
    MessageCount: 500,
},
```

## Testing Filters

The sandbox ignores filters by default, but you can test filter UI by setting them in `main.go`:

```go
filters := deck.Filters{
    Sort:   "tokens",  // Test different sort orders
    Model:  "claude-sonnet-4.5",  // Test model filtering
    Status: deck.StatusCompleted,  // Test status filtering
    Since:  24 * time.Hour,  // Test time filtering
}
```

## Realistic Production-Like Data

For the most realistic testing, model your mock data after real usage patterns:

```go
// Most sessions: 10-20 minutes, moderate token usage
// Some sessions: very quick (< 1 min)
// Few sessions: long-running (> 1 hour)
// Cost distribution: mostly $0.10-$2.00, occasionally higher
// Tool calls: average 10-30 per session
// Status: 80% completed, 15% failed, 5% abandoned
```

This mirrors typical agent workflow patterns.
