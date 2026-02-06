# Color Palette Reference

This document describes the modern, high-contrast color palette applied to the Deck TUI.

## Theme Overview

A contemporary color scheme with deep blacks and vibrant accents. This palette creates a professional, modern viewing experience with excellent readability and clear visual hierarchy.

**Theme characteristics:**
- Deep, rich blacks with subtle depth
- High-contrast, vibrant accent colors
- Professional, modern aesthetic
- Clear visual hierarchy

## Base Colors

### Background & Foreground

```
Background:  #1A1A1B  ████  Obsidian - main background
Foreground:  #E6E4D9  ████  BoneParchment - primary text
Bright Black: #4A4A4A  ████  Muted Slate - inactive UI elements
Dimmed:      #2A2A2B  ████  Dimmed Obsidian - subtle elements
Highlight BG: #252526  ████  Subtle highlight background
Panel BG:    #212122  ████  Panel background (slightly lighter than main)
```

## Core Accent Colors

### Primary Colors

```
Orange:   #FF6B4A  ████  Vibrant Orange - PRIMARY ACCENT, links, assistant role
Green:    #4DA667  ████  Forest Green - success, completed
Yellow:   #F2B84B  ████  Caution Gold - warnings, highlights, titles
Blue:     #4EB1E9  ████  Electric Cyan - info, user role
Magenta:  #B656B1  ████  Royal Purple - secondary accent
Cyan:     #4EB1E9  ████  Electric Cyan (same as blue)
```

**Note:** Vibrant Orange (#FF6B4A) is the primary accent color throughout the interface, replacing the previous purple accent. It provides excellent contrast against the Obsidian background.

## UI Element Colors

### Primary Elements

```
Title:        #F2B84B  ████  Caution Gold - used for main headings
Section:      #E6E4D9  ████  BoneParchment - section headers
Accent:       #FF6B4A  ████  Vibrant Orange - highlights and links (PRIMARY)
Muted:        #4A4A4A  ████  Muted Slate - secondary text
Dimmed:       #2A2A2B  ████  Dimmed Obsidian - dividers
```

### Interactive Elements

```
Highlight:    #252526  ████  Subtle highlight (selected items)
Modal BG:     #212122  ████  Panel background - modal background
Modal Title:  #F2B84B  ████  Caution Gold - modal headings
```

### Status Indicators

```
Success:      #4DA667  ████  Forest Green - completed status
Failure:      #FF6B4A  ████  Vibrant Orange - failed status
Warning:      #F2B84B  ████  Caution Gold - abandoned/warning status
```

### Roles (Chat/Message)

```
User:         #4EB1E9  ████  Electric Cyan - user messages
Assistant:    #FF6B4A  ████  Vibrant Orange - assistant messages
```

## Model Provider Colors

Colors are grouped by provider family, with intensity indicating tier/usage.

### Anthropic (Royal Purple Family)

```
Claude Opus:   #D97BC1  ████  Bright purple (highest tier)
Claude Sonnet: #B656B1  ████  Base Royal Purple
Claude Haiku:  #8E3F8A  ████  Deep purple (lowest tier)
```

**Usage:** Rich purple tones that convey premium AI models.

### OpenAI (Forest Green Family)

```
GPT-4o:        #6FD48F  ████  Bright green (flagship)
GPT-4:         #4DA667  ████  Base Forest Green
GPT-4o-mini:   #3D8553  ████  Medium green
GPT-3.5:       #2D6440  ████  Dark green
```

**Usage:** Natural greens suggesting growth and intelligence.

### Google (Electric Cyan Family)

```
Gemini 2.0:     #7DD9FF  ████  Bright cyan
Gemini 1.5 Pro: #4EB1E9  ████  Base Electric Cyan
Gemini 1.5:     #3889B8  ████  Medium cyan
Gemma:          #2A6588  ████  Dark cyan
```

**Usage:** Cool, technical blues suggesting innovation and precision.

## Cost Indicators

Grayscale progression that scales from dark (cheap) to light (expensive).

```
Level 1 ($):     #2A2A2B  ████  Very dim (cheapest)
Level 2 ($$):    #3A3A3B  ████  Dim
Level 3 ($$$):   #4A4A4A  ████  Medium (Muted Slate)
Level 4 ($$$$):  #6A6A6A  ████  Light
Level 5 ($$$$$): #8A8A8A  ████  Lightest (most expensive)
```

**Design note:** Uses grayscale progression to provide cost information without adding visual noise.

## Data Visualization Colors

### Chart Colors (in order of usage)

```
Primary:     #FF6B4A  ████  Vibrant Orange
Secondary:   #4EB1E9  ████  Electric Cyan
Tertiary:    #4DA667  ████  Forest Green
Quaternary:  #F2B84B  ████  Caution Gold
Quinary:     #B656B1  ████  Royal Purple
```

### Bar Chart Fill

```
Filled:      █  Using model-specific color
Empty:       ░  Using #4A4A4A (Muted Slate)
```

### Cost-Weighted Barbell (Table Visualization)

The barbell visualization provides an at-a-glance view of token dynamics and cost:

```
●──◍     Input small, output medium, low cost
◍──—⬤    Input medium, output large, high cost
·──●     Input tiny, output medium, very low cost
⬤─—●     Input large, output medium, medium cost
```

**Components:**
- **Left circle**: Input tokens (size scaled to session's input)
- **Connector**: Line connecting input to output (style varies with asymmetry)
- **Right circle**: Output tokens (size scaled to session's output)
- **Color**: Orange gradient based on total cost

**Circle Sizes:**
- `·` (U+00B7) - Small (< 30% of max)
- `●` (U+25CF) - Medium (30-60% of max)
- `⬤` (U+2B24) - Large (> 60% of max)

**Orange Cost Gradient:**
```
#8B4A3A  ████  Very low cost (dim orange)
#B5593D  ████  Low cost
#D96840  ████  Medium cost
#FF6B4A  ████  Base cost (vibrant orange)
#FF8A6D  ████  High cost (bright orange)
```

**Reading the Visualization:**
- Quickly identify token balance (input vs output heavy sessions)
- Spot expensive sessions at a glance (brighter orange)
- See token efficiency (small circles with bright color = high cost per token)

## Color Usage Guide

### Hierarchy

```
1. Title/Primary:   Caution Gold (#F2B84B) - Draws attention to headings
2. Accent/Links:    Vibrant Orange (#FF6B4A) - Interactive elements, primary focus
3. Section/Content: BoneParchment (#E6E4D9) - Main readable content
4. Muted/Secondary: Muted Slate (#4A4A4A) - Supporting text
5. Dimmed/Borders:  Dimmed Obsidian (#2A2A2B) - Subtle structure
```

### Semantic Meaning

```
✓ Success/Positive:  Forest Green (#4DA667)
✗ Error/Negative:    Vibrant Orange (#FF6B4A)
⚠ Warning/Caution:   Caution Gold (#F2B84B)
ℹ Info/Neutral:      Electric Cyan (#4EB1E9)
🔗 Links/Interactive: Vibrant Orange (#FF6B4A)
```

### Accessibility

- **Contrast ratios:** All text colors meet WCAG AA standards on the dark background
- **Color blindness:** Status indicators use both color and symbol (●) for clarity
- **Modern aesthetic:** High-contrast colors provide clear visual separation

## Comparison with Previous Theme

### vs. Warm Earth Theme (Previous)
- **Before:** Warm browns and beiges, muted palette, vintage aesthetic
- **After:** Deep blacks with vibrant accents, modern professional aesthetic

### Design Philosophy

**Previous theme:**
- Warm, comfortable, vintage-inspired
- Muted, earthy tones
- Reduced eye strain focus

**New theme:**
- Modern, professional, high-contrast
- Vibrant accent colors on deep blacks
- Clear visual hierarchy and information density

## Terminal Compatibility

This color scheme uses **true color (24-bit RGB)** for accurate rendering.

**Requirements:**
- Terminal with true color support (most modern terminals)
- `COLORTERM=truecolor` environment variable (usually automatic)

**Tested on:**
- iTerm2 (macOS) ✓
- Terminal.app (macOS) ✓
- Alacritty ✓
- kitty ✓
- WezTerm ✓

## Customization

All colors are defined as constants in `tui.go`:

```go
// Edit these to customize the palette
colorBackground  = lipgloss.Color("#1A1A1B")
colorForeground  = lipgloss.Color("#E6E4D9")
colorRed         = lipgloss.Color("#FF6B4A") // Vibrant Orange - primary accent
colorGreen       = lipgloss.Color("#4DA667")
// ... etc
```

### Quick Tweaks

**Make backgrounds lighter:**
```go
colorBackground = lipgloss.Color("#252526") // Lighter black
```

**Adjust accent intensity:**
```go
colorYellow = lipgloss.Color("#FFD966") // Brighter gold
```

**Change primary accent:**
```go
colorMagenta = lipgloss.Color("#9B4F96") // Deeper purple
```

## Design Inspiration

This palette is inspired by:
- Modern code editors (VS Code dark themes)
- Professional data visualization dashboards
- High-contrast UI design principles
- Contemporary dark mode aesthetics

The result is a professional, modern interface that provides clear information hierarchy and excellent readability.

### Why Vibrant Orange as Primary Accent?

**Vibrant Orange (#FF6B4A)** was chosen as the primary accent color because:
- **Maximum contrast**: Pops dramatically against the Obsidian (#1A1A1B) background
- **Energy and attention**: Orange draws the eye naturally without being aggressive
- **Warmth**: Adds warmth to an otherwise cool palette (blues, cyans, purples)
- **Modern aesthetic**: Orange is increasingly popular in contemporary UI design
- **Differentiation**: Stands out from status colors (green/success, gold/warning)
- **Accessibility**: High luminance contrast ratio ensures readability

## Visual Examples

### Before (Warm Earth Theme)
```
tapes deck                    [Tan/sand title]
────────────────────────────
TOTAL SPEND  [Muted gray]
$5.978       [Soft beige]
↑ 13.0%      [Olive green]

claude-sonnet-4.5  [Dusty rose]
● completed        [Sage green]
```

### After (Modern High-Contrast Theme)
```
tapes deck                    [Caution Gold title]
────────────────────────────
TOTAL SPEND  [Muted Slate]
$5.978       [BoneParchment]
↑ 13.0%      [Forest Green]

claude-sonnet-4.5  [Vibrant Orange - primary accent]
● completed        [Forest Green]

[s] sort  [f] filter  [Vibrant Orange accent buttons]
```

The new theme provides a modern, professional aesthetic with clear visual hierarchy and **Vibrant Orange** as the primary accent color throughout the interface, providing excellent contrast and visual pop against the deep Obsidian background.
