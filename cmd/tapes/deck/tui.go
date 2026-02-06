package deckcmder

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	bubbletea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/papercomputeco/tapes/pkg/deck"
)

func init() {
	// Force TrueColor profile to fix lipgloss color detection issue
	// See: https://github.com/charmbracelet/lipgloss/issues/439
	renderer := lipgloss.NewRenderer(os.Stdout, termenv.WithProfile(termenv.TrueColor))
	renderer.SetColorProfile(termenv.TrueColor)
	lipgloss.SetDefaultRenderer(renderer)
}

type deckView int

const (
	viewOverview deckView = iota
	viewSession
	viewSortModal
	viewFilterModal
)

type timePeriod int

const (
	period30d timePeriod = iota
	period3m
	period6m
)

type deckModel struct {
	query         deck.Querier
	filters       deck.Filters
	overview      *deck.Overview
	detail        *deck.SessionDetail
	view          deckView
	cursor        int
	messageCursor int
	width         int
	height        int
	sortIndex     int
	statusIndex   int
	messageSort   int
	timePeriod    timePeriod
	modalCursor   int
	trackToggles  map[int]bool
	replayActive  bool
	replayOnLoad  bool
	keys          deckKeyMap
	help          help.Model
}

var (
	// Core color palette - modern, high-contrast design
	colorBackground  = lipgloss.Color("#1A1A1B") // Obsidian - main background
	colorForeground  = lipgloss.Color("#E6E4D9") // BoneParchment - primary text
	colorRed         = lipgloss.Color("#D95433") // Alert Orange
	colorGreen       = lipgloss.Color("#4DA667") // Forest Green
	colorYellow      = lipgloss.Color("#F2B84B") // Caution Gold
	colorBlue        = lipgloss.Color("#4EB1E9") // Electric Cyan
	colorMagenta     = lipgloss.Color("#B656B1") // Royal Purple
	colorCyan        = lipgloss.Color("#4EB1E9") // Electric Cyan (same as blue)
	colorBrightBlack = lipgloss.Color("#4A4A4A") // Muted Slate - inactive elements
	colorDimmed      = lipgloss.Color("#2A2A2B") // Dimmed Obsidian - subtle elements

	// Complementary shades for UI depth
	colorHighlightBg = lipgloss.Color("#252526") // Subtle highlight background
	colorPanelBg     = lipgloss.Color("#212122") // Panel background (slightly lighter than main)

	// UI element styles using the palette
	deckTitleStyle      = lipgloss.NewStyle().Bold(true).Foreground(colorYellow)
	deckMutedStyle      = lipgloss.NewStyle().Foreground(colorBrightBlack)
	deckAccentStyle     = lipgloss.NewStyle().Foreground(colorMagenta)
	deckDimStyle        = lipgloss.NewStyle().Foreground(colorDimmed)
	deckSectionStyle    = lipgloss.NewStyle().Bold(true).Foreground(colorForeground)
	deckDividerStyle    = lipgloss.NewStyle().Foreground(colorDimmed)
	deckMetricLabel     = lipgloss.NewStyle().Foreground(colorBrightBlack).Bold(true)
	deckMetricValue     = lipgloss.NewStyle().Foreground(colorForeground)
	deckHighlightStyle  = lipgloss.NewStyle().Background(colorHighlightBg)
	deckStatusOKStyle   = lipgloss.NewStyle().Foreground(colorGreen)
	deckStatusFailStyle = lipgloss.NewStyle().Foreground(colorRed)
	deckStatusWarnStyle = lipgloss.NewStyle().Foreground(colorYellow)
	deckRoleUserStyle   = lipgloss.NewStyle().Foreground(colorBlue)
	deckRoleAsstStyle   = lipgloss.NewStyle().Foreground(colorMagenta)
	deckModalBgStyle    = lipgloss.NewStyle().Background(colorPanelBg).Foreground(colorForeground).Padding(1, 2)
	deckModalTitleStyle = lipgloss.NewStyle().Bold(true).Foreground(colorYellow).Padding(0, 1)
)

// Model color schemes by provider (intensity indicates tier/usage)
// Using the new color palette
var (
	// Anthropic - Royal Purple family
	claudeColors = map[string]string{
		"opus":   "#D97BC1", // Bright purple (highest tier)
		"sonnet": "#B656B1", // Base Royal Purple
		"haiku":  "#8E3F8A", // Deep purple (lowest tier)
	}
	// OpenAI - Forest Green family
	openaiColors = map[string]string{
		"gpt-4o":      "#6FD48F", // Bright green (main model)
		"gpt-4":       "#4DA667", // Base Forest Green
		"gpt-4o-mini": "#3D8553", // Medium green
		"gpt-3.5":     "#2D6440", // Dark green
	}
	// Google - Electric Cyan family
	googleColors = map[string]string{
		"gemini-2.0":     "#7DD9FF", // Bright cyan
		"gemini-1.5-pro": "#4EB1E9", // Base Electric Cyan
		"gemini-1.5":     "#3889B8", // Medium cyan
		"gemma":          "#2A6588", // Dark cyan
	}
	// Cost indicator colors (grayscale progression)
	costColors = []string{
		"#2A2A2B", // Very dim (cheapest)
		"#3A3A3B", // Dim
		"#4A4A4A", // Medium (Muted Slate)
		"#6A6A6A", // Light
		"#8A8A8A", // Lightest (most expensive)
	}
)

var (
	sortOrder        = []string{"cost", "time", "tokens", "duration"}
	messageSortOrder = []string{"time", "tokens", "cost", "delta"}
	statusFilters    = []string{"", deck.StatusCompleted, deck.StatusFailed, deck.StatusAbandoned}
)

type deckKeyMap struct {
	Up     key.Binding
	Down   key.Binding
	Enter  key.Binding
	Back   key.Binding
	Sort   key.Binding
	Filter key.Binding
	Period key.Binding
	Track  key.Binding
	Replay key.Binding
	Quit   key.Binding
}

func (k deckKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Down, k.Up, k.Enter, k.Back, k.Sort, k.Filter, k.Period, k.Track, k.Replay, k.Quit}
}

func (k deckKeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{{k.Down, k.Up, k.Enter, k.Back}, {k.Sort, k.Filter, k.Period, k.Track, k.Replay, k.Quit}}
}

func defaultKeyMap() deckKeyMap {
	return deckKeyMap{
		Up:     key.NewBinding(key.WithKeys("k", "up"), key.WithHelp("k", "up")),
		Down:   key.NewBinding(key.WithKeys("j", "down"), key.WithHelp("j", "down")),
		Enter:  key.NewBinding(key.WithKeys("enter", "l"), key.WithHelp("enter", "drill")),
		Back:   key.NewBinding(key.WithKeys("h", "esc"), key.WithHelp("h", "back")),
		Sort:   key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "sort")),
		Filter: key.NewBinding(key.WithKeys("f"), key.WithHelp("f", "status")),
		Period: key.NewBinding(key.WithKeys("p"), key.WithHelp("p", "period")),
		Track:  key.NewBinding(key.WithKeys("1", "2", "3", "4", "5", "6", "7", "8"), key.WithHelp("1-8", "sessions")),
		Replay: key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "replay")),
		Quit:   key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	}
}

type sessionLoadedMsg struct {
	detail *deck.SessionDetail
	err    error
}

type overviewLoadedMsg struct {
	overview *deck.Overview
	err      error
}

type replayTickMsg time.Time

// RunDeckTUI starts the deck TUI with the provided query implementation.
// This function is exported to allow sandbox and testing environments to inject mock data.
func RunDeckTUI(ctx context.Context, query deck.Querier, filters deck.Filters) error {
	overview, err := query.Overview(ctx, filters)
	if err != nil {
		return err
	}

	model := newDeckModel(query, filters, overview)

	if filters.Session != "" {
		detail, err := query.SessionDetail(ctx, filters.Session)
		if err != nil {
			return err
		}
		model.view = viewSession
		model.detail = detail
	}

	program := bubbletea.NewProgram(model,
		bubbletea.WithContext(ctx),
		bubbletea.WithAltScreen(),
	)
	_, err = program.Run()
	return err
}

func newDeckModel(query deck.Querier, filters deck.Filters, overview *deck.Overview) deckModel {
	toggles := map[int]bool{}
	for i := range 8 {
		toggles[i] = true
	}

	sortIndex := 0
	for i, sortKey := range sortOrder {
		if sortKey == filters.Sort {
			sortIndex = i
		}
	}

	statusIndex := 0
	for i, status := range statusFilters {
		if status == filters.Status {
			statusIndex = i
		}
	}

	// Determine initial time period from filters
	period := period30d
	if filters.Since > 0 {
		if filters.Since >= 180*24*time.Hour {
			period = period6m
		} else if filters.Since >= 90*24*time.Hour {
			period = period3m
		}
	}

	return deckModel{
		query:        query,
		filters:      filters,
		overview:     overview,
		view:         viewOverview,
		trackToggles: toggles,
		sortIndex:    sortIndex,
		statusIndex:  statusIndex,
		messageSort:  0,
		timePeriod:   period,
		keys:         defaultKeyMap(),
		help:         help.New(),
	}
}

func (m deckModel) Init() bubbletea.Cmd {
	return nil
}

func (m deckModel) Update(msg bubbletea.Msg) (bubbletea.Model, bubbletea.Cmd) {
	switch msg := msg.(type) {
	case bubbletea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case overviewLoadedMsg:
		if msg.err != nil {
			return m, nil
		}
		m.overview = msg.overview
		if m.cursor >= len(m.overview.Sessions) {
			m.cursor = clamp(m.cursor, len(m.overview.Sessions)-1)
		}
		return m, nil
	case sessionLoadedMsg:
		if msg.err != nil {
			return m, nil
		}
		m.detail = msg.detail
		m.messageCursor = 0
		m.view = viewSession
		m.messageSort = 0
		if m.replayOnLoad {
			m.replayOnLoad = false
			m.replayActive = true
			return m, replayTick()
		}
		return m, nil
	case replayTickMsg:
		if !m.replayActive || m.detail == nil {
			return m, nil
		}
		if m.messageCursor >= len(m.sortedMessages())-1 {
			m.replayActive = false
			return m, nil
		}
		m.messageCursor++
		return m, replayTick()
	case bubbletea.KeyMsg:
		return m.handleKey(msg)
	}

	return m, nil
}

func (m deckModel) View() string {
	var base string
	switch m.view {
	case viewOverview:
		base = m.viewOverview()
	case viewSession:
		base = m.viewSession()
	case viewSortModal:
		base = m.viewOverview()
		return m.overlayModal(base, m.viewSortModal())
	case viewFilterModal:
		base = m.viewOverview()
		return m.overlayModal(base, m.viewFilterModal())
	default:
		base = m.viewOverview()
	}
	return base
}

func (m deckModel) handleKey(msg bubbletea.KeyMsg) (bubbletea.Model, bubbletea.Cmd) {
	// Handle modal views
	if m.view == viewSortModal || m.view == viewFilterModal {
		return m.handleModalKey(msg)
	}

	switch msg.String() {
	case "ctrl+c", "q":
		return m, bubbletea.Quit
	case "j", "down":
		return m.moveCursor(1)
	case "k", "up":
		return m.moveCursor(-1)
	case "l", "enter":
		if m.view == viewOverview {
			return m.enterSession()
		}
	case "h", "esc":
		if m.view == viewSession {
			m.view = viewOverview
			m.replayActive = false
		}
	case "s":
		if m.view == viewOverview {
			m.view = viewSortModal
			m.modalCursor = m.sortIndex
			return m, nil
		}
		if m.view == viewSession {
			return m.cycleMessageSort()
		}
	case "f":
		if m.view == viewOverview {
			m.view = viewFilterModal
			m.modalCursor = m.statusIndex
			return m, nil
		}
	case "p":
		if m.view == viewOverview {
			return m.cyclePeriod()
		}
	case "r":
		if m.view == viewSession {
			if m.replayActive {
				m.replayActive = false
				return m, nil
			}
			m.replayActive = true
			m.messageCursor = 0
			return m, replayTick()
		}
		if m.view == viewOverview {
			if len(m.overview.Sessions) == 0 {
				return m, nil
			}
			m.replayOnLoad = true
			return m.enterSession()
		}
	}

	if m.view == viewOverview {
		if idx, ok := numberKey(msg.String()); ok {
			m.toggleTrack(idx)
		}
	}

	return m, nil
}

func (m deckModel) handleModalKey(msg bubbletea.KeyMsg) (bubbletea.Model, bubbletea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, bubbletea.Quit
	case "esc", "h":
		m.view = viewOverview
		return m, nil
	case "j", "down":
		if m.view == viewSortModal {
			m.modalCursor = (m.modalCursor + 1) % len(sortOrder)
		} else if m.view == viewFilterModal {
			m.modalCursor = (m.modalCursor + 1) % len(statusFilters)
		}
		return m, nil
	case "k", "up":
		if m.view == viewSortModal {
			m.modalCursor = (m.modalCursor - 1 + len(sortOrder)) % len(sortOrder)
		} else if m.view == viewFilterModal {
			m.modalCursor = (m.modalCursor - 1 + len(statusFilters)) % len(statusFilters)
		}
		return m, nil
	case "enter", "l":
		if m.view == viewSortModal {
			m.sortIndex = m.modalCursor
			m.filters.Sort = sortOrder[m.sortIndex]
			m.view = viewOverview
			return m, loadOverviewCmd(m.query, m.filters)
		} else if m.view == viewFilterModal {
			m.statusIndex = m.modalCursor
			m.filters.Status = statusFilters[m.statusIndex]
			m.view = viewOverview
			return m, loadOverviewCmd(m.query, m.filters)
		}
	}
	return m, nil
}

func (m deckModel) moveCursor(delta int) (bubbletea.Model, bubbletea.Cmd) {
	if m.view == viewOverview {
		if len(m.overview.Sessions) == 0 {
			return m, nil
		}
		// Limit cursor to first 8 sessions
		maxIdx := min(7, len(m.overview.Sessions)-1)
		m.cursor = clamp(m.cursor+delta, maxIdx)
		return m, nil
	}

	if m.detail == nil || len(m.detail.Messages) == 0 {
		return m, nil
	}
	m.messageCursor = clamp(m.messageCursor+delta, len(m.detail.Messages)-1)
	return m, nil
}

func (m deckModel) enterSession() (bubbletea.Model, bubbletea.Cmd) {
	if len(m.overview.Sessions) == 0 {
		return m, nil
	}

	session := m.overview.Sessions[m.cursor]
	return m, loadSessionCmd(m.query, session.ID)
}

func (m deckModel) cycleSort() (bubbletea.Model, bubbletea.Cmd) {
	m.sortIndex = (m.sortIndex + 1) % len(sortOrder)
	m.filters.Sort = sortOrder[m.sortIndex]
	return m, loadOverviewCmd(m.query, m.filters)
}

func (m deckModel) cycleStatus() (bubbletea.Model, bubbletea.Cmd) {
	m.statusIndex = (m.statusIndex + 1) % len(statusFilters)
	m.filters.Status = statusFilters[m.statusIndex]
	return m, loadOverviewCmd(m.query, m.filters)
}

func (m deckModel) cyclePeriod() (bubbletea.Model, bubbletea.Cmd) {
	m.timePeriod = (m.timePeriod + 1) % 3
	m.filters.Since = periodToDuration(m.timePeriod)
	return m, loadOverviewCmd(m.query, m.filters)
}

func (m deckModel) cycleMessageSort() (bubbletea.Model, bubbletea.Cmd) {
	m.messageSort = (m.messageSort + 1) % len(messageSortOrder)
	if len(m.sortedMessages()) == 0 {
		m.messageCursor = 0
		return m, nil
	}
	m.messageCursor = clamp(m.messageCursor, len(m.sortedMessages())-1)
	return m, nil
}

func (m deckModel) toggleTrack(idx int) {
	if idx < 0 || idx > 7 {
		return
	}
	m.trackToggles[idx] = !m.trackToggles[idx]
}

func (m deckModel) viewOverview() string {
	if m.overview == nil {
		return deckMutedStyle.Render("no data")
	}

	selected, filtered := m.selectedSessions()
	stats := summarizeSessions(selected)

	lastWindow := formatDuration(stats.TotalDuration)
	headerLeft := deckTitleStyle.Render("tapes deck")
	headerRight := deckMutedStyle.Render(m.headerSessionCount(lastWindow, len(selected), len(m.overview.Sessions), filtered))
	header := renderHeaderLine(m.width, headerLeft, headerRight)
	lines := make([]string, 0, 10)
	lines = append(lines, header, renderRule(m.width), "")

	lines = append(lines, m.viewMetrics(stats))
	lines = append(lines, "", m.viewCostByModel(stats), "", m.viewSessionList(), "", m.viewFooter())

	return strings.Join(lines, "\n")
}

func (m deckModel) viewMetrics(stats deckOverviewStats) string {
	// Period selector header with box background for active
	periodLabel := periodToLabel(m.timePeriod)
	periods := []string{"30d", "3M", "6M"}
	periodParts := []string{}
	for _, p := range periods {
		if p == periodLabel {
			// Active period with filled background
			periodParts = append(periodParts, deckHighlightStyle.Render(" "+p+" "))
		} else {
			// Inactive period
			periodParts = append(periodParts, deckMutedStyle.Render(p))
		}
	}
	periodSelector := strings.Join(periodParts, "  ") + "  " + deckDimStyle.Render("(p to change)")

	lines := []string{periodSelector, ""}

	// Calculate metrics
	avgCost := safeDivide(stats.TotalCost, float64(max(1, stats.TotalSessions)))
	avgTime := time.Duration(int64(stats.TotalDuration) / int64(max(1, stats.TotalSessions)))
	avgTools := stats.TotalToolCalls / max(1, stats.TotalSessions)

	// Prepare metric data with comparisons
	type metricData struct {
		label      string
		value      string
		change     string
		changeIcon string
		isPositive bool
	}

	metrics := []metricData{
		{
			label: "TOTAL SPEND",
			value: formatCost(stats.TotalCost),
		},
		{
			label: "TOKENS USED",
			value: fmt.Sprintf("%s in / %s out", formatTokens(stats.InputTokens), formatTokens(stats.OutputTokens)),
		},
		{
			label: "AGENT TIME",
			value: formatDuration(stats.TotalDuration),
		},
		{
			label: "TOOL CALLS",
			value: strconv.Itoa(stats.TotalToolCalls),
		},
		{
			label: "SUCCESS RATE",
			value: formatPercent(stats.SuccessRate),
		},
	}

	// Add comparison data if available
	if m.overview != nil && m.overview.PreviousPeriod != nil {
		prev := m.overview.PreviousPeriod

		// Cost comparison
		if prev.TotalCost > 0 {
			change := ((stats.TotalCost - prev.TotalCost) / prev.TotalCost) * 100
			metrics[0].change = fmt.Sprintf("%.1f%%", abs(change))
			metrics[0].changeIcon = changeArrow(change)
			metrics[0].isPositive = change < 0 // Lower cost is better
		}

		// Tokens comparison
		prevTokens := prev.TotalTokens
		currTokens := stats.InputTokens + stats.OutputTokens
		if prevTokens > 0 {
			change := ((float64(currTokens) - float64(prevTokens)) / float64(prevTokens)) * 100
			metrics[1].change = fmt.Sprintf("%.1f%%", abs(change))
			metrics[1].changeIcon = changeArrow(change)
			metrics[1].isPositive = change > 0 // More tokens means more usage
		}

		// Duration comparison
		if prev.TotalDuration > 0 {
			change := ((float64(stats.TotalDuration) - float64(prev.TotalDuration)) / float64(prev.TotalDuration)) * 100
			metrics[2].change = fmt.Sprintf("%.1f%%", abs(change))
			metrics[2].changeIcon = changeArrow(change)
			metrics[2].isPositive = change > 0 // More time means more work
		}

		// Tool calls comparison
		if prev.TotalToolCalls > 0 {
			change := ((float64(stats.TotalToolCalls) - float64(prev.TotalToolCalls)) / float64(prev.TotalToolCalls)) * 100
			metrics[3].change = fmt.Sprintf("%.1f%%", abs(change))
			metrics[3].changeIcon = changeArrow(change)
			metrics[3].isPositive = change > 0
		}

		// Success rate comparison
		if prev.SuccessRate > 0 {
			change := ((stats.SuccessRate - prev.SuccessRate) / prev.SuccessRate) * 100
			metrics[4].change = fmt.Sprintf("%.1f%%", abs(change))
			metrics[4].changeIcon = changeArrow(change)
			metrics[4].isPositive = change > 0 // Higher success is better
		}
	}

	// Render metrics in a grid
	cols := len(metrics)
	if cols == 0 {
		return strings.Join(lines, "\n")
	}

	lineWidth := m.width
	if lineWidth <= 0 {
		lineWidth = 80
	}

	spaceWidth := (cols - 1) * 3
	colWidth := max((lineWidth-spaceWidth)/cols, 16)

	// Label style with more contrast and bold value style
	labelStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#8A8079")).Bold(true)
	highlightValueStyle := lipgloss.NewStyle().Foreground(colorForeground).Bold(true)
	dimSeparator := deckDimStyle.Render(" │ ")

	// Render labels with separators
	labels := make([]string, 0, cols)
	for i, metric := range metrics {
		labels = append(labels, labelStyle.Render(fitCell(metric.label, colWidth)))
		if i < cols-1 {
			labels = append(labels, dimSeparator)
		}
	}
	lines = append(lines, strings.Join(labels, ""))

	// Render values with separators
	values := make([]string, 0, cols)
	for i, metric := range metrics {
		values = append(values, highlightValueStyle.Render(fitCell(metric.value, colWidth)))
		if i < cols-1 {
			values = append(values, dimSeparator)
		}
	}
	lines = append(lines, strings.Join(values, ""))

	// Render comparisons with color only on arrow
	if m.overview != nil && m.overview.PreviousPeriod != nil {
		lightGrayStyle := lipgloss.NewStyle().Foreground(colorBrightBlack)
		comparisons := make([]string, 0, cols)
		for i, metric := range metrics {
			if metric.change != "" {
				var arrowStyle lipgloss.Style
				if metric.isPositive {
					arrowStyle = deckStatusOKStyle
				} else {
					arrowStyle = deckStatusFailStyle
				}
				// Color only the arrow, rest is light gray
				comp := arrowStyle.Render(metric.changeIcon) + " " + lightGrayStyle.Render(metric.change+" vs prev")
				comparisons = append(comparisons, fitCell(comp, colWidth))
			} else {
				comparisons = append(comparisons, deckMutedStyle.Render(fitCell("—", colWidth)))
			}
			if i < cols-1 {
				comparisons = append(comparisons, dimSeparator)
			}
		}
		lines = append(lines, strings.Join(comparisons, ""))
	}

	// Add average row (no blank line before, pull closer)
	avgValues := []string{
		formatCost(avgCost) + " avg",
		fmt.Sprintf("%s / %s avg", formatTokens(avgTokenCount(stats.InputTokens, stats.TotalSessions)), formatTokens(avgTokenCount(stats.OutputTokens, stats.TotalSessions))),
		formatDuration(avgTime) + " avg",
		fmt.Sprintf("%d avg", avgTools),
		fmt.Sprintf("%d/%d complete", stats.Completed, stats.TotalSessions),
	}
	avgLine := make([]string, 0)
	for i, val := range avgValues {
		avgLine = append(avgLine, deckMutedStyle.Render(fitCell(val, colWidth)))
		if i < cols-1 {
			avgLine = append(avgLine, dimSeparator)
		}
	}
	lines = append(lines, deckMutedStyle.Render(strings.Join(avgLine, "")))

	return strings.Join(lines, "\n")
}

func (m deckModel) viewCostByModel(stats deckOverviewStats) string {
	if len(stats.CostByModel) == 0 {
		return deckMutedStyle.Render("cost by model: no data")
	}

	// Calculate chart dimensions dynamically based on available width
	gap := 4
	availableWidth := m.width

	// Ensure minimum total width
	minTotalWidth := 100
	if availableWidth < minTotalWidth {
		availableWidth = minTotalWidth
	}

	// Split available width between charts (40% cost, 60% status)
	costChartWidth := (availableWidth - gap) * 2 / 5
	statusChartWidth := availableWidth - gap - costChartWidth

	// Cost by model chart
	costLines := m.renderCostByModelChart(stats, costChartWidth)

	// Status chart
	statusLines := m.renderStatusPieChart(stats, statusChartWidth)

	// Combine side by side with gap
	combined := joinColumns(costLines, statusLines, gap)

	return strings.Join(combined, "\n")
}

func (m deckModel) renderCostByModelChart(stats deckOverviewStats, width int) []string {
	// Ensure minimum width
	minWidth := 40
	if width < minWidth {
		width = minWidth
	}

	maxCost := 0.0
	for _, cost := range stats.CostByModel {
		if cost.TotalCost > maxCost {
			maxCost = cost.TotalCost
		}
	}

	// Create box with overlapping title
	title := " cost by model "
	titleLen := len(title)
	leftDash := max(0, (width-titleLen)/2)
	rightDash := max(0, width-titleLen-leftDash)
	topBorder := deckDimStyle.Render("┌"+strings.Repeat("─", leftDash)) + deckMutedStyle.Render(title) + deckDimStyle.Render(strings.Repeat("─", rightDash)+"┐")
	lines := []string{topBorder}

	barWidth := 15 // Bar width for cost visualization

	for _, cost := range sortedModelCosts(stats.CostByModel) {
		bar := renderBar(cost.TotalCost, maxCost, barWidth)
		// Use model color for the bar
		modelColorHex := getModelColor(cost.Model)
		coloredBar := lipgloss.NewStyle().Foreground(lipgloss.Color(modelColorHex)).Render(bar)

		line := fmt.Sprintf(" %-17s %s %s %d", cost.Model, coloredBar, formatCost(cost.TotalCost), cost.SessionCount)
		// Calculate padding to fill the width
		contentWidth := lipgloss.Width(line)
		paddingNeeded := width - contentWidth
		if paddingNeeded < 0 {
			paddingNeeded = 0
		}
		paddedLine := line + strings.Repeat(" ", paddingNeeded)
		lines = append(lines, deckDimStyle.Render("│")+paddedLine+deckDimStyle.Render("│"))
	}

	// Add empty line for spacing
	lines = append(lines, deckDimStyle.Render("│"+strings.Repeat(" ", width)+"│"))

	bottomBorder := deckDimStyle.Render("└" + strings.Repeat("─", width) + "┘")
	lines = append(lines, bottomBorder)

	return lines
}

func (m deckModel) renderStatusPieChart(stats deckOverviewStats, width int) []string {
	// Ensure minimum width
	minWidth := 55
	if width < minWidth {
		width = minWidth
	}

	// Calculate percentages
	completedPct := float64(stats.Completed) / float64(stats.TotalSessions) * 100
	failed := countByStatusInStats(stats, deck.StatusFailed)
	abandoned := countByStatusInStats(stats, deck.StatusAbandoned)
	failedPct := float64(failed) / float64(stats.TotalSessions) * 100
	abandonedPct := float64(abandoned) / float64(stats.TotalSessions) * 100

	// Mock efficiency data
	efficiency := struct {
		perSession float64
		perMinute  float64
		tokPerMin  int
	}{
		perSession: 0.038,
		perMinute:  0.001,
		tokPerMin:  34,
	}

	// Create box
	title := " session status "
	titleLen := len(title)
	leftDash := max(0, (width-titleLen)/2)
	rightDash := max(0, width-titleLen-leftDash)
	topBorder := deckDimStyle.Render("┌"+strings.Repeat("─", leftDash)) + deckMutedStyle.Render(title) + deckDimStyle.Render(strings.Repeat("─", rightDash)+"┐")
	lines := []string{topBorder}

	// Horizontal bar visualization
	barWidth := width - 2 // Account for 1 space padding on each side
	completedWidth := int(float64(barWidth) * completedPct / 100)
	failedWidth := int(float64(barWidth) * failedPct / 100)
	abandonedWidth := barWidth - completedWidth - failedWidth

	bar := deckStatusOKStyle.Render(strings.Repeat("█", completedWidth)) +
		deckStatusFailStyle.Render(strings.Repeat("█", failedWidth)) +
		deckStatusWarnStyle.Render(strings.Repeat("█", abandonedWidth))

	lines = append(lines, deckDimStyle.Render("│")+" "+bar+" "+deckDimStyle.Render("│"))
	lines = append(lines, deckDimStyle.Render("│"+strings.Repeat(" ", width)+"│"))

	// Status breakdown - all on one line horizontally
	legendLine := fmt.Sprintf(" %s completed %2.0f%% (%d)  %s failed %2.0f%% (%d)  %s abandoned %2.0f%% (%d)",
		deckStatusOKStyle.Render("●"), completedPct, stats.Completed,
		deckStatusFailStyle.Render("●"), failedPct, failed,
		deckStatusWarnStyle.Render("●"), abandonedPct, abandoned)

	lines = append(lines,
		deckDimStyle.Render("│")+legendLine+strings.Repeat(" ", max(0, width-lipgloss.Width(legendLine)))+deckDimStyle.Render("│"),
		deckDimStyle.Render("│"+strings.Repeat(" ", width)+"│"),
	)

	// Efficiency metrics - simplified to fit
	efficiencyLine := fmt.Sprintf(" %s %s/sess  %d tok/m",
		deckMutedStyle.Render("eff:"),
		formatCost(efficiency.perSession),
		efficiency.tokPerMin)

	lines = append(lines, deckDimStyle.Render("│")+efficiencyLine+strings.Repeat(" ", max(0, width-lipgloss.Width(efficiencyLine)))+deckDimStyle.Render("│"))

	bottomBorder := deckDimStyle.Render("└" + strings.Repeat("─", width) + "┘")
	lines = append(lines, bottomBorder)

	return lines
}

func getModelColor(model string) string {
	modelLower := strings.ToLower(model)

	// Check for Claude models
	for tier, color := range claudeColors {
		if strings.Contains(modelLower, tier) {
			return color
		}
	}

	// Check for OpenAI models
	for modelName, color := range openaiColors {
		if strings.Contains(modelLower, modelName) || strings.Contains(modelLower, strings.ReplaceAll(modelName, "-", "")) {
			return color
		}
	}

	// Check for Google models
	for modelName, color := range googleColors {
		if strings.Contains(modelLower, modelName) || strings.Contains(modelLower, strings.ReplaceAll(modelName, "-", "")) {
			return color
		}
	}

	return "#BA8161" // Default magenta
}

func countByStatusInStats(stats deckOverviewStats, status string) int {
	switch status {
	case deck.StatusFailed:
		return stats.Failed
	case deck.StatusAbandoned:
		return stats.Abandoned
	default:
		return 0
	}
}

func (m deckModel) viewSessionList() string {
	if len(m.overview.Sessions) == 0 {
		return deckMutedStyle.Render("sessions: no data")
	}

	// Limit to 8 visible sessions
	maxVisible := min(len(m.overview.Sessions), 8)

	status := m.filters.Status
	if status == "" {
		status = "all"
	}

	// Action buttons
	sortBtn := deckAccentStyle.Render("[s]") + " sort"
	filterBtn := deckAccentStyle.Render("[f]") + " filter"
	actions := "  " + sortBtn + "  " + filterBtn

	lines := []string{
		deckSectionStyle.Render(fmt.Sprintf("sessions (sort: %s, status: %s)", m.filters.Sort, status)) + actions,
		renderRule(m.width),
	}

	// Calculate column widths based on actual content
	type rowData struct {
		label         string
		model         string
		modelColored  string
		dur           string
		tokens        string
		costInd       string
		cost          string
		tools         string
		msgs          string
		statusCircle  string
		statusText    string
	}

	rows := make([]rowData, maxVisible)

	// Column width tracking
	maxLabelW := len("label")
	maxModelW := len("model")
	maxDurW := len("dur")
	maxTokensW := len("tokens")
	maxCostIndW := 0 // Calculate from actual data
	maxCostW := len("cost")
	maxToolsW := len("tools")
	maxMsgsW := len("msgs")
	maxStatusW := len("status")

	// First pass: collect data and measure widths
	for i := range maxVisible {
		session := m.overview.Sessions[i]

		rows[i].label = session.Label
		rows[i].model = session.Model
		rows[i].modelColored = colorizeModel(session.Model)
		rows[i].dur = formatDuration(session.Duration)
		rows[i].tokens = formatTokens(session.InputTokens + session.OutputTokens)
		rows[i].costInd = formatCostIndicator(session.TotalCost, m.overview.Sessions)
		rows[i].cost = formatCost(session.TotalCost)
		rows[i].tools = strconv.Itoa(session.ToolCalls)
		rows[i].msgs = strconv.Itoa(session.MessageCount)
		rows[i].statusCircle, rows[i].statusText = formatStatusWithCircle(session.Status)

		// Measure widths (without ANSI codes for models/status)
		if len(rows[i].label) > maxLabelW {
			maxLabelW = len(rows[i].label)
		}
		if len(rows[i].model) > maxModelW {
			maxModelW = len(rows[i].model)
		}
		if len(rows[i].dur) > maxDurW {
			maxDurW = len(rows[i].dur)
		}
		if len(rows[i].tokens) > maxTokensW {
			maxTokensW = len(rows[i].tokens)
		}
		// Measure cost indicator width (strip ANSI codes)
		costIndWidth := lipgloss.Width(rows[i].costInd)
		if costIndWidth > maxCostIndW {
			maxCostIndW = costIndWidth
		}
		if len(rows[i].cost) > maxCostW {
			maxCostW = len(rows[i].cost)
		}
		if len(rows[i].tools) > maxToolsW {
			maxToolsW = len(rows[i].tools)
		}
		if len(rows[i].msgs) > maxMsgsW {
			maxMsgsW = len(rows[i].msgs)
		}
		if len(session.Status) > maxStatusW {
			maxStatusW = len(session.Status)
		}
	}

	// Calculate total width used by fixed columns (excluding label)
	// Format: "  " + rowNum + " " + label + "  " + model + "  " + dur + "  " + tokens + "  " + costInd + " " + cost + "  " + tools + "  " + msgs + "  " + status
	fixedWidth := 2 + 1 + 1 + 2 + maxModelW + 2 + maxDurW + 2 + maxTokensW + 2 + maxCostIndW + 1 + maxCostW + 2 + maxToolsW + 2 + maxMsgsW + 2 + 1 + maxStatusW

	// Expand label column to use remaining width
	availableLabelWidth := m.width - fixedWidth
	if availableLabelWidth > maxLabelW {
		maxLabelW = availableLabelWidth
	}

	// Render header with calculated widths and sort indicator
	sortIndicator := ""
	switch m.filters.Sort {
	case "cost":
		sortIndicator = " ↓"
	case "time":
		sortIndicator = " ↓"
	case "tokens":
		sortIndicator = " ↓"
	case "duration":
		sortIndicator = " ↓"
	}

	headerParts := []string{
		"  " + padRight("label", maxLabelW),
		padRight("model", maxModelW),
		padRight("dur", maxDurW),
		padRight("tokens", maxTokensW),
		padRight("cost"+func() string {
			if m.filters.Sort == "cost" {
				return sortIndicator
			}
			return ""
		}(), maxCostIndW+1+maxCostW),
		padRight("tools", maxToolsW),
		padRight("msgs", maxMsgsW),
		"status",
	}
	lines = append(lines, deckMutedStyle.Render(strings.Join(headerParts, "  ")))

	// Second pass: render rows with consistent widths
	for i := range maxVisible {
		rowNum := strconv.Itoa(i + 1)

		// Build row with proper padding
		// Pad cost indicator to ensure alignment
		costIndPadded := padRightWithColor(rows[i].costInd, "", maxCostIndW)

		parts := []string{
			rowNum + " " + padRight(rows[i].label, maxLabelW),
			padRightWithColor(rows[i].modelColored, rows[i].model, maxModelW),
			padRight(rows[i].dur, maxDurW),
			padRight(rows[i].tokens, maxTokensW),
			costIndPadded + " " + padRight(rows[i].cost, maxCostW),
			padRight(rows[i].tools, maxToolsW),
			padRight(rows[i].msgs, maxMsgsW),
			rows[i].statusCircle + " " + rows[i].statusText,
		}

		line := strings.Join(parts, "  ")

		// Add cursor marker for selected row
		if i == m.cursor {
			line = deckHighlightStyle.Render(">" + line)
		} else {
			line = " " + line
		}

		lines = append(lines, line)
	}

	return strings.Join(lines, "\n")
}

func (m deckModel) viewSession() string {
	if m.detail == nil {
		return deckMutedStyle.Render("no session selected")
	}

	statusStyle := statusStyleFor(m.detail.Summary.Status)
	statusDot := statusStyle.Render("●")
	headerLeft := deckTitleStyle.Render("⏏ tapes deck › " + m.detail.Summary.Label)
	headerRight := deckMutedStyle.Render(fmt.Sprintf("%s · %s %s", m.detail.Summary.ID, statusDot, m.detail.Summary.Status))
	header := renderHeaderLine(m.width, headerLeft, headerRight)
	lines := make([]string, 0, 20)
	lines = append(lines, header, renderRule(m.width), "")

	lines = append(lines, deckSectionStyle.Render("session"), renderRule(m.width))
	lines = append(lines, deckMutedStyle.Render("MODEL           DURATION        INPUT COST      OUTPUT COST     TOTAL"))
	lines = append(lines, fmt.Sprintf("%-15s %-15s %-14s %-14s %s",
		truncateText(m.detail.Summary.Model, 15),
		formatDuration(m.detail.Summary.Duration),
		formatCost(m.detail.Summary.InputCost),
		formatCost(m.detail.Summary.OutputCost),
		formatCost(m.detail.Summary.TotalCost),
	))

	lines = append(lines, deckMutedStyle.Render(fmt.Sprintf("%-15s %-15s %-14s %-14s",
		"",
		"",
		formatTokens(m.detail.Summary.InputTokens)+" tokens",
		formatTokens(m.detail.Summary.OutputTokens)+" tokens",
	)))

	inputRate, outputRate := costPerMTok(m.detail.Summary.InputCost, m.detail.Summary.InputTokens), costPerMTok(m.detail.Summary.OutputCost, m.detail.Summary.OutputTokens)
	lines = append(lines, deckMutedStyle.Render(fmt.Sprintf("%-15s %-15s $%.2f/$%.2f MTok",
		"",
		"",
		inputRate,
		outputRate,
	)))

	inputPercent, outputPercent := splitPercent(m.detail.Summary.InputCost, m.detail.Summary.OutputCost)
	lines = append(lines, "")
	lines = append(lines, renderSplitBar("input", inputPercent, 26))
	lines = append(lines, renderSplitBar("output", outputPercent, 26))

	costPerMessage := safeDivide(m.detail.Summary.TotalCost, float64(max(1, m.detail.Summary.MessageCount)))
	costPerMinute := costPerMinute(m.detail.Summary.TotalCost, m.detail.Summary.Duration)
	toolsPerTurn := float64(m.detail.Summary.ToolCalls) / float64(max(1, m.detail.Summary.MessageCount))
	lines = append(lines, "")
	lines = append(lines, deckMutedStyle.Render(fmt.Sprintf("cost/message: %s    cost/minute: %s    tools/turn: %.1f",
		formatCost(costPerMessage),
		formatCost(costPerMinute),
		toolsPerTurn,
	)))

	screenHeight := m.height
	if screenHeight <= 0 {
		screenHeight = 40
	}
	footerHeight := 2
	remaining := max(screenHeight-len(lines)-footerHeight, 8)
	gap := 3
	leftWidth := max((m.width-gap)*2/3, 30)
	rightWidth := m.width - gap - leftWidth
	if rightWidth < 24 {
		rightWidth = 24
		leftWidth = m.width - gap - rightWidth
	}

	leftBlock := m.renderTimelineBlock(leftWidth, remaining)
	rightBlock := m.renderDetailBlock(rightWidth, remaining)
	lines = append(lines, joinColumns(leftBlock, rightBlock, gap)...)

	lines = append(lines, "", m.viewSessionFooter())

	return strings.Join(lines, "\n")
}

func (m deckModel) viewFooter() string {
	helpText := "j down • k up • enter drill • h back • s sort • f status • p period • 1-8 sessions • r replay • q quit"
	return deckMutedStyle.Render(helpText)
}

func (m deckModel) viewSessionFooter() string {
	return deckMutedStyle.Render(m.help.View(m.keys))
}

func (m deckModel) viewSortModal() string {
	lines := []string{
		deckModalTitleStyle.Render("SORT BY"),
		"",
	}

	sortLabels := map[string]string{
		"cost":     "Total Cost",
		"time":     "End Time",
		"tokens":   "Total Tokens",
		"duration": "Duration",
	}

	for i, sortKey := range sortOrder {
		label := sortLabels[sortKey]
		if label == "" {
			label = sortKey
		}

		cursor := "  "
		if i == m.modalCursor {
			cursor = "> "
			label = deckHighlightStyle.Render(label)
		} else if i == m.sortIndex {
			label = deckAccentStyle.Render(label)
		}

		lines = append(lines, cursor+label)
	}

	lines = append(lines, "", deckMutedStyle.Render("↑↓ navigate • enter select • esc cancel"))

	return deckModalBgStyle.Render(strings.Join(lines, "\n"))
}

func (m deckModel) viewFilterModal() string {
	lines := []string{
		deckModalTitleStyle.Render("FILTER BY STATUS"),
		"",
	}

	filterLabels := map[string]string{
		"":                    "All Sessions",
		deck.StatusCompleted:  "Completed",
		deck.StatusFailed:     "Failed",
		deck.StatusAbandoned:  "Abandoned",
	}

	for i, status := range statusFilters {
		label := filterLabels[status]
		if label == "" {
			label = "Unknown"
		}

		cursor := "  "
		if i == m.modalCursor {
			cursor = "> "
			label = deckHighlightStyle.Render(label)
		} else if i == m.statusIndex {
			label = deckAccentStyle.Render(label)
		}

		lines = append(lines, cursor+label)
	}

	lines = append(lines, "", deckMutedStyle.Render("↑↓ navigate • enter select • esc cancel"))

	return deckModalBgStyle.Render(strings.Join(lines, "\n"))
}

func (m deckModel) overlayModal(base, modal string) string {
	baseLines := strings.Split(base, "\n")
	modalLines := strings.Split(modal, "\n")

	// Center the modal
	modalWidth := lipgloss.Width(modalLines[0])
	modalHeight := len(modalLines)

	startY := max((m.height-modalHeight)/2, 2)
	startX := max((m.width-modalWidth)/2, 0)

	// Overlay modal on base
	for i, modalLine := range modalLines {
		y := startY + i
		if y >= 0 && y < len(baseLines) {
			baseLine := baseLines[y]
			baseWidth := lipgloss.Width(baseLine)

			if startX < baseWidth {
				// Calculate how much of the modal to show
				before := ""
				after := ""

				// Get portion before modal
				if startX > 0 {
					beforeWidth := 0
					for _, r := range baseLine {
						if beforeWidth >= startX {
							break
						}
						before += string(r)
						beforeWidth++
					}
				}

				// Get portion after modal
				afterStart := startX + lipgloss.Width(modalLine)
				if afterStart < baseWidth {
					currentWidth := 0
					for _, r := range baseLine {
						if currentWidth >= afterStart {
							after += string(r)
						}
						currentWidth++
					}
				}

				baseLines[y] = before + modalLine + after
			}
		}
	}

	return strings.Join(baseLines, "\n")
}

func loadOverviewCmd(query deck.Querier, filters deck.Filters) bubbletea.Cmd {
	return func() bubbletea.Msg {
		overview, err := query.Overview(context.Background(), filters)
		return overviewLoadedMsg{overview: overview, err: err}
	}
}

func loadSessionCmd(query deck.Querier, sessionID string) bubbletea.Cmd {
	return func() bubbletea.Msg {
		detail, err := query.SessionDetail(context.Background(), sessionID)
		return sessionLoadedMsg{detail: detail, err: err}
	}
}

func replayTick() bubbletea.Cmd {
	return bubbletea.Tick(300*time.Millisecond, func(t time.Time) bubbletea.Msg {
		return replayTickMsg(t)
	})
}

func sortedModelCosts(costs map[string]deck.ModelCost) []deck.ModelCost {
	items := make([]deck.ModelCost, 0, len(costs))
	for _, cost := range costs {
		items = append(items, cost)
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].TotalCost > items[j].TotalCost
	})

	return items
}

func numberKey(key string) (int, bool) {
	switch key {
	case "1", "2", "3", "4", "5", "6", "7", "8":
		return int(key[0] - '1'), true
	default:
		return 0, false
	}
}

func clamp(value, upper int) int {
	if value < 0 {
		return 0
	}
	if value > upper {
		return upper
	}
	return value
}

func periodToDuration(p timePeriod) time.Duration {
	switch p {
	case period30d:
		return 30 * 24 * time.Hour
	case period3m:
		return 90 * 24 * time.Hour
	case period6m:
		return 180 * 24 * time.Hour
	default:
		return 30 * 24 * time.Hour
	}
}

func periodToLabel(p timePeriod) string {
	switch p {
	case period30d:
		return "30d"
	case period3m:
		return "3M"
	case period6m:
		return "6M"
	default:
		return "30d"
	}
}

func changeArrow(change float64) string {
	if change > 0 {
		return "↑"
	}
	if change < 0 {
		return "↓"
	}
	return "→"
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func formatCostIndicator(cost float64, allSessions []deck.SessionSummary) string {
	if len(allSessions) == 0 {
		return deckMutedStyle.Render("$")
	}

	// Find min and max costs
	minCost := cost
	maxCost := cost
	for _, s := range allSessions {
		if s.TotalCost < minCost {
			minCost = s.TotalCost
		}
		if s.TotalCost > maxCost {
			maxCost = s.TotalCost
		}
	}

	// Normalize cost to 0-1 range
	var ratio float64
	if maxCost > minCost {
		ratio = (cost - minCost) / (maxCost - minCost)
	} else {
		ratio = 0.5
	}

	// Map to $ symbols (1-5)
	symbols := int(ratio*4) + 1
	if symbols > 5 {
		symbols = 5
	}
	if symbols < 1 {
		symbols = 1
	}

	// Create indicator with color
	indicator := strings.Repeat("$", symbols)
	colorIndex := symbols - 1
	if colorIndex >= len(costColors) {
		colorIndex = len(costColors) - 1
	}

	style := lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: costColors[colorIndex], Dark: costColors[colorIndex]})
	return style.Render(indicator)
}

func colorizeModel(model string) string {
	modelLower := strings.ToLower(model)

	// Check for Claude models
	for tier, color := range claudeColors {
		if strings.Contains(modelLower, tier) {
			return lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: color, Dark: color}).Render(model)
		}
	}

	// Check for OpenAI models
	for modelName, color := range openaiColors {
		if strings.Contains(modelLower, modelName) || strings.Contains(modelLower, strings.ReplaceAll(modelName, "-", "")) {
			return lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: color, Dark: color}).Render(model)
		}
	}

	// Check for Google models
	for modelName, color := range googleColors {
		if strings.Contains(modelLower, modelName) || strings.Contains(modelLower, strings.ReplaceAll(modelName, "-", "")) {
			return lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: color, Dark: color}).Render(model)
		}
	}

	// Default color for unknown models
	return deckMutedStyle.Render(model)
}

func formatStatusWithCircle(status string) (string, string) {
	var circle string
	text := status

	switch status {
	case deck.StatusCompleted:
		circle = deckStatusOKStyle.Render("●")
		text = lipgloss.NewStyle().Foreground(colorForeground).Render(text)
	case deck.StatusFailed:
		circle = deckStatusFailStyle.Render("●")
		text = lipgloss.NewStyle().Foreground(colorForeground).Render(text)
	case deck.StatusAbandoned:
		circle = deckStatusWarnStyle.Render("●")
		text = lipgloss.NewStyle().Foreground(colorForeground).Render(text)
	default:
		circle = deckMutedStyle.Render("○")
		text = deckMutedStyle.Render(text)
	}

	return circle, text
}

func formatCost(value float64) string {
	return fmt.Sprintf("$%.3f", value)
}

func formatTokens(value int64) string {
	if value >= 1_000_000 {
		return fmt.Sprintf("%.1fM", float64(value)/1_000_000.0)
	}
	if value >= 1_000 {
		return fmt.Sprintf("%.1fK", float64(value)/1_000.0)
	}
	return strconv.FormatInt(value, 10)
}

func formatDuration(value time.Duration) string {
	if value <= 0 {
		return "0s"
	}

	minutes := int(value.Minutes())
	seconds := int(value.Seconds()) % 60
	hours := minutes / 60
	minutes %= 60
	if hours > 0 {
		return fmt.Sprintf("%dh%dm", hours, minutes)
	}
	if minutes > 0 {
		return fmt.Sprintf("%dm%ds", minutes, seconds)
	}
	return fmt.Sprintf("%ds", seconds)
}

func formatPercent(value float64) string {
	return fmt.Sprintf("%.0f%%", value*100)
}

func truncateText(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	if limit <= 3 {
		return value[:limit]
	}
	return value[:limit-3] + "..."
}

func renderBar(value, ceiling float64, width int) string {
	if ceiling <= 0 {
		return strings.Repeat("░", width)
	}
	ratio := value / ceiling
	filled := min(max(int(ratio*float64(width)), 0), width)
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}

func renderHeaderLine(width int, left, right string) string {
	lineWidth := width
	if lineWidth <= 0 {
		lineWidth = 80
	}
	leftWidth := lipgloss.Width(left)
	rightWidth := lipgloss.Width(right)
	if leftWidth+rightWidth+1 >= lineWidth {
		return strings.TrimSpace(left + " " + right)
	}
	spacing := lineWidth - leftWidth - rightWidth
	return left + strings.Repeat(" ", spacing) + right
}

func renderRule(width int) string {
	lineWidth := width
	if lineWidth <= 0 {
		lineWidth = 80
	}
	return deckDividerStyle.Render(strings.Repeat("─", lineWidth))
}

func renderMetricRow(width int, items []string, style lipgloss.Style) string {
	if len(items) == 0 {
		return ""
	}
	lineWidth := width
	if lineWidth <= 0 {
		lineWidth = 80
	}
	cols := len(items)
	spaceWidth := (cols - 1) * 2
	colWidth := max((lineWidth-spaceWidth)/cols, 12)
	parts := make([]string, 0, len(items))
	for _, item := range items {
		parts = append(parts, style.Render(fitCell(item, colWidth)))
	}
	return strings.Join(parts, "  ")
}

func fitCell(value string, width int) string {
	if width <= 0 {
		return value
	}
	if lipgloss.Width(value) > width {
		return truncateText(value, width)
	}
	return value + strings.Repeat(" ", width-lipgloss.Width(value))
}

func avgTokenCount(total int64, count int) int64 {
	if count <= 0 {
		return 0
	}
	return total / int64(count)
}

func statusStyleFor(status string) lipgloss.Style {
	switch status {
	case deck.StatusCompleted:
		return deckStatusOKStyle
	case deck.StatusFailed:
		return deckStatusFailStyle
	case deck.StatusAbandoned:
		return deckStatusWarnStyle
	default:
		return deckMutedStyle
	}
}

func splitPercent(inputCost, outputCost float64) (float64, float64) {
	total := inputCost + outputCost
	if total <= 0 {
		return 0, 0
	}
	return (inputCost / total) * 100, (outputCost / total) * 100
}

func renderSplitBar(label string, percent float64, width int) string {
	if width <= 0 {
		width = 24
	}
	filled := min(max(int((percent/100)*float64(width)), 0), width)
	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
	return fmt.Sprintf("%s %s  %2.0f%%", label, bar, percent)
}

func renderSectionDivider(width int, title string) string {
	lineWidth := width
	if lineWidth <= 0 {
		lineWidth = 80
	}
	label := fmt.Sprintf("─── %s ", title)
	remaining := lineWidth - lipgloss.Width(label) - 2
	if remaining < 0 {
		return "  " + label
	}
	return "  " + label + strings.Repeat("─", remaining)
}

func (m deckModel) renderTimelineBlock(width, height int) []string {
	lines := []string{renderSectionDivider(width, fmt.Sprintf("timeline (sort: %s)", messageSortOrder[m.messageSort]))}
	if m.detail == nil || len(m.detail.Messages) == 0 {
		lines = append(lines, deckMutedStyle.Render("no messages"))
		return padLines(lines, width, height)
	}
	if height < 3 {
		height = 3
	}
	maxVisible := max(height-1, 1)

	messages := m.sortedMessages()
	start, end := visibleRange(len(messages), m.messageCursor, maxVisible)
	for i := start; i < end; i++ {
		msg := messages[i]
		cursor := " "
		if i == m.messageCursor {
			cursor = ">"
		}

		role := roleLabel(msg.Role)
		tools := formatTools(msg.ToolCalls)
		line := renderTimelineLine(
			width,
			cursor,
			msg.Timestamp.Format("15:04:05"),
			role,
			formatTokensDetail(msg.TotalTokens),
			formatCost(msg.TotalCost),
			tools,
			formatDelta(msg.Delta),
		)

		if i == m.messageCursor {
			line = deckHighlightStyle.Render(line)
		}

		lines = append(lines, line)
	}

	return padLines(lines, width, height)
}

func (m deckModel) renderDetailBlock(width, height int) []string {
	lines := []string{renderSectionDivider(width, "details | message")}
	if m.detail == nil || len(m.detail.Messages) == 0 {
		lines = append(lines, deckMutedStyle.Render("no message"))
		return padLines(lines, width, height)
	}
	if height < 3 {
		height = 3
	}
	messages := m.sortedMessages()
	if len(messages) == 0 {
		lines = append(lines, deckMutedStyle.Render("no message"))
		return padLines(lines, width, height)
	}
	msg := messages[m.messageCursor]
	role := roleLabel(msg.Role)

	lines = append(lines,
		"role: "+role,
		fmt.Sprintf("time: %s  delta: %s", msg.Timestamp.Format("15:04:05"), formatDelta(msg.Delta)),
		fmt.Sprintf("tokens: in %s  out %s  total %s", formatTokensDetail(msg.InputTokens), formatTokensDetail(msg.OutputTokens), formatTokensDetail(msg.TotalTokens)),
		fmt.Sprintf("cost:   in %s  out %s  total %s", formatCost(msg.InputCost), formatCost(msg.OutputCost), formatCost(msg.TotalCost)),
	)

	tools := ""
	if len(msg.ToolCalls) > 0 {
		tools = "tools: " + strings.Join(msg.ToolCalls, " ")
	}
	if tools != "" {
		lines = append(lines, wrapText(tools, max(20, width-2))...)
	}

	text := strings.TrimSpace(msg.Text)
	if text != "" {
		lines = append(lines, "message:")
		lines = append(lines, wrapText(text, max(20, width-2))...)
	}

	return padLines(lines, width, height)
}

func renderTimelineLine(width int, cursor, timestamp, role, tokens, cost, tools, delta string) string {
	lineWidth := width
	if lineWidth <= 0 {
		lineWidth = 80
	}
	gap := 2
	cursorWidth := 1
	timeWidth := 8
	roleWidth := 12
	tokensWidth := 9
	costWidth := 7
	deltaWidth := 6
	baseWidth := cursorWidth + timeWidth + roleWidth + tokensWidth + costWidth + deltaWidth + gap*6
	toolWidth := max(lineWidth-baseWidth, 0)

	columns := []string{
		fitCell(cursor, cursorWidth),
		fitCell(timestamp, timeWidth),
		fitCell(role, roleWidth),
		fitCellRight(tokens, tokensWidth),
		fitCellRight(cost, costWidth),
		fitCellRight(delta, deltaWidth),
	}

	if toolWidth > 0 {
		columns = append(columns, fitCell(truncateText(tools, toolWidth), toolWidth))
	} else {
		columns = append(columns, "")
	}

	return strings.Join(columns, "  ")
}

type deckOverviewStats struct {
	TotalSessions  int
	TotalCost      float64
	InputTokens    int64
	OutputTokens   int64
	TotalDuration  time.Duration
	TotalToolCalls int
	SuccessRate    float64
	Completed      int
	Failed         int
	Abandoned      int
	CostByModel    map[string]deck.ModelCost
}

func summarizeSessions(sessions []deck.SessionSummary) deckOverviewStats {
	stats := deckOverviewStats{
		TotalSessions: len(sessions),
		CostByModel:   map[string]deck.ModelCost{},
	}
	for _, session := range sessions {
		stats.TotalCost += session.TotalCost
		stats.InputTokens += session.InputTokens
		stats.OutputTokens += session.OutputTokens
		stats.TotalDuration += session.Duration
		stats.TotalToolCalls += session.ToolCalls
		switch session.Status {
		case deck.StatusCompleted:
			stats.Completed++
		case deck.StatusFailed:
			stats.Failed++
		case deck.StatusAbandoned:
			stats.Abandoned++
		}

		modelCost := stats.CostByModel[session.Model]
		modelCost.Model = session.Model
		modelCost.InputTokens += session.InputTokens
		modelCost.OutputTokens += session.OutputTokens
		modelCost.InputCost += session.InputCost
		modelCost.OutputCost += session.OutputCost
		modelCost.TotalCost += session.TotalCost
		modelCost.SessionCount++
		stats.CostByModel[session.Model] = modelCost
	}
	if stats.TotalSessions > 0 {
		stats.SuccessRate = float64(stats.Completed) / float64(stats.TotalSessions)
	}
	return stats
}

func (m deckModel) selectedSessions() ([]deck.SessionSummary, bool) {
	if m.overview == nil || len(m.overview.Sessions) == 0 {
		return nil, false
	}

	maxVisible := min(7, len(m.overview.Sessions)-1)
	filtered := false
	for i := 0; i <= maxVisible; i++ {
		if !m.trackToggles[i] {
			filtered = true
			break
		}
	}
	if !filtered {
		return m.overview.Sessions, false
	}

	selected := make([]deck.SessionSummary, 0, maxVisible+1)
	for i := 0; i <= maxVisible; i++ {
		if m.trackToggles[i] {
			selected = append(selected, m.overview.Sessions[i])
		}
	}

	return selected, true
}

func (m deckModel) headerSessionCount(lastWindow string, selected, total int, filtered bool) string {
	if filtered {
		return fmt.Sprintf("last %s · %d/%d sessions", lastWindow, selected, total)
	}
	return fmt.Sprintf("last %s · %d sessions", lastWindow, total)
}

func (m deckModel) sortedMessages() []deck.SessionMessage {
	if m.detail == nil || len(m.detail.Messages) == 0 {
		return nil
	}
	messages := make([]deck.SessionMessage, len(m.detail.Messages))
	copy(messages, m.detail.Messages)
	sortKey := messageSortOrder[m.messageSort%len(messageSortOrder)]
	sort.SliceStable(messages, func(i, j int) bool {
		switch sortKey {
		case "tokens":
			if messages[i].TotalTokens == messages[j].TotalTokens {
				return messages[i].Timestamp.Before(messages[j].Timestamp)
			}
			return messages[i].TotalTokens > messages[j].TotalTokens
		case "cost":
			if messages[i].TotalCost == messages[j].TotalCost {
				return messages[i].Timestamp.Before(messages[j].Timestamp)
			}
			return messages[i].TotalCost > messages[j].TotalCost
		case "delta":
			if messages[i].Delta == messages[j].Delta {
				return messages[i].Timestamp.Before(messages[j].Timestamp)
			}
			return messages[i].Delta > messages[j].Delta
		default:
			return messages[i].Timestamp.Before(messages[j].Timestamp)
		}
	})

	return messages
}

func padLines(lines []string, width, height int) []string {
	if height <= 0 {
		return []string{}
	}
	if width <= 0 {
		width = 1
	}
	result := make([]string, 0, height)
	for _, line := range lines {
		result = append(result, padRight(line, width))
		if len(result) >= height {
			return result[:height]
		}
	}
	for len(result) < height {
		result = append(result, strings.Repeat(" ", width))
	}
	return result
}

func padRight(value string, width int) string {
	if len(value) >= width {
		return value
	}
	return value + strings.Repeat(" ", width-len(value))
}

func padRightWithColor(coloredValue string, plainValue string, width int) string {
	// Use lipgloss.Width to get the visual width (without ANSI codes)
	visualWidth := lipgloss.Width(coloredValue)
	if visualWidth >= width {
		return coloredValue
	}
	return coloredValue + strings.Repeat(" ", width-visualWidth)
}

func joinColumns(left, right []string, gap int) []string {
	maxLines := max(len(right), len(left))
	lines := make([]string, 0, maxLines)
	gapSpace := strings.Repeat(" ", gap)
	for i := range maxLines {
		leftLine := ""
		if i < len(left) {
			leftLine = left[i]
		}
		rightLine := ""
		if i < len(right) {
			rightLine = right[i]
		}
		lines = append(lines, leftLine+gapSpace+rightLine)
	}
	return lines
}

func visibleRange(total, cursor, size int) (int, int) {
	if total <= 0 || size <= 0 {
		return 0, 0
	}
	if total <= size {
		return 0, total
	}
	if cursor < 0 {
		cursor = 0
	}
	if cursor >= total {
		cursor = total - 1
	}
	start := max(cursor-(size/2), 0)
	end := start + size
	if end > total {
		end = total
		start = max(end-size, 0)
	}
	return start, end
}

func costPerMTok(cost float64, tokens int64) float64 {
	if tokens <= 0 {
		return 0
	}
	return (cost / float64(tokens)) * 1_000_000
}

func safeDivide(value, divisor float64) float64 {
	if divisor == 0 {
		return 0
	}
	return value / divisor
}

func costPerMinute(totalCost float64, duration time.Duration) float64 {
	minutes := duration.Minutes()
	if minutes <= 0 {
		return 0
	}
	return totalCost / minutes
}

func formatDelta(value time.Duration) string {
	if value <= 0 {
		return ""
	}
	return "+" + formatDuration(value)
}

func formatTokensDetail(value int64) string {
	if value < 10_000 {
		return formatInt(value) + " tok"
	}
	return formatTokens(value) + " tok"
}

func formatInt(value int64) string {
	str := strconv.FormatInt(value, 10)
	if len(str) <= 3 {
		return str
	}
	var parts []string
	for len(str) > 3 {
		parts = append([]string{str[len(str)-3:]}, parts...)
		str = str[:len(str)-3]
	}
	if str != "" {
		parts = append([]string{str}, parts...)
	}
	return strings.Join(parts, ",")
}

func formatTools(toolCalls []string) string {
	if len(toolCalls) == 0 {
		return ""
	}
	list := strings.Join(toolCalls, " ")
	return "⚡" + list
}

func roleLabel(role string) string {
	switch role {
	case "assistant":
		return deckRoleAsstStyle.Render("● assistant")
	case "user":
		return deckRoleUserStyle.Render("○ user")
	default:
		return role
	}
}

func fitCellRight(value string, width int) string {
	if width <= 0 {
		return value
	}
	if lipgloss.Width(value) >= width {
		return value
	}
	return strings.Repeat(" ", width-lipgloss.Width(value)) + value
}

func wrapText(text string, width int) []string {
	if width <= 0 {
		return []string{text}
	}
	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{""}
	}
	lines := []string{}
	current := ""
	for _, word := range words {
		if current == "" {
			current = word
			continue
		}
		if lipgloss.Width(current)+1+lipgloss.Width(word) <= width {
			current = current + " " + word
			continue
		}
		lines = append(lines, current)
		current = word
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}
