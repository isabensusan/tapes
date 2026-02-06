# Metrics & Table Improvements

This document describes the refinements made to the metrics section and table layout.

## Metrics Section Improvements

### 1. Removed "hero metrics" Header

**Before:**
```
hero metrics  (press p to change period)
────────────────────────────────────────
 30d   3M   6M
```

**After:**
```
 30d   3M   6M  (p to change)
```

**Benefits:**
- Cleaner, less cluttered
- More space for actual metrics
- Period selector is immediately visible

### 2. Simplified Period Change Instruction

**Before:** "(press p to change period)"
**After:** "(p to change)"

**Placement:** Now appears directly next to the period selector

### 3. Added Visual Separators Between Metrics

**Before:**
```
TOTAL SPEND   TOKENS USED        AGENT TIME
$5.978        1.2M in / 564K out 9h33m
```

**After:**
```
TOTAL SPEND │ TOKENS USED         │ AGENT TIME
$5.978      │ 1.2M in / 564K out  │ 9h33m
```

**Benefits:**
- Clear visual separation between metrics
- Easier to scan columns
- Dim separator doesn't add noise

### 4. Lighter Labels

**Before:** Dark gray labels (#544A45)
**After:** Bright black labels (#544A45) - slightly lighter perception

The labels are now more subtle, allowing the values to stand out more.

### 5. Highlighted Main Numbers

**Before:** Regular weight, beige color
**After:** **Bold** weight, beige color

Main metric values are now bold, making them immediately eye-catching.

**Visual impact:**
```
Before: $5.978          (regular weight)
After:  $5.978          (bold)
```

### 6. Refined Comparison Display

**Before:** Entire comparison colored
```
↓ 13.0% vs prev   (all green)
```

**After:** Only arrow colored, rest light gray
```
↓ 13.0% vs prev   (green arrow, gray text)
```

**Benefits:**
- Less visual noise
- Arrow clearly indicates direction
- Text remains readable in muted tone

### 7. Tighter Vertical Spacing

**Before:**
```
$5.978

$0.747 avg      (blank line between)
```

**After:**
```
$5.978
$0.747 avg      (no blank line)
```

Average values now sit closer to their parent metrics for better grouping.

## Complete Metrics Layout

```
 30d   3M   6M  (p to change)

TOTAL SPEND │ TOKENS USED         │ AGENT TIME    │ TOOL CALLS │ SUCCESS RATE
$5.978      │ 1.2M in / 564K out  │ 9h33m         │ 602        │ 80%
↓ 13.0% vs prev │ ↓ 16.7% vs prev     │ ↑ 11.1% vs prev   │ ↓ 4.8% vs prev │ ↑ 5.6% vs prev
$0.747 avg  │ 145K / 71K avg      │ 1h11m avg     │ 75 avg     │ 6/8 complete
```

**Visual hierarchy:**
1. Period selector (top, highlighted)
2. Metric labels (dim, uppercase)
3. Main values (bold, bright)
4. Comparisons (arrows colored, text dim)
5. Averages (muted gray)

## Table Improvements

### Normalized Column Widths

**Problem:** Columns had fixed widths, making the table look broken when content varied.

**Before:**
```
label                    model            dur     tokens      cost
Build user auth...       claude-sonnet... 1h0m    170.0K      $1.050
Implement caching...     claude-s...      2h15m   579.0K      $3.213
```

Notice how:
- Labels get truncated unnecessarily
- Model names are cut off
- Columns don't align properly

**After:**
```
label                       model              dur    tokens   cost
Build user auth system      claude-sonnet-4.5  1h0m   170.0K   $1.050
Implement caching layer     claude-sonnet-4.5  2h15m  579.0K   $3.213
```

Each column is exactly as wide as its widest content.

### Column Width Calculation

The table now uses a two-pass algorithm:

**Pass 1: Measure**
```
For each row:
  - Measure actual content length
  - Track maximum width per column
```

**Pass 2: Render**
```
For each row:
  - Pad each cell to column's max width
  - Ensure consistent spacing
```

### Benefits

1. **No unnecessary truncation** - Labels show full text when space allows
2. **Perfect alignment** - All rows have identical column widths
3. **Dynamic adaptation** - Width adjusts to actual data
4. **Professional appearance** - Clean, organized table

## Column Specifications

### Fixed Elements
```
Cursor:  1 char  " " or ">"
Toggle:  1 char  "1-8" or "-"
Space:   1 char  separator
```

### Dynamic Columns (width = max content length)
```
Label:   Variable  (e.g., "Build user auth system")
Model:   Variable  (e.g., "claude-sonnet-4.5")
Dur:     Variable  (e.g., "2h15m")
Tokens:  Variable  (e.g., "579.0K")
Cost:    Variable  ($$$$ + cost value)
Tools:   Variable  (e.g., "67")
Msgs:    Variable  (e.g., "42")
Status:  Variable  (● + status text)
```

### Spacing Between Columns
```
All columns separated by:  "  " (2 spaces)
```

## Color Handling in Table

The table now properly handles colored text (models, status) when calculating widths:

**colorizeModel()** returns styled text:
```go
lipgloss.NewStyle().Foreground(color).Render(model)
```

**Column width calculation** uses plain text:
```go
maxModelW = max(maxModelW, len(session.Model))  // Plain text length
```

**Rendering** uses colored text with proper padding:
```go
padRightWithColor(coloredModel, plainModel, maxModelW)
```

This ensures:
- Width calculations are accurate
- ANSI codes don't affect alignment
- Colors display correctly

## Implementation Details

### New Helper Function

```go
func padRightWithColor(coloredValue string, plainValue string, width int) string {
    visualWidth := lipgloss.Width(coloredValue)
    if visualWidth >= width {
        return coloredValue
    }
    return coloredValue + strings.Repeat(" ", width-visualWidth)
}
```

**Purpose:** Pad colored strings while accounting for ANSI escape codes.

### Row Data Structure

```go
type rowData struct {
    label         string   // Plain text
    model         string   // Plain text
    modelColored  string   // With ANSI codes
    dur           string
    tokens        string
    costInd       string
    cost          string
    tools         string
    msgs          string
    statusCircle  string
    statusText    string
}
```

**Purpose:** Pre-compute all cell values and track both plain and colored versions.

## Before & After Comparison

### Metrics Section

**Before:**
```
hero metrics  (press p to change period)
────────────────────────────────────────────────────────────────
 30d   3M   6M

TOTAL SPEND    TOKENS USED         AGENT TIME
$5.978         1.2M in / 564K out  9h33m
↓ 13.0% vs prev    ↓ 16.7% vs prev     ↑ 11.1% vs prev

$0.747 avg     145K / 71K avg      1h11m avg
```

**After:**
```
 30d   3M   6M  (p to change)

TOTAL SPEND │ TOKENS USED         │ AGENT TIME
$5.978      │ 1.2M in / 564K out  │ 9h33m
↓ 13.0% vs prev │ ↓ 16.7% vs prev     │ ↑ 11.1% vs prev
$0.747 avg  │ 145K / 71K avg      │ 1h11m avg
```

### Table

**Before:**
```
  label                    model            dur     tokens      cost
> 1 Build user auth...     claude-sono...   1h0m    170.0K      $1.050
  2 Implement cachin...    claude-s...      2h15m   579.0K      $3.213
```

**After:**
```
  label                       model              dur    tokens   cost
> 1 Build user auth system   claude-sonnet-4.5  1h0m   170.0K   $$$$ $1.050
  2 Implement caching layer  claude-sonnet-4.5  2h15m  579.0K   $$$$$ $3.213
```

## Testing

Run the sandbox to see the improvements:

```bash
cd cmd/tapes/deck/sandbox
./run.sh
```

### What to Look For

**Metrics:**
- [ ] No "hero metrics" header
- [ ] "(p to change)" next to period selector
- [ ] Vertical separators (│) between metrics
- [ ] Bold main values
- [ ] Only arrows colored in comparisons
- [ ] Average row sits closer to metrics

**Table:**
- [ ] All labels fully visible (no truncation)
- [ ] Model names completely shown
- [ ] Perfect column alignment
- [ ] Consistent spacing in all rows
- [ ] Cost indicators properly aligned

## Design Rationale

### Metrics Section

**Goal:** Reduce visual clutter while improving information hierarchy

**Approach:**
1. Remove redundant headers
2. Use visual separators instead of spacing
3. Emphasize values over labels
4. Reduce color where it doesn't add meaning
5. Tighten spacing for better grouping

**Result:** Cleaner, more scannable metrics panel

### Table

**Goal:** Professional, aligned table that adapts to content

**Approach:**
1. Calculate dynamic column widths
2. Ensure perfect alignment across rows
3. Handle colored text properly
4. Prevent unnecessary truncation

**Result:** Clean, readable table that looks like a proper data grid

Both improvements maintain the warm, earthy color palette while significantly improving usability and visual appeal.
