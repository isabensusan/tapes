# Deck TUI Sandbox

A standalone development environment for iterating on the Deck TUI design without needing a real database or data.

## What is this?

This sandbox provides:
- **Mock data** with realistic sessions, costs, tokens, and messages
- **No database required** - all data is generated in memory
- **Fast iteration** - just run and see your UI changes immediately
- **Customizable data** - easily modify `mock_query.go` to test different scenarios

## Setup

### Option 1: Quick Setup (Recommended for UI iteration)

1. Create an interface for the Query in `pkg/deck/query.go`:

```go
// Add this interface to pkg/deck/query.go
type Querier interface {
	Overview(ctx context.Context, filters Filters) (*Overview, error)
	SessionDetail(ctx context.Context, sessionID string) (*SessionDetail, error)
}

// Make sure Query implements this interface (it already does)
var _ Querier = (*Query)(nil)
```

2. Update `cmd/tapes/deck/tui.go` to accept the interface:

```go
// Change this function signature:
func runDeckTUI(ctx context.Context, query *deck.Query, filters deck.Filters) error {
	// ...
}

// To this:
func runDeckTUI(ctx context.Context, query deck.Querier, filters deck.Filters) error {
	// ...
}

// And update the model struct:
type deckModel struct {
	query         deck.Querier  // Changed from *deck.Query
	// ... rest stays the same
}

// Also update newDeckModel:
func newDeckModel(query deck.Querier, filters deck.Filters, overview *deck.Overview) deckModel {
	// ... rest stays the same
}

// Update the command functions too:
func loadOverviewCmd(query deck.Querier, filters deck.Filters) bubbletea.Cmd {
	// ...
}

func loadSessionCmd(query deck.Querier, sessionID string) bubbletea.Cmd {
	// ...
}
```

3. Update this `sandbox/main.go`:

```go
// Change to call the regular runDeckTUI function
if err := deckcmder.RunDeckTUI(ctx, mockQuery, filters); err != nil {
	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	os.Exit(1)
}
```

4. Make `runDeckTUI` exported (capitalize it) in `tui.go` so sandbox can use it:

```go
// In cmd/tapes/deck/tui.go
func RunDeckTUI(ctx context.Context, query deck.Querier, filters deck.Filters) error {
	// existing implementation
}

// Update deck.go to call the new name:
func (c *deckCommander) run(ctx context.Context) error {
	// ...
	return RunDeckTUI(ctx, query, filters)  // Changed from runDeckTUI
}
```

### Option 2: Alternative - Simpler but requires some duplication

If you want to avoid changing the main code, you can copy the TUI functions into the sandbox package and work on them there. This is good for rapid prototyping but means your changes need to be ported back.

## Running the Sandbox

```bash
cd cmd/tapes/deck/sandbox
go run .
```

## Customizing Mock Data

Edit `mock_query.go` to:
- Add more sessions
- Change token counts and costs
- Modify session statuses (completed, failed, abandoned)
- Add more detailed messages
- Test edge cases (very long labels, large numbers, etc.)

### Example: Adding a new session

```go
{
	ID:           "sess_custom",
	Label:        "Your custom session",
	Model:        "claude-sonnet-4.5",
	Status:       deck.StatusCompleted,
	StartTime:    now.Add(-1 * time.Hour),
	EndTime:      now,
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

### Example: Testing edge cases

```go
// Very expensive session
{
	TotalCost:    125.50,  // Test large cost formatting
	InputTokens:  5000000, // Test large token counts
	// ...
}

// Very short session
{
	Duration:     5 * time.Second, // Test short durations
	MessageCount: 1,
	// ...
}

// Long label
{
	Label:        "This is an extremely long session label that needs to be truncated properly in the UI",
	// ...
}
```

## UI Development Workflow

1. Make changes to the TUI code in `cmd/tapes/deck/tui.go`
2. Run the sandbox: `go run .`
3. Test your changes with the mock data
4. Adjust styling, layout, colors in lipgloss styles
5. Iterate quickly without waiting for real data

## Design Iteration Tips

- The mock data includes 8 sessions (the max visible in the overview)
- Various models, costs, and statuses for visual testing
- One session (`sess_abc123`) has detailed message data for testing the drill-down view
- Modify colors in `tui.go` by changing the lipgloss style definitions
- Test different terminal sizes by resizing your terminal

## Key Files

- `mock_query.go` - Mock data generation
- `main.go` - Sandbox entry point
- `../tui.go` - The actual TUI implementation (edit this for UI changes)
- `../deck.go` - Command integration

## Next Steps

After you're happy with your UI changes in the sandbox:
1. The changes in `tui.go` are already in your main codebase
2. Test with real data using `tapes deck` command
3. Create a PR with your improvements

## Troubleshooting

**"Cannot use mockQuery as type *deck.Query"**
- You need to implement Option 1 above (create the Querier interface)

**"TUI doesn't start"**
- Make sure you're in the sandbox directory
- Check that all imports are correct
- Verify Go module dependencies are installed

**"No visible changes"**
- Remember to edit `../tui.go`, not files in the sandbox
- The sandbox just provides data, the UI code is in the parent directory
