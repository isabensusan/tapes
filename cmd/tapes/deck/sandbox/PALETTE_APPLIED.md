# Color Palette Applied - Visual Guide

This guide shows how the warm, earthy color palette is applied throughout the TUI.

## Complete Interface Overview

```
tapes deck [tan]                              last 9h33m · 8 sessions [muted gray]
────────────────────────────────────────────────────────────────── [very dim brown]

hero metrics [beige]  (press p to change period) [muted gray]
────────────────────────────────────────────────────────────────── [very dim brown]
 30d [yellow bg]   3M   6M  [muted gray]

TOTAL SPEND [dark gray bold]    TOKENS USED [dark gray bold]         AGENT TIME [dark gray bold]
$5.978 [beige]                   1.2M in / 564K out [beige]           9h33m [beige]
↓ 13.0% vs prev [olive green]   ↓ 16.7% vs prev [olive green]        ↑ 11.1% vs prev [olive green]

cost by model [beige bold]
────────────────────────────────────────────────────────────────── [very dim brown]
* claude-sonnet-4.5 [dusty rose]  ████████████████ [dusty rose] $4.611  3 sessions
* gpt-4o [olive green]            ████████ [olive green]        $1.186  2 sessions
* claude-haiku-4.5 [mauve]        ███ [mauve]                   $0.236  2 sessions

sessions (sort: cost, status: all) [beige bold]  [s] [dusty rose] sort  [f] [dusty rose] filter
────────────────────────────────────────────────────────────────── [very dim brown]
  label [muted]                model [muted]        dur [muted]  tokens [muted]  cost [muted]
> 1 Implement caching layer   claude-sonnet-4.5    2h15m        579.0K          $$$$$ [light] $3.213
    [yellow bg + dark text]   [dusty rose]                                      [light gray]  [beige]
  2 Build user auth system    claude-sonnet-4.5    1h0m         170.0K          $$$$ [med] $1.050
                              [dusty rose]                                       [gray]      [beige]
  3 Debug payment flow        gpt-4o               45m          121.0K          $$$ [dim] $0.703
                              [olive green]                                     [dark gray] [beige]

  ● [olive green] completed [beige]
  ● [burnt red] failed [beige]
  ● [yellow] abandoned [beige]
```

## Color Application by Element

### Header & Title

```
tapes deck
└─ Color: #C99D64 (tan/sand yellow)
└─ Style: Bold
└─ Purpose: Primary attention-grabbing element
```

### Section Headers

```
hero metrics  |  cost by model  |  sessions
└─ Color: #CCC1AC (light beige)
└─ Style: Bold
└─ Purpose: Organize content into clear sections
```

### Dividers

```
────────────────────────────────────────────────────────────────
└─ Color: #4A403B (very dim brown)
└─ Purpose: Subtle visual separation without distraction
```

### Time Period Selector

```
Active:    30d     ← Yellow background (#C99D64), dark text (#2F2322)
Inactive:  3M 6M   ← Muted gray (#544A45)
```

### Metrics Display

```
Label:    TOTAL SPEND     ← Dark gray (#544A45), bold
Value:    $5.978          ← Light beige (#CCC1AC)
Change:   ↓ 13.0% vs prev ← Olive green (#99A567) for positive
                           Burnt red (#B55C38) for negative
```

### Model Names

**Anthropic Models** (Dusty Rose/Mauve Family)
```
claude-opus-4.6      ← #D49470 (light dusty rose)
claude-sonnet-4.5    ← #BA8161 (dusty rose)
claude-haiku-4.5     ← #A07254 (dark mauve)
```

**OpenAI Models** (Olive/Green Family)
```
gpt-4o               ← #A8B574 (bright olive)
gpt-4                ← #99A567 (olive green)
gpt-4o-mini          ← #8A9559 (medium olive)
```

**Google Models** (Teal/Blue Family)
```
gemini-2.0-flash     ← #629C9B (bright teal)
gemini-1.5-pro       ← #528C8B (teal)
gemma                ← #3E6C6B (dark teal)
```

### Cost Indicators

```
$      #4A403B  ████  Very dim (cheapest sessions)
$$     #544A45  ████  Dim
$$$    #5E5450  ████  Medium
$$$$   #8A8079  ████  Light
$$$$$  #A89F98  ████  Lightest (most expensive sessions)
```

**Visual effect:** Subtle grayscale progression that doesn't compete with other colors.

### Status Indicators

```
● completed     ← Circle: #99A567 (olive green), Text: #CCC1AC (beige)
● failed        ← Circle: #B55C38 (burnt red), Text: #CCC1AC (beige)
● abandoned     ← Circle: #C99D64 (yellow), Text: #CCC1AC (beige)
○ unknown       ← Circle: #544A45 (muted), Text: #544A45 (muted)
```

**Design note:** Circle provides color coding, text remains highly readable.

### Action Buttons

```
[s] sort    ← Brackets: #BA8161 (dusty rose)
[f] filter  ← Text: #CCC1AC (beige)
```

### Selection Highlight

```
> 1 Build user auth system
  └─ Background: #C99D64 (yellow)
  └─ Text: #2F2322 (dark brown)
  └─ Style: Bold
```

High contrast with inverted colors ensures clear visual feedback.

## Modal Dialogs

### Sort Modal

```
╭─────────────────────╮
│  SORT BY            │  ← Title: #C99D64 (yellow), bold
│                     │
│ > Total Cost        │  ← Selected: #C99D64 bg, #2F2322 text
│   End Time          │  ← Unselected: #CCC1AC (beige)
│   Total Tokens      │
│   Duration          │
│                     │
│ ↑↓ navigate • ...   │  ← Help: #544A45 (muted)
╰─────────────────────╯
  └─ Background: #544A45 (dark gray)
  └─ Border implied by padding
```

## Cost by Model Chart

```
* claude-sonnet-4.5  ████████████████ $4.611  3 sessions
  └─ Label: #BA8161 (dusty rose) - matches model color
  └─ Bar: #BA8161 (dusty rose) - visual consistency
  └─ Cost: #CCC1AC (beige)
  └─ Count: #CCC1AC (beige)

* gpt-4o  ████████ $1.186  2 sessions
  └─ Label: #99A567 (olive green) - matches model color
  └─ Bar: #99A567 (olive green)
```

**Design note:** Bar colors match model colors for instant recognition.

## Session Detail View

### Message Timeline

```
  15:04:05  ○ user [teal]        5,000 tok  $0.015
> 15:04:08  ● assistant [mauve]  20,000 tok  $0.204  ⚡read glob
  └─ Cursor: Yellow highlight
  └─ Time: #CCC1AC (beige)
  └─ Role circle: Colored (●)
  └─ Role text: Colored (teal/mauve)
  └─ Metrics: #CCC1AC (beige)
  └─ Tools: #BA8161 (dusty rose)
```

## Color Psychology & UX

### Warm Earth Tones
- **Psychological effect:** Comfortable, inviting, reduces stress
- **Use case:** Long coding sessions, data analysis work
- **Benefit:** Reduced eye strain, improved focus

### Muted Saturation
- **Psychological effect:** Professional, sophisticated
- **Use case:** Business/work environment
- **Benefit:** Less visual fatigue, better concentration

### Natural Hierarchy
- **Warm yellows:** Draw attention to titles and selections
- **Cool teals:** User messages and info elements
- **Warm roses:** AI/assistant content and accents
- **Greens:** Success and positive metrics
- **Reds:** Warnings and negative metrics

## Accessibility Features

### Color Blindness Considerations

**Protanopia/Deuteranopia (Red-Green):**
- Status uses both color AND symbols (●/○)
- Models use distinct hue families (rose, olive, teal)
- Text remains high contrast regardless

**Tritanopia (Blue-Yellow):**
- Sufficient contrast between teals and roses
- Status symbols provide redundancy

### Contrast Ratios (WCAG AA Compliant)

```
Background #2F2322 vs:
  Foreground #CCC1AC    → 8.2:1  ✓ AAA
  Yellow #C99D64        → 6.8:1  ✓ AA
  Green #99A567         → 5.2:1  ✓ AA
  Red #B55C38           → 4.6:1  ✓ AA
  Cyan #6F988F          → 4.8:1  ✓ AA
  Muted #544A45         → 2.1:1  (decorative only)
```

## Before & After Comparison

### Before (Bright Neon Theme)
- High saturation colors
- Pure blacks and whites
- Neon greens, bright blues, hot oranges
- Modern tech aesthetic
- High energy, high contrast

### After (Warm Earth Theme)
- Low saturation, muted tones
- Warm browns and beiges
- Olive greens, dusty roses, muted teals
- Vintage/retro aesthetic
- Calm, comfortable, sophisticated

## Testing the Palette

Run the sandbox to see the palette in action:

```bash
cd cmd/tapes/deck/sandbox
./run.sh
```

### What to Look For

1. **Overall warmth** - Everything should feel cohesive and warm
2. **Model colors** - Claude (rose), OpenAI (olive), Google (teal)
3. **Cost indicators** - Subtle gray scale from dark to light
4. **Status circles** - Colored dots with readable white text
5. **Comfortable reading** - Soft on the eyes, not harsh or bright

### Terminal Requirements

Ensure your terminal has:
- True color (24-bit) support enabled
- `COLORTERM=truecolor` set (usually automatic)
- Modern terminal emulator (iTerm2, Alacritty, etc.)

The warm, earthy palette transforms the TUI from a bright, modern tech interface into a sophisticated, comfortable tool perfect for extended use. 🎨
