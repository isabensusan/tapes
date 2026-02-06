# Quick Start Guide

Get the TUI sandbox running in 30 seconds.

## Run It

```bash
cd cmd/tapes/deck/sandbox
./run.sh
```

Or:

```bash
cd cmd/tapes/deck/sandbox
go run .
```

## What You'll See

A fully populated Deck TUI with:
- 8 mock sessions with various costs, tokens, and statuses
- Realistic data for testing layouts
- One session with detailed message data for drill-down testing

## Make UI Changes

1. Open `../tui.go` in your editor
2. Make your changes (styles, layout, text, etc.)
3. Save the file
4. Re-run `./run.sh`
5. See your changes instantly

## Navigation

### Overview Screen
- **j/k** or **↑/↓**: Navigate sessions
- **enter** or **l**: Drill into a session
- **s**: Open sort modal
- **f**: Open filter modal
- **p**: Cycle time period (30d / 3M / 6M)
- **1-8**: Toggle session visibility
- **r**: Replay session (loads and auto-plays)
- **q**: Quit

### Modal Screens (Sort/Filter)
- **j/k** or **↑/↓**: Navigate options
- **enter** or **l**: Select option
- **h** or **esc**: Cancel and return to overview

### Session Detail Screen
- **j/k** or **↑/↓**: Navigate messages
- **h** or **esc**: Back to overview
- **s**: Cycle message sort order
- **r**: Toggle replay mode
- **q**: Quit

## Common Design Tasks

### Change Colors

Edit the style variables in `tui.go`:

```go
var (
    deckTitleStyle      = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("214"))
    deckMutedStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
    deckAccentStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("215"))
    // ... etc
)
```

Color numbers are from the [256-color palette](https://www.ditig.com/256-colors-cheat-sheet).

### Adjust Layout

Look for functions like:
- `viewOverview()` - main dashboard layout
- `viewSession()` - session detail layout
- `viewMetrics()` - metrics section
- `viewCostByModel()` - cost breakdown
- `viewSessionList()` - session table

### Add New Sections

1. Create a new render function (e.g., `viewMyNewSection()`)
2. Call it in `viewOverview()` or `viewSession()`
3. Test with the sandbox

### Test Edge Cases

Edit `mock_query.go` to add sessions with:
- Very long labels
- Large costs ($100+)
- Millions of tokens
- Very short/long durations
- Zero values
- Failed/abandoned statuses

## Tips

- The mock has 8 sessions (max visible in overview)
- Only `sess_abc123` has detailed message data
- Add more sessions in `mock_query.go` if needed
- Terminal size affects layout - test different sizes
- Use lipgloss styles for consistent theming

## Next Steps

Once you're happy with your changes:
1. Your edits are already in `tui.go` (the real code)
2. Test with actual data: `tapes deck` (requires setup)
3. Commit and push your changes

## Need Help?

- See `README.md` for detailed documentation
- Check `tui.go` for existing patterns
- Review lipgloss docs: https://github.com/charmbracelet/lipgloss
