package main

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/papercomputeco/tapes/pkg/deck"
)

// MockQuery provides fake data for the TUI sandbox
type MockQuery struct {
	overview *deck.Overview
	sessions map[string]*deck.SessionDetail
}

func NewMockQuery() *MockQuery {
	// Generate mock sessions with various characteristics
	now := time.Now()
	sessions := []deck.SessionSummary{
		{
			ID:           "sess_abc123",
			Label:        "Build user auth system",
			Model:        "claude-sonnet-4.5",
			Status:       deck.StatusCompleted,
			StartTime:    now.Add(-2 * time.Hour),
			EndTime:      now.Add(-1 * time.Hour),
			Duration:     1 * time.Hour,
			InputTokens:  125000,
			OutputTokens: 45000,
			InputCost:    0.375,
			OutputCost:   0.675,
			TotalCost:    1.050,
			ToolCalls:    23,
			MessageCount: 15,
		},
		{
			ID:           "sess_def456",
			Label:        "Debug payment flow",
			Model:        "gpt-4o",
			Status:       deck.StatusCompleted,
			StartTime:    now.Add(-5 * time.Hour),
			EndTime:      now.Add(-4 * time.Hour),
			Duration:     45 * time.Minute,
			InputTokens:  89000,
			OutputTokens: 32000,
			InputCost:    0.223,
			OutputCost:   0.480,
			TotalCost:    0.703,
			ToolCalls:    18,
			MessageCount: 12,
		},
		{
			ID:           "sess_ghi789",
			Label:        "Refactor API endpoints",
			Model:        "claude-sonnet-4.5",
			Status:       deck.StatusFailed,
			StartTime:    now.Add(-8 * time.Hour),
			EndTime:      now.Add(-7 * time.Hour),
			Duration:     30 * time.Minute,
			InputTokens:  56000,
			OutputTokens: 12000,
			InputCost:    0.168,
			OutputCost:   0.180,
			TotalCost:    0.348,
			ToolCalls:    7,
			MessageCount: 8,
		},
		{
			ID:           "sess_jkl012",
			Label:        "Write integration tests",
			Model:        "claude-haiku-4.5",
			Status:       deck.StatusCompleted,
			StartTime:    now.Add(-12 * time.Hour),
			EndTime:      now.Add(-11 * time.Hour),
			Duration:     55 * time.Minute,
			InputTokens:  234000,
			OutputTokens: 89000,
			InputCost:    0.059,
			OutputCost:   0.089,
			TotalCost:    0.148,
			ToolCalls:    42,
			MessageCount: 28,
		},
		{
			ID:           "sess_mno345",
			Label:        "Design database schema",
			Model:        "gpt-4o-mini",
			Status:       deck.StatusAbandoned,
			StartTime:    now.Add(-15 * time.Hour),
			EndTime:      now.Add(-14 * time.Hour),
			Duration:     20 * time.Minute,
			InputTokens:  23000,
			OutputTokens: 8000,
			InputCost:    0.003,
			OutputCost:   0.006,
			TotalCost:    0.009,
			ToolCalls:    3,
			MessageCount: 5,
		},
		{
			ID:           "sess_pqr678",
			Label:        "Implement caching layer",
			Model:        "claude-sonnet-4.5",
			Status:       deck.StatusCompleted,
			StartTime:    now.Add(-20 * time.Hour),
			EndTime:      now.Add(-18 * time.Hour),
			Duration:     2*time.Hour + 15*time.Minute,
			InputTokens:  456000,
			OutputTokens: 123000,
			InputCost:    1.368,
			OutputCost:   1.845,
			TotalCost:    3.213,
			ToolCalls:    67,
			MessageCount: 42,
		},
		{
			ID:           "sess_stu901",
			Label:        "Fix CSS styling bugs",
			Model:        "gpt-4o",
			Status:       deck.StatusCompleted,
			StartTime:    now.Add(-24 * time.Hour),
			EndTime:      now.Add(-23 * time.Hour),
			Duration:     35 * time.Minute,
			InputTokens:  67000,
			OutputTokens: 21000,
			InputCost:    0.168,
			OutputCost:   0.315,
			TotalCost:    0.483,
			ToolCalls:    12,
			MessageCount: 9,
		},
		{
			ID:           "sess_vwx234",
			Label:        "Add error monitoring",
			Model:        "claude-haiku-4.5",
			Status:       deck.StatusCompleted,
			StartTime:    now.Add(-30 * time.Hour),
			EndTime:      now.Add(-29 * time.Hour),
			Duration:     40 * time.Minute,
			InputTokens:  145000,
			OutputTokens: 52000,
			InputCost:    0.036,
			OutputCost:   0.052,
			TotalCost:    0.088,
			ToolCalls:    19,
			MessageCount: 13,
		},
	}

	// Build cost by model aggregation
	costByModel := make(map[string]deck.ModelCost)
	var totalCost float64
	var inputTokens, outputTokens int64
	var totalDuration time.Duration
	var totalToolCalls int
	completed := 0

	for _, session := range sessions {
		totalCost += session.TotalCost
		inputTokens += session.InputTokens
		outputTokens += session.OutputTokens
		totalDuration += session.Duration
		totalToolCalls += session.ToolCalls

		if session.Status == deck.StatusCompleted {
			completed++
		}

		modelCost := costByModel[session.Model]
		modelCost.Model = session.Model
		modelCost.InputTokens += session.InputTokens
		modelCost.OutputTokens += session.OutputTokens
		modelCost.InputCost += session.InputCost
		modelCost.OutputCost += session.OutputCost
		modelCost.TotalCost += session.TotalCost
		modelCost.SessionCount++
		costByModel[session.Model] = modelCost
	}

	// Generate comparison data for previous period
	// Simulate slightly different metrics (e.g., 15% lower cost, 20% fewer tokens)
	previousPeriod := &deck.PeriodComparison{
		TotalCost:      totalCost * 1.15,      // Previous period was 15% more expensive
		TotalTokens:    int64(float64(inputTokens+outputTokens) * 1.20), // 20% more tokens
		TotalDuration:  time.Duration(float64(totalDuration) * 0.90),    // 10% less time
		TotalToolCalls: int(float64(totalToolCalls) * 1.05),             // 5% more tool calls
		SuccessRate:    (float64(completed) / float64(len(sessions))) * 0.95, // 5% lower success
		Completed:      int(float64(completed) * 0.90), // 10% fewer completions
	}

	overview := &deck.Overview{
		Sessions:       sessions,
		TotalCost:      totalCost,
		TotalTokens:    inputTokens + outputTokens,
		InputTokens:    inputTokens,
		OutputTokens:   outputTokens,
		TotalDuration:  totalDuration,
		TotalToolCalls: totalToolCalls,
		SuccessRate:    float64(completed) / float64(len(sessions)),
		Completed:      completed,
		Failed:         1,
		Abandoned:      1,
		CostByModel:    costByModel,
		PreviousPeriod: previousPeriod,
	}

	// Create detailed session data for the first session
	details := make(map[string]*deck.SessionDetail)
	baseTime := now.Add(-2 * time.Hour)
	messages := []deck.SessionMessage{
		{
			Hash:         "msg_001",
			Role:         "user",
			Model:        "claude-sonnet-4.5",
			Timestamp:    baseTime,
			Delta:        0,
			InputTokens:  5000,
			OutputTokens: 0,
			TotalTokens:  5000,
			InputCost:    0.015,
			OutputCost:   0.000,
			TotalCost:    0.015,
			ToolCalls:    []string{},
			Text:         "I need to implement a complete user authentication system with JWT tokens. Can you help me set this up?",
		},
		{
			Hash:         "msg_002",
			Role:         "assistant",
			Model:        "claude-sonnet-4.5",
			Timestamp:    baseTime.Add(3 * time.Second),
			Delta:        3 * time.Second,
			InputTokens:  8000,
			OutputTokens: 12000,
			TotalTokens:  20000,
			InputCost:    0.024,
			OutputCost:   0.180,
			TotalCost:    0.204,
			ToolCalls:    []string{"read", "glob"},
			Text:         "I'll help you implement a JWT authentication system. Let me first check your existing code structure.",
		},
		{
			Hash:         "msg_003",
			Role:         "user",
			Model:        "claude-sonnet-4.5",
			Timestamp:    baseTime.Add(45 * time.Second),
			Delta:        42 * time.Second,
			InputTokens:  2000,
			OutputTokens: 0,
			TotalTokens:  2000,
			InputCost:    0.006,
			OutputCost:   0.000,
			TotalCost:    0.006,
			ToolCalls:    []string{},
			Text:         "Yes, please proceed with the implementation",
		},
		{
			Hash:         "msg_004",
			Role:         "assistant",
			Model:        "claude-sonnet-4.5",
			Timestamp:    baseTime.Add(52 * time.Second),
			Delta:        7 * time.Second,
			InputTokens:  15000,
			OutputTokens: 8000,
			TotalTokens:  23000,
			InputCost:    0.045,
			OutputCost:   0.120,
			TotalCost:    0.165,
			ToolCalls:    []string{"write", "edit", "edit"},
			Text:         "I'll create the authentication middleware and JWT token handling functions.",
		},
		{
			Hash:         "msg_005",
			Role:         "user",
			Model:        "claude-sonnet-4.5",
			Timestamp:    baseTime.Add(2 * time.Minute),
			Delta:        1*time.Minute + 8*time.Second,
			InputTokens:  3000,
			OutputTokens: 0,
			TotalTokens:  3000,
			InputCost:    0.009,
			OutputCost:   0.000,
			TotalCost:    0.009,
			ToolCalls:    []string{},
			Text:         "Can you also add password hashing with bcrypt?",
		},
		{
			Hash:         "msg_006",
			Role:         "assistant",
			Model:        "claude-sonnet-4.5",
			Timestamp:    baseTime.Add(2*time.Minute + 8*time.Second),
			Delta:        8 * time.Second,
			InputTokens:  18000,
			OutputTokens: 10000,
			TotalTokens:  28000,
			InputCost:    0.054,
			OutputCost:   0.150,
			TotalCost:    0.204,
			ToolCalls:    []string{"edit", "bash"},
			Text:         "Adding bcrypt password hashing to the user model and authentication functions.",
		},
	}

	details["sess_abc123"] = &deck.SessionDetail{
		Summary:       sessions[0],
		Messages:      messages,
		ToolFrequency: map[string]int{"read": 4, "write": 3, "edit": 8, "glob": 2, "bash": 6},
	}

	return &MockQuery{
		overview: overview,
		sessions: details,
	}
}

func (m *MockQuery) Overview(ctx context.Context, filters deck.Filters) (*deck.Overview, error) {
	// Apply filters to sessions
	now := time.Now()
	filteredSessions := []deck.SessionSummary{}

	for _, session := range m.overview.Sessions {
		// Apply time filter
		if filters.Since > 0 {
			cutoff := now.Add(-filters.Since)
			if session.EndTime.Before(cutoff) {
				continue
			}
		}

		// Apply model filter
		if filters.Model != "" && !strings.Contains(strings.ToLower(session.Model), strings.ToLower(filters.Model)) {
			continue
		}

		// Apply status filter
		if filters.Status != "" && session.Status != filters.Status {
			continue
		}

		filteredSessions = append(filteredSessions, session)
	}

	// Apply sorting
	sortSessions(filteredSessions, filters.Sort)

	// Recalculate aggregates
	var totalCost float64
	var inputTokens, outputTokens int64
	var totalDuration time.Duration
	var totalToolCalls int
	completed := 0
	costByModel := make(map[string]deck.ModelCost)

	for _, session := range filteredSessions {
		totalCost += session.TotalCost
		inputTokens += session.InputTokens
		outputTokens += session.OutputTokens
		totalDuration += session.Duration
		totalToolCalls += session.ToolCalls

		if session.Status == deck.StatusCompleted {
			completed++
		}

		modelCost := costByModel[session.Model]
		modelCost.Model = session.Model
		modelCost.InputTokens += session.InputTokens
		modelCost.OutputTokens += session.OutputTokens
		modelCost.InputCost += session.InputCost
		modelCost.OutputCost += session.OutputCost
		modelCost.TotalCost += session.TotalCost
		modelCost.SessionCount++
		costByModel[session.Model] = modelCost
	}

	successRate := 0.0
	if len(filteredSessions) > 0 {
		successRate = float64(completed) / float64(len(filteredSessions))
	}

	// Calculate previous period comparison
	// Simulate data from a previous period
	prevPeriodRatio := 1.15 // Previous period multipliers
	previousPeriod := &deck.PeriodComparison{
		TotalCost:      totalCost * prevPeriodRatio,
		TotalTokens:    int64(float64(inputTokens+outputTokens) * 1.20),
		TotalDuration:  time.Duration(float64(totalDuration) * 0.90),
		TotalToolCalls: int(float64(totalToolCalls) * 1.05),
		SuccessRate:    successRate * 0.95,
		Completed:      int(float64(completed) * 0.90),
	}

	return &deck.Overview{
		Sessions:       filteredSessions,
		TotalCost:      totalCost,
		TotalTokens:    inputTokens + outputTokens,
		InputTokens:    inputTokens,
		OutputTokens:   outputTokens,
		TotalDuration:  totalDuration,
		TotalToolCalls: totalToolCalls,
		SuccessRate:    successRate,
		Completed:      completed,
		Failed:         countByStatus(filteredSessions, deck.StatusFailed),
		Abandoned:      countByStatus(filteredSessions, deck.StatusAbandoned),
		CostByModel:    costByModel,
		PreviousPeriod: previousPeriod,
	}, nil
}

func sortSessions(sessions []deck.SessionSummary, sortKey string) {
	switch sortKey {
	case "time":
		sort.Slice(sessions, func(i, j int) bool {
			return sessions[i].EndTime.After(sessions[j].EndTime)
		})
	case "tokens":
		sort.Slice(sessions, func(i, j int) bool {
			return sessions[i].InputTokens+sessions[i].OutputTokens > sessions[j].InputTokens+sessions[j].OutputTokens
		})
	case "duration":
		sort.Slice(sessions, func(i, j int) bool {
			return sessions[i].Duration > sessions[j].Duration
		})
	default: // cost
		sort.Slice(sessions, func(i, j int) bool {
			return sessions[i].TotalCost > sessions[j].TotalCost
		})
	}
}

func countByStatus(sessions []deck.SessionSummary, status string) int {
	count := 0
	for _, s := range sessions {
		if s.Status == status {
			count++
		}
	}
	return count
}

func (m *MockQuery) SessionDetail(ctx context.Context, sessionID string) (*deck.SessionDetail, error) {
	if detail, ok := m.sessions[sessionID]; ok {
		return detail, nil
	}

	// If session detail doesn't exist, generate a basic one from overview
	for _, session := range m.overview.Sessions {
		if session.ID == sessionID {
			return &deck.SessionDetail{
				Summary:       session,
				Messages:      []deck.SessionMessage{},
				ToolFrequency: map[string]int{},
			}, nil
		}
	}

	return nil, nil
}
