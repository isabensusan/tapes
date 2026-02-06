# Visual Guide to UX Improvements

This guide shows the visual changes made to the Deck TUI interface.

## Overview Screen

### Session List - Before vs After

#### BEFORE
```
sessions (sort: cost, status: all)
────────────────────────────────────────────────────────────────
  label           model        dur     tokens    cost    tools  msgs  status
> 1 Build user a... claude-sono... 1h0m    170.0K  $1.050    23    15  completed
  2 Debug paymen... gpt-4o       45m     121.0K  $0.703    18    12  completed
  3 Refactor API... claude-sono... 30m      68.0K  $0.348     7     8  failed
```

Issues:
- Labels truncated at 14 chars
- Models truncated
- Status colored but hard to scan
- No cost comparison visual
- No clear actions
- Sorting/filtering unclear

#### AFTER
```
sessions (sort: cost, status: all)  [s] sort  [f] filter
────────────────────────────────────────────────────────────────
  label                    model            dur     tokens      cost      tools  msgs  status
> 1 Build user auth system claude-sonnet-4.5 1h0m    170.0K  $$$$  $1.050    23    15  ● completed
  2 Debug payment flow     gpt-4o           45m     121.0K  $$$   $0.703    18    12  ● completed
  3 Refactor API endpoints claude-sonnet-4.5 30m      68.0K  $$    $0.348     7     8  ● failed
  4 Write integration test claude-haiku-4.5  55m     323.0K  $     $0.148    42    28  ● completed
```

Improvements:
- ✓ Labels show 24 chars (much less truncation)
- ✓ Models color-coded (orange=Claude, green=OpenAI, blue=Google)
- ✓ Cost indicators ($-$$$$$) show relative expense at a glance
- ✓ Status circles (colored ●) with white text for better scanning
- ✓ Action buttons `[s] sort  [f] filter` show what keys to press
- ✓ Sorting and filtering actually work

### Color Coding Examples

#### Model Colors by Provider

**Anthropic Models** (Orange/Amber family)
```
claude-opus-4.6      ← Bright orange (#208)
claude-sonnet-4.5    ← Medium orange (#214)
claude-haiku-4.5     ← Light amber (#220)
```

**OpenAI Models** (Green family)
```
gpt-4o               ← Bright green (#46)
gpt-4                ← Medium green (#34)
gpt-4o-mini          ← Light green (#78)
```

**Google Models** (Blue family)
```
gemini-2.0-flash     ← Bright blue (#39)
gemini-1.5-pro       ← Medium blue (#33)
gemma                ← Pale blue (#111)
```

#### Cost Indicators Scale

```
$      $0.009   ← Cheapest (dark gray)
$$     $0.088
$$$    $0.483
$$$$   $1.050
$$$$$  $3.213   ← Most expensive (light gray)
```

The scale is **relative** to sessions in the current view, so it adjusts dynamically.

#### Status Indicators

```
● completed    ← Green circle, white text
● failed       ← Red circle, white text
● abandoned    ← Yellow circle, white text
○ unknown      ← Gray outline, gray text
```

## Modal Dialogs

### Sort Modal (`s` key)

```
╭─────────────────────╮
│  SORT BY            │
│                     │
│ > Total Cost        │ ← Current selection (highlighted)
│   End Time          │
│   Total Tokens      │
│   Duration          │
│                     │
│ ↑↓ navigate • enter select • esc cancel
╰─────────────────────╯
```

Features:
- Shows current selection with cursor `>`
- Current active sort is highlighted
- Clear instructions at bottom
- Centered on screen

### Filter Modal (`f` key)

```
╭─────────────────────╮
│  FILTER BY STATUS   │
│                     │
│   All Sessions      │ ← Current filter
│ > Completed         │ ← Cursor position
│   Failed            │
│   Abandoned         │
│                     │
│ ↑↓ navigate • enter select • esc cancel
╰─────────────────────╯
```

Features:
- Same interaction pattern as sort modal
- Shows all filter options
- Easy to see what's currently applied

## Hero Metrics Panel

### Time Period Selector

```
hero metrics  (press p to change period)
────────────────────────────────────────────────────────────────
 30d   3M   6M                    ← Current period highlighted
```

### Metrics with Comparison

```
TOTAL SPEND    TOKENS USED         AGENT TIME    TOOL CALLS    SUCCESS RATE
$5.978         1.2M in / 564K out  9h33m         602           80%
↓ 13.0% vs prev    ↓ 16.7% vs prev     ↑ 11.1% vs prev  ↓ 4.8% vs prev   ↑ 5.6% vs prev
$0.747 avg     145K / 71K avg      1h11m avg     75 avg        6/8 complete
```

Color coding:
- Green ↓ for cost/time decreases (good)
- Green ↑ for success/usage increases (good)
- Red for negative changes

## Complete Overview Layout

```
tapes deck                                                    last 9h33m · 8 sessions
────────────────────────────────────────────────────────────────────────────────────

hero metrics  (press p to change period)
────────────────────────────────────────────────────────────────────────────────────
 30d   3M   6M

TOTAL SPEND    TOKENS USED         AGENT TIME    TOOL CALLS    SUCCESS RATE
$5.978         1.2M in / 564K out  9h33m         602           80%
↓ 13.0% vs prev    ↓ 16.7% vs prev     ↑ 11.1% vs prev  ↓ 4.8% vs prev   ↑ 5.6% vs prev

$0.747 avg     145K / 71K avg      1h11m avg     75 avg        6/8 complete

cost by model
────────────────────────────────────────────────────────────────────────────────────
* claude-sonnet-4.5  ████████████████████████ $4.611  3 sessions
* gpt-4o             ████████████            $1.186  2 sessions
* claude-haiku-4.5   ████                    $0.236  2 sessions
* gpt-4o-mini        █                       $0.009  1 sessions

sessions (sort: cost, status: all)  [s] sort  [f] filter
────────────────────────────────────────────────────────────────────────────────────
  label                    model            dur     tokens      cost      tools  msgs  status
> 1 Implement caching layer claude-sonnet-4.5 2h15m   579.0K  $$$$$  $3.213    67    42  ● completed
  2 Build user auth system claude-sonnet-4.5 1h0m    170.0K  $$$$  $1.050    23    15  ● completed
  3 Debug payment flow     gpt-4o           45m     121.0K  $$$   $0.703    18    12  ● completed
  4 Fix CSS styling bugs   gpt-4o           35m      88.0K  $$    $0.483    12     9  ● completed
  5 Refactor API endpoints claude-sonnet-4.5 30m      68.0K  $$    $0.348     7     8  ● failed
  6 Write integration test claude-haiku-4.5  55m     323.0K  $     $0.148    42    28  ● completed
  7 Add error monitoring   claude-haiku-4.5  40m     197.0K  $     $0.088    19    13  ● completed
  8 Design database schema gpt-4o-mini      20m      31.0K  $     $0.009     3     5  ● abandoned

j/k up • enter drill • s sort • f status • p period • 1-8 sessions • r replay • q quit
```

## Interactive Elements

### Clickable Actions

All these actions are indicated with visual cues:

```
[s] sort    ← Press 's' to open sort modal
[f] filter  ← Press 'f' to open filter modal
[p] 30d     ← Press 'p' to cycle period (shown in metrics header)
[1-8]       ← Press number to toggle session in calculations
```

### Keyboard Navigation Summary

```
Navigation        Action
──────────────────────────────────────────────
j / k / ↑ / ↓     Move cursor
enter / l         Select / Drill in
h / esc           Back / Cancel
s                 Sort modal
f                 Filter modal
p                 Change period
1-8               Toggle sessions
r                 Replay
q                 Quit
```

## Design Philosophy

### Color Usage Principles

1. **Semantic colors for status**
   - Green = success/positive
   - Red = failure/negative
   - Yellow = warning/abandoned
   - Gray = neutral/unknown

2. **Family colors for providers**
   - Warm tones (orange) = Anthropic
   - Cool tones (green) = OpenAI
   - Blue tones = Google
   - Shades within family = model tiers

3. **Muted colors for indicators**
   - Cost indicators use grayscale
   - Avoids overwhelming the interface
   - Still provides useful information

### Typography Hierarchy

```
Level 1: Title       Bold, Orange (#214)
Level 2: Section     Bold, Light Gray (#252)
Level 3: Headers     Bold, Gray (#246)
Level 4: Values      Regular, Light Gray (#252)
Level 5: Labels      Regular, Gray (#240)
Level 6: Disabled    Regular, Dark Gray (#236)
```

### Spacing & Layout

- Consistent 2-3 space gaps between columns
- Headers separated by horizontal rules
- Modals have 1-2 padding on all sides
- Sections separated by blank lines

## Tips for Customization

### Adjust Cost Indicator Levels

Want more/fewer $ symbols?
```go
// In formatCostIndicator():
symbols := int(ratio*4) + 1  // Change 4 to desired max-1
```

### Change Model Colors

```go
// Pick colors from: https://www.ditig.com/256-colors-cheat-sheet
claudeColors = map[string]string{
    "opus":   "208",  // Your preferred color code
}
```

### Adjust Column Widths

```go
// In viewSessionList():
truncateText(session.Label, 24)  // Change to desired width
```

### Modify Status Symbols

```go
// Try different Unicode symbols:
circle = "●"  // Current (filled circle)
circle = "◉"  // Alternative 1 (bullseye)
circle = "⬤"  // Alternative 2 (large circle)
circle = "•"  // Alternative 3 (bullet)
```

## Testing the Changes

1. Start the sandbox:
   ```bash
   cd cmd/tapes/deck/sandbox
   ./run.sh
   ```

2. Try each feature:
   - Press `s` → Navigate sort options → Select one
   - Press `f` → Navigate filter options → Select one
   - Press `p` → See period change and data update
   - Notice the $ indicators next to costs
   - Notice the colored model names
   - Notice the colored circles for status
   - See how labels are no longer cut off

3. Observe the colors (make sure terminal supports 256 colors):
   - Anthropic models should be orange
   - OpenAI models should be green
   - Status circles should be colored
   - Cost indicators should be gray

Enjoy the improved UX! 🎨
