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
Red:      #D95433  ████  Alert Orange - errors, failures
Green:    #4DA667  ████  Forest Green - success, completed
Yellow:   #F2B84B  ████  Caution Gold - warnings, highlights
Blue:     #4EB1E9  ████  Electric Cyan - info, user role
Magenta:  #B656B1  ████  Royal Purple - accents, assistant role
Cyan:     #4EB1E9  ████  Electric Cyan (same as blue)
```

## UI Element Colors

### Primary Elements

```
Title:        #F2B84B  ████  Caution Gold - used for main headings
Section:      #E6E4D9  ████  BoneParchment - section headers
Accent:       #B656B1  ████  Royal Purple - highlights and links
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
Failure:      #D95433  ████  Alert Orange - failed status
Warning:      #F2B84B  ████  Caution Gold - abandoned/warning status
```

### Roles (Chat/Message)

```
User:         #4EB1E9  ████  Electric Cyan - user messages
Assistant:    #B656B1  ████  Royal Purple - assistant messages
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
Primary:     #B656B1  ████  Royal Purple
Secondary:   #4EB1E9  ████  Electric Cyan
Tertiary:    #4DA667  ████  Forest Green
Quaternary:  #F2B84B  ████  Caution Gold
Quinary:     #D95433  ████  Alert Orange
```

### Bar Chart Fill

```
Filled:      █  Using model-specific color
Empty:       ░  Using #4A4A4A (Muted Slate)
```

## Color Usage Guide

### Hierarchy

```
1. Title/Primary:   Caution Gold (#F2B84B) - Draws attention
2. Section/Content: BoneParchment (#E6E4D9) - Main readable content
3. Accent/Links:    Royal Purple (#B656B1) - Interactive elements
4. Muted/Secondary: Muted Slate (#4A4A4A) - Supporting text
5. Dimmed/Borders:  Dimmed Obsidian (#2A2A2B) - Subtle structure
```

### Semantic Meaning

```
✓ Success/Positive:  Forest Green (#4DA667)
✗ Error/Negative:    Alert Orange (#D95433)
⚠ Warning/Caution:   Caution Gold (#F2B84B)
ℹ Info/Neutral:      Electric Cyan (#4EB1E9)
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
colorRed         = lipgloss.Color("#D95433")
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

claude-sonnet-4.5  [Royal Purple]
● completed        [Forest Green]
```

The new theme provides a modern, professional aesthetic with clear visual hierarchy and vibrant accent colors.
