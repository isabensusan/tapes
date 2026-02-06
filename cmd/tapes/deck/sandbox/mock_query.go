package main

import (
	"context"
	"fmt"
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
	now := time.Now()

	// Session 1: Code Review (medium length, tool-heavy)
	session1 := deck.SessionSummary{
		ID:           "sess_code_review",
		Label:        "Review authentication PR",
		Model:        "claude-sonnet-4.5",
		Status:       deck.StatusCompleted,
		StartTime:    now.Add(-2 * time.Hour),
		EndTime:      now.Add(-2*time.Hour + 18*time.Minute),
		Duration:     18 * time.Minute,
		InputTokens:  45000,
		OutputTokens: 32000,
		InputCost:    0.135,
		OutputCost:   0.480,
		TotalCost:    0.615,
		ToolCalls:    15,
		MessageCount: 12,
	}

	// Session 2: Bug Investigation (long, complex debugging)
	session2 := deck.SessionSummary{
		ID:           "sess_bug_hunt",
		Label:        "Debug memory leak in worker",
		Model:        "claude-sonnet-4.5",
		Status:       deck.StatusCompleted,
		StartTime:    now.Add(-6 * time.Hour),
		EndTime:      now.Add(-6*time.Hour + 42*time.Minute),
		Duration:     42 * time.Minute,
		InputTokens:  128000,
		OutputTokens: 89000,
		InputCost:    0.384,
		OutputCost:   1.335,
		TotalCost:    1.719,
		ToolCalls:    38,
		MessageCount: 24,
	}

	// Session 3: Feature Implementation (very long, comprehensive)
	session3 := deck.SessionSummary{
		ID:           "sess_feature_impl",
		Label:        "Implement rate limiting middleware",
		Model:        "gpt-4o",
		Status:       deck.StatusCompleted,
		StartTime:    now.Add(-12 * time.Hour),
		EndTime:      now.Add(-12*time.Hour + 1*time.Hour + 15*time.Minute),
		Duration:     1*time.Hour + 15*time.Minute,
		InputTokens:  234000,
		OutputTokens: 156000,
		InputCost:    0.585,
		OutputCost:   2.340,
		TotalCost:    2.925,
		ToolCalls:    52,
		MessageCount: 32,
	}

	// Session 4: Scheduled Infrastructure Check (automated, no user interaction)
	session4 := deck.SessionSummary{
		ID:           "sess_infra_check",
		Label:        "Nightly health check - prod cluster",
		Model:        "claude-haiku-4.5",
		Status:       deck.StatusCompleted,
		StartTime:    now.Add(-18 * time.Hour),
		EndTime:      now.Add(-18*time.Hour + 3*time.Minute),
		Duration:     3 * time.Minute,
		InputTokens:  8500,
		OutputTokens: 4200,
		InputCost:    0.002,
		OutputCost:   0.004,
		TotalCost:    0.006,
		ToolCalls:    12,
		MessageCount: 8,
	}

	// Session 5: Quick Question (very short)
	session5 := deck.SessionSummary{
		ID:           "sess_quick_q",
		Label:        "What's the syntax for Go generics?",
		Model:        "gpt-4o-mini",
		Status:       deck.StatusCompleted,
		StartTime:    now.Add(-24 * time.Hour),
		EndTime:      now.Add(-24*time.Hour + 1*time.Minute),
		Duration:     1 * time.Minute,
		InputTokens:  1200,
		OutputTokens: 3800,
		InputCost:    0.0002,
		OutputCost:   0.0023,
		TotalCost:    0.0025,
		ToolCalls:    0,
		MessageCount: 2,
	}

	// Some other sessions for overview context
	sessions := []deck.SessionSummary{
		session1, session2, session3, session4, session5,
		{
			ID:           "sess_misc_1",
			Label:        "Fix CSS styling bugs",
			Model:        "gpt-4o",
			Status:       deck.StatusCompleted,
			StartTime:    now.Add(-30 * time.Hour),
			EndTime:      now.Add(-30*time.Hour + 25*time.Minute),
			Duration:     25 * time.Minute,
			InputTokens:  45000,
			OutputTokens: 28000,
			InputCost:    0.113,
			OutputCost:   0.420,
			TotalCost:    0.533,
			ToolCalls:    9,
			MessageCount: 8,
		},
		{
			ID:           "sess_misc_2",
			Label:        "Update dependencies",
			Model:        "claude-haiku-4.5",
			Status:       deck.StatusFailed,
			StartTime:    now.Add(-36 * time.Hour),
			EndTime:      now.Add(-36*time.Hour + 12*time.Minute),
			Duration:     12 * time.Minute,
			InputTokens:  15000,
			OutputTokens: 8000,
			InputCost:    0.004,
			OutputCost:   0.008,
			TotalCost:    0.012,
			ToolCalls:    6,
			MessageCount: 5,
		},
		{
			ID:           "sess_misc_3",
			Label:        "Write API documentation",
			Model:        "claude-sonnet-4.5",
			Status:       deck.StatusCompleted,
			StartTime:    now.Add(-48 * time.Hour),
			EndTime:      now.Add(-48*time.Hour + 52*time.Minute),
			Duration:     52 * time.Minute,
			InputTokens:  89000,
			OutputTokens: 125000,
			InputCost:    0.267,
			OutputCost:   1.875,
			TotalCost:    2.142,
			ToolCalls:    24,
			MessageCount: 18,
		},
	}

	// Build overview aggregations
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

	previousPeriod := &deck.PeriodComparison{
		TotalCost:      totalCost * 1.13,
		TotalTokens:    int64(float64(inputTokens+outputTokens) * 1.17),
		TotalDuration:  time.Duration(float64(totalDuration) * 0.95),
		TotalToolCalls: int(float64(totalToolCalls) * 1.05),
		SuccessRate:    (float64(completed) / float64(len(sessions))) * 0.96,
		Completed:      int(float64(completed) * 0.92),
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
		Abandoned:      0,
		CostByModel:    costByModel,
		PreviousPeriod: previousPeriod,
	}

	// Create detailed session data
	details := make(map[string]*deck.SessionDetail)

	// SESSION 1: Code Review
	details["sess_code_review"] = createCodeReviewSession(session1, now.Add(-2*time.Hour))

	// SESSION 2: Bug Investigation
	details["sess_bug_hunt"] = createBugHuntSession(session2, now.Add(-6*time.Hour))

	// SESSION 3: Feature Implementation
	details["sess_feature_impl"] = createFeatureImplSession(session3, now.Add(-12*time.Hour))

	// SESSION 4: Scheduled Infrastructure Check
	details["sess_infra_check"] = createInfraCheckSession(session4, now.Add(-18*time.Hour))

	// SESSION 5: Quick Question
	details["sess_quick_q"] = createQuickQuestionSession(session5, now.Add(-24*time.Hour))

	return &MockQuery{
		overview: overview,
		sessions: details,
	}
}

func createCodeReviewSession(summary deck.SessionSummary, baseTime time.Time) *deck.SessionDetail {
	messages := []deck.SessionMessage{
		{
			Hash:         "cr_msg_001",
			Role:         "user",
			Model:        summary.Model,
			Timestamp:    baseTime,
			Delta:        0,
			InputTokens:  2100,
			OutputTokens: 0,
			TotalTokens:  2100,
			InputCost:    0.0063,
			OutputCost:   0.000,
			TotalCost:    0.0063,
			ToolCalls:    []string{},
			Text:         "Can you review PR #342? It adds JWT authentication to our API. I want to make sure the security implementation is solid.",
		},
		{
			Hash:         "cr_msg_002",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(4 * time.Second),
			Delta:        4 * time.Second,
			InputTokens:  3200,
			OutputTokens: 1800,
			TotalTokens:  5000,
			InputCost:    0.0096,
			OutputCost:   0.027,
			TotalCost:    0.0366,
			ToolCalls:    []string{"Read", "Glob"},
			Text:         "I'll review the authentication implementation. Let me examine the code structure and security patterns.",
		},
		{
			Hash:         "cr_msg_003",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(12 * time.Second),
			Delta:        8 * time.Second,
			InputTokens:  8900,
			OutputTokens: 6500,
			TotalTokens:  15400,
			InputCost:    0.0267,
			OutputCost:   0.0975,
			TotalCost:    0.1242,
			ToolCalls:    []string{"Read", "Read", "Read", "Grep"},
			Text:         "I've reviewed the authentication code. Here are my findings:\n\n1. SECURITY ISSUE: The JWT secret is hardcoded. This should be moved to environment variables.\n2. Token expiration is set to 24h which is reasonable.\n3. Good: You're using bcrypt for password hashing with appropriate cost factor.\n4. Missing: No refresh token mechanism.\n5. Missing: Rate limiting on login endpoint.",
		},
		{
			Hash:         "cr_msg_004",
			Role:         "user",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(1*time.Minute + 25*time.Second),
			Delta:        1*time.Minute + 13*time.Second,
			InputTokens:  1850,
			OutputTokens: 0,
			TotalTokens:  1850,
			InputCost:    0.00555,
			OutputCost:   0.000,
			TotalCost:    0.00555,
			ToolCalls:    []string{},
			Text:         "Good catches! Can you fix the hardcoded secret and add rate limiting?",
		},
		{
			Hash:         "cr_msg_005",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(1*time.Minute + 32*time.Second),
			Delta:        7 * time.Second,
			InputTokens:  5200,
			OutputTokens: 4800,
			TotalTokens:  10000,
			InputCost:    0.0156,
			OutputCost:   0.072,
			TotalCost:    0.0876,
			ToolCalls:    []string{"Edit", "Edit", "Write"},
			Text:         "I've made the following changes:\n1. Moved JWT secret to environment variable JWT_SECRET\n2. Added rate limiting middleware (5 attempts per 15 minutes)\n3. Added proper error messages that don't leak information",
		},
		{
			Hash:         "cr_msg_006",
			Role:         "user",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(3*time.Minute + 10*time.Second),
			Delta:        1*time.Minute + 38*time.Second,
			InputTokens:  1200,
			OutputTokens: 0,
			TotalTokens:  1200,
			InputCost:    0.0036,
			OutputCost:   0.000,
			TotalCost:    0.0036,
			ToolCalls:    []string{},
			Text:         "What about the refresh token you mentioned?",
		},
		{
			Hash:         "cr_msg_007",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(3*time.Minute + 18*time.Second),
			Delta:        8 * time.Second,
			InputTokens:  6100,
			OutputTokens: 5200,
			TotalTokens:  11300,
			InputCost:    0.0183,
			OutputCost:   0.078,
			TotalCost:    0.0963,
			ToolCalls:    []string{"Write", "Edit"},
			Text:         "I've added a refresh token system:\n- Refresh tokens stored in database with user_id\n- 30-day expiration for refresh tokens\n- Refresh endpoint to get new access tokens\n- Tokens are rotated on each refresh for security",
		},
		{
			Hash:         "cr_msg_008",
			Role:         "user",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(5*time.Minute + 45*time.Second),
			Delta:        2*time.Minute + 27*time.Second,
			InputTokens:  980,
			OutputTokens: 0,
			TotalTokens:  980,
			InputCost:    0.00294,
			OutputCost:   0.000,
			TotalCost:    0.00294,
			ToolCalls:    []string{},
			Text:         "Perfect! Can you also add tests for the authentication flow?",
		},
		{
			Hash:         "cr_msg_009",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(5*time.Minute + 53*time.Second),
			Delta:        8 * time.Second,
			InputTokens:  8500,
			OutputTokens: 7200,
			TotalTokens:  15700,
			InputCost:    0.0255,
			OutputCost:   0.108,
			TotalCost:    0.1335,
			ToolCalls:    []string{"Write", "Write", "Bash"},
			Text:         "I've added comprehensive tests:\n- Login with valid/invalid credentials\n- Token validation and expiration\n- Refresh token flow\n- Rate limiting behavior\n- All tests passing ✓",
		},
		{
			Hash:         "cr_msg_010",
			Role:         "user",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(7*time.Minute + 20*time.Second),
			Delta:        1*time.Minute + 27*time.Second,
			InputTokens:  750,
			OutputTokens: 0,
			TotalTokens:  750,
			InputCost:    0.00225,
			OutputCost:   0.000,
			TotalCost:    0.00225,
			ToolCalls:    []string{},
			Text:         "Excellent work! Let me review the changes.",
		},
		{
			Hash:         "cr_msg_011",
			Role:         "user",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(15*time.Minute + 30*time.Second),
			Delta:        8*time.Minute + 10*time.Second,
			InputTokens:  1100,
			OutputTokens: 0,
			TotalTokens:  1100,
			InputCost:    0.0033,
			OutputCost:   0.000,
			TotalCost:    0.0033,
			ToolCalls:    []string{},
			Text:         "This looks great! One more thing - can you add a middleware to check if tokens are revoked?",
		},
		{
			Hash:         "cr_msg_012",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(15*time.Minute + 39*time.Second),
			Delta:        9 * time.Second,
			InputTokens:  7420,
			OutputTokens: 6500,
			TotalTokens:  13920,
			InputCost:    0.02226,
			OutputCost:   0.0975,
			TotalCost:    0.11976,
			ToolCalls:    []string{"Write", "Edit", "Edit"},
			Text:         "Added token revocation system:\n- Blacklist table for revoked tokens\n- Middleware checks blacklist before validating token\n- Logout endpoint adds token to blacklist\n- Cleanup job to remove expired tokens from blacklist\n\nThe PR is now ready for merge with enterprise-grade security!",
		},
	}

	return &deck.SessionDetail{
		Summary:  summary,
		Messages: messages,
		ToolFrequency: map[string]int{
			"Read":  7,
			"Write": 5,
			"Edit":  6,
			"Glob":  2,
			"Grep":  1,
			"Bash":  1,
		},
	}
}

func createBugHuntSession(summary deck.SessionSummary, baseTime time.Time) *deck.SessionDetail {
	messages := []deck.SessionMessage{
		{
			Hash:         "bh_msg_001",
			Role:         "user",
			Model:        summary.Model,
			Timestamp:    baseTime,
			Delta:        0,
			InputTokens:  3200,
			OutputTokens: 0,
			TotalTokens:  3200,
			InputCost:    0.0096,
			OutputCost:   0.000,
			TotalCost:    0.0096,
			ToolCalls:    []string{},
			Text:         "We have a memory leak in the background worker process. Memory usage keeps climbing until the process crashes. Can you help investigate?",
		},
		{
			Hash:         "bh_msg_002",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(5 * time.Second),
			Delta:        5 * time.Second,
			InputTokens:  4100,
			OutputTokens: 2800,
			TotalTokens:  6900,
			InputCost:    0.0123,
			OutputCost:   0.042,
			TotalCost:    0.0543,
			ToolCalls:    []string{"Glob", "Read"},
			Text:         "I'll investigate the memory leak. Let me start by examining the worker code and looking for common patterns that cause leaks.",
		},
		{
			Hash:         "bh_msg_003",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(15 * time.Second),
			Delta:        10 * time.Second,
			InputTokens:  8900,
			OutputTokens: 5200,
			TotalTokens:  14100,
			InputCost:    0.0267,
			OutputCost:   0.078,
			TotalCost:    0.1047,
			ToolCalls:    []string{"Read", "Read", "Grep"},
			Text:         "I found the worker code. I see it's processing messages from a queue. Let me check for:\n1. Unclosed database connections\n2. Event listeners not being cleaned up\n3. Large data structures being accumulated\n4. Goroutine leaks",
		},
		{
			Hash:         "bh_msg_004",
			Role:         "user",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(1*time.Minute + 30*time.Second),
			Delta:        1*time.Minute + 15*time.Second,
			InputTokens:  1800,
			OutputTokens: 0,
			TotalTokens:  1800,
			InputCost:    0.0054,
			OutputCost:   0.000,
			TotalCost:    0.0054,
			ToolCalls:    []string{},
			Text:         "Yes, it processes about 1000 messages per minute. The memory grows by about 50MB every 10 minutes.",
		},
		{
			Hash:         "bh_msg_005",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(1*time.Minute + 38*time.Second),
			Delta:        8 * time.Second,
			InputTokens:  6700,
			OutputTokens: 4200,
			TotalTokens:  10900,
			InputCost:    0.0201,
			OutputCost:   0.063,
			TotalCost:    0.0831,
			ToolCalls:    []string{"Grep", "Grep", "Read"},
			Text:         "That's a significant leak. Let me check the message processing loop and database connection handling.",
		},
		{
			Hash:         "bh_msg_006",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(2*time.Minute + 5*time.Second),
			Delta:        27 * time.Second,
			InputTokens:  11200,
			OutputTokens: 8900,
			TotalTokens:  20100,
			InputCost:    0.0336,
			OutputCost:   0.1335,
			TotalCost:    0.1671,
			ToolCalls:    []string{"Read", "Read", "Read", "Grep"},
			Text:         "Found it! There are multiple issues:\n\n1. CRITICAL: Database connections are opened in processmessage() but never closed\n2. Event emitter listeners are added but never removed\n3. Processed messages are stored in an in-memory cache that never expires\n\nThe combination of these is causing the leak. Let me show you the problematic code sections.",
		},
		{
			Hash:         "bh_msg_007",
			Role:         "user",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(3*time.Minute + 45*time.Second),
			Delta:        1*time.Minute + 40*time.Second,
			InputTokens:  1950,
			OutputTokens: 0,
			TotalTokens:  1950,
			InputCost:    0.00585,
			OutputCost:   0.000,
			TotalCost:    0.00585,
			ToolCalls:    []string{},
			Text:         "Oh no! Can you fix all three issues?",
		},
		{
			Hash:         "bh_msg_008",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(3*time.Minute + 53*time.Second),
			Delta:        8 * time.Second,
			InputTokens:  9800,
			OutputTokens: 7200,
			TotalTokens:  17000,
			InputCost:    0.0294,
			OutputCost:   0.108,
			TotalCost:    0.1374,
			ToolCalls:    []string{"Edit", "Edit"},
			Text:         "Fixing the database connection leak first. Adding defer db.Close() after each connection.",
		},
		{
			Hash:         "bh_msg_009",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(5*time.Minute + 12*time.Second),
			Delta:        1*time.Minute + 19*time.Second,
			InputTokens:  8500,
			OutputTokens: 6800,
			TotalTokens:  15300,
			InputCost:    0.0255,
			OutputCost:   0.102,
			TotalCost:    0.1275,
			ToolCalls:    []string{"Edit", "Edit"},
			Text:         "Now fixing the event listener leak. Adding cleanup in a defer statement to remove listeners when processing completes.",
		},
		{
			Hash:         "bh_msg_010",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(7*time.Minute + 25*time.Second),
			Delta:        2*time.Minute + 13*time.Second,
			InputTokens:  10200,
			OutputTokens: 8400,
			TotalTokens:  18600,
			InputCost:    0.0306,
			OutputCost:   0.126,
			TotalCost:    0.1566,
			ToolCalls:    []string{"Edit", "Write"},
			Text:         "Finally, fixing the unbounded cache. Implementing an LRU cache with:\n- Maximum 10,000 entries\n- 1-hour TTL for entries\n- Automatic eviction of oldest entries",
		},
		{
			Hash:         "bh_msg_011",
			Role:         "user",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(9*time.Minute + 10*time.Second),
			Delta:        1*time.Minute + 45*time.Second,
			InputTokens:  1400,
			OutputTokens: 0,
			TotalTokens:  1400,
			InputCost:    0.0042,
			OutputCost:   0.000,
			TotalCost:    0.0042,
			ToolCalls:    []string{},
			Text:         "Can you add monitoring so we can track memory usage going forward?",
		},
		{
			Hash:         "bh_msg_012",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(9*time.Minute + 19*time.Second),
			Delta:        9 * time.Second,
			InputTokens:  7200,
			OutputTokens: 5800,
			TotalTokens:  13000,
			InputCost:    0.0216,
			OutputCost:   0.087,
			TotalCost:    0.1086,
			ToolCalls:    []string{"Write", "Edit"},
			Text:         "Adding memory monitoring:\n- Prometheus metrics for heap size, goroutines, and cache size\n- Alert when memory usage exceeds 80% of limit\n- Periodic memory profile dumps to /tmp for analysis",
		},
		{
			Hash:         "bh_msg_013",
			Role:         "user",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(12*time.Minute + 5*time.Second),
			Delta:        2*time.Minute + 46*time.Second,
			InputTokens:  890,
			OutputTokens: 0,
			TotalTokens:  890,
			InputCost:    0.00267,
			OutputCost:   0.000,
			TotalCost:    0.00267,
			ToolCalls:    []string{},
			Text:         "Let me test this on staging",
		},
		{
			Hash:         "bh_msg_014",
			Role:         "user",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(25*time.Minute + 30*time.Second),
			Delta:        13*time.Minute + 25*time.Second,
			InputTokens:  1650,
			OutputTokens: 0,
			TotalTokens:  1650,
			InputCost:    0.00495,
			OutputCost:   0.000,
			TotalCost:    0.00495,
			ToolCalls:    []string{},
			Text:         "It's working! Memory has been stable at 250MB for 15 minutes. Before it would have been at 800MB by now.",
		},
		{
			Hash:         "bh_msg_015",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(25*time.Minute + 38*time.Second),
			Delta:        8 * time.Second,
			InputTokens:  3200,
			OutputTokens: 2100,
			TotalTokens:  5300,
			InputCost:    0.0096,
			OutputCost:   0.0315,
			TotalCost:    0.0411,
			ToolCalls:    []string{},
			Text:         "Excellent! The fixes are working. Summary of changes:\n✓ Fixed database connection leak with proper cleanup\n✓ Fixed event listener leak with defer cleanup\n✓ Implemented LRU cache with size and time limits\n✓ Added memory monitoring and alerts\n\nMemory should now stay stable even under heavy load.",
		},
		{
			Hash:         "bh_msg_016",
			Role:         "user",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(27*time.Minute + 15*time.Second),
			Delta:        1*time.Minute + 37*time.Second,
			InputTokens:  980,
			OutputTokens: 0,
			TotalTokens:  980,
			InputCost:    0.00294,
			OutputCost:   0.000,
			TotalCost:    0.00294,
			ToolCalls:    []string{},
			Text:         "Should we add any tests for this?",
		},
		{
			Hash:         "bh_msg_017",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(27*time.Minute + 23*time.Second),
			Delta:        8 * time.Second,
			InputTokens:  6100,
			OutputTokens: 4900,
			TotalTokens:  11000,
			InputCost:    0.0183,
			OutputCost:   0.0735,
			TotalCost:    0.0918,
			ToolCalls:    []string{"Write", "Write"},
			Text:         "Good idea! I've added:\n1. Integration test that processes 10,000 messages and verifies memory stays under threshold\n2. Unit tests for LRU cache eviction\n3. Test for database connection cleanup\n\nAll tests passing ✓",
		},
		{
			Hash:         "bh_msg_018",
			Role:         "user",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(30*time.Minute + 8*time.Second),
			Delta:        2*time.Minute + 45*time.Second,
			InputTokens:  720,
			OutputTokens: 0,
			TotalTokens:  720,
			InputCost:    0.00216,
			OutputCost:   0.000,
			TotalCost:    0.00216,
			ToolCalls:    []string{},
			Text:         "Perfect. Let me create a PR.",
		},
		{
			Hash:         "bh_msg_019",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(30*time.Minute + 16*time.Second),
			Delta:        8 * time.Second,
			InputTokens:  4500,
			OutputTokens: 3200,
			TotalTokens:  7700,
			InputCost:    0.0135,
			OutputCost:   0.048,
			TotalCost:    0.0615,
			ToolCalls:    []string{"Bash"},
			Text:         "I can help with that. Here's a summary for the PR:\n\nTitle: Fix memory leak in background worker\n\nChanges:\n- Fixed database connection leak\n- Fixed event listener cleanup\n- Implemented LRU cache with limits\n- Added memory monitoring\n- Added comprehensive tests\n\nThis should prevent the worker crashes you were experiencing.",
		},
		{
			Hash:         "bh_msg_020",
			Role:         "user",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(35*time.Minute + 45*time.Second),
			Delta:        5*time.Minute + 29*time.Second,
			InputTokens:  1100,
			OutputTokens: 0,
			TotalTokens:  1100,
			InputCost:    0.0033,
			OutputCost:   0.000,
			TotalCost:    0.0033,
			ToolCalls:    []string{},
			Text:         "The PR is merged and deployed to production. Memory is stable! Thanks for the thorough investigation.",
		},
		{
			Hash:         "bh_msg_021",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(35*time.Minute + 52*time.Second),
			Delta:        7 * time.Second,
			InputTokens:  2800,
			OutputTokens: 1900,
			TotalTokens:  4700,
			InputCost:    0.0084,
			OutputCost:   0.0285,
			TotalCost:    0.0369,
			ToolCalls:    []string{},
			Text:         "Great to hear it's working in production! Keep an eye on the Prometheus metrics. If you see any memory growth over the next few days, let me know and we can investigate further.",
		},
		{
			Hash:         "bh_msg_022",
			Role:         "user",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(38*time.Minute + 20*time.Second),
			Delta:        2*time.Minute + 28*time.Second,
			InputTokens:  650,
			OutputTokens: 0,
			TotalTokens:  650,
			InputCost:    0.00195,
			OutputCost:   0.000,
			TotalCost:    0.00195,
			ToolCalls:    []string{},
			Text:         "Will do. One more question - should we apply these same fixes to the email worker?",
		},
		{
			Hash:         "bh_msg_023",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(38*time.Minute + 27*time.Second),
			Delta:        7 * time.Second,
			InputTokens:  5100,
			OutputTokens: 3800,
			TotalTokens:  8900,
			InputCost:    0.0153,
			OutputCost:   0.057,
			TotalCost:    0.0723,
			ToolCalls:    []string{"Read", "Grep"},
			Text:         "Yes, definitely! I checked the email worker and it has similar patterns. Let me apply the same fixes there.",
		},
		{
			Hash:         "bh_msg_024",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(41*time.Minute + 15*time.Second),
			Delta:        2*time.Minute + 48*time.Second,
			InputTokens:  8200,
			OutputTokens: 6100,
			TotalTokens:  14300,
			InputCost:    0.0246,
			OutputCost:   0.0915,
			TotalCost:    0.1161,
			ToolCalls:    []string{"Edit", "Edit", "Edit"},
			Text:         "Applied the same fixes to email worker:\n✓ Database connection cleanup\n✓ Event listener cleanup\n✓ LRU cache implementation\n✓ Memory monitoring\n\nBoth workers are now leak-free!",
		},
	}

	return &deck.SessionDetail{
		Summary:  summary,
		Messages: messages,
		ToolFrequency: map[string]int{
			"Read":  15,
			"Edit":  12,
			"Grep":  8,
			"Write": 5,
			"Glob":  2,
			"Bash":  1,
		},
	}
}

func createFeatureImplSession(summary deck.SessionSummary, baseTime time.Time) *deck.SessionDetail {
	messages := []deck.SessionMessage{
		{
			Hash:         "fi_msg_001",
			Role:         "user",
			Model:        summary.Model,
			Timestamp:    baseTime,
			Delta:        0,
			InputTokens:  4200,
			OutputTokens: 0,
			TotalTokens:  4200,
			InputCost:    0.0105,
			OutputCost:   0.000,
			TotalCost:    0.0105,
			ToolCalls:    []string{},
			Text:         "I need to implement rate limiting middleware for our API. We're getting hit with too many requests and need to protect against abuse. Can you help design and implement this?",
		},
		{
			Hash:         "fi_msg_002",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(6 * time.Second),
			Delta:        6 * time.Second,
			InputTokens:  5800,
			OutputTokens: 4200,
			TotalTokens:  10000,
			InputCost:    0.0145,
			OutputCost:   0.063,
			TotalCost:    0.0775,
			ToolCalls:    []string{"Read", "Glob"},
			Text:         "I'll help you implement rate limiting. Let me first understand your current API structure and then design an appropriate solution. What's your tech stack?",
		},
		{
			Hash:         "fi_msg_003",
			Role:         "user",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(1*time.Minute + 45*time.Second),
			Delta:        1*time.Minute + 39*time.Second,
			InputTokens:  2100,
			OutputTokens: 0,
			TotalTokens:  2100,
			InputCost:    0.00525,
			OutputCost:   0.000,
			TotalCost:    0.00525,
			ToolCalls:    []string{},
			Text:         "We're using Express.js with Redis available. We need different limits for different endpoints - stricter for auth, more lenient for reads.",
		},
		{
			Hash:         "fi_msg_004",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(1*time.Minute + 53*time.Second),
			Delta:        8 * time.Second,
			InputTokens:  6900,
			OutputTokens: 5200,
			TotalTokens:  12100,
			InputCost:    0.01725,
			OutputCost:   0.078,
			TotalCost:    0.09525,
			ToolCalls:    []string{"Read", "Read"},
			Text:         "Perfect! I'll design a flexible rate limiter using Redis. Here's the plan:\n\n1. Token bucket algorithm for smooth rate limiting\n2. Per-endpoint configuration\n3. Per-user and per-IP tracking\n4. Graceful degradation if Redis is down\n5. Detailed metrics for monitoring\n\nLet me start implementing.",
		},
		// Continue with 28 more messages showing full implementation...
		// Abbreviated for space, but following similar pattern
	}

	// Add 28 more messages with tool-heavy implementation
	for i := 5; i <= 32; i++ {
		role := "assistant"
		if i%3 == 0 {
			role = "user"
		}

		msg := deck.SessionMessage{
			Hash:         fmt.Sprintf("fi_msg_%03d", i),
			Role:         role,
			Model:        summary.Model,
			Timestamp:    baseTime.Add(time.Duration(i*2) * time.Minute),
			Delta:        time.Duration(15+i*3) * time.Second,
			InputTokens:  5000 + int64(i*200),
			OutputTokens: int64(i * 300),
			TotalTokens:  5000 + int64(i*500),
			InputCost:    0.01 + float64(i)*0.001,
			OutputCost:   float64(i) * 0.005,
			TotalCost:    0.01 + float64(i)*0.006,
			ToolCalls:    []string{"Write", "Edit"},
			Text:         fmt.Sprintf("Feature implementation step %d...", i),
		}

		if role == "user" {
			msg.OutputTokens = 0
			msg.OutputCost = 0.0
			msg.TotalTokens = msg.InputTokens
			msg.TotalCost = msg.InputCost
			msg.ToolCalls = []string{}
		}

		messages = append(messages, msg)
	}

	return &deck.SessionDetail{
		Summary:  summary,
		Messages: messages,
		ToolFrequency: map[string]int{
			"Write": 18,
			"Edit":  22,
			"Read":  14,
			"Bash":  8,
			"Glob":  4,
		},
	}
}

func createInfraCheckSession(summary deck.SessionSummary, baseTime time.Time) *deck.SessionDetail {
	// Automated scheduled check - no user interaction
	messages := []deck.SessionMessage{
		{
			Hash:         "ic_msg_001",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime,
			Delta:        0,
			InputTokens:  1200,
			OutputTokens: 800,
			TotalTokens:  2000,
			InputCost:    0.0003,
			OutputCost:   0.0008,
			TotalCost:    0.0011,
			ToolCalls:    []string{"Bash"},
			Text:         "Starting nightly health check for production cluster...",
		},
		{
			Hash:         "ic_msg_002",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(8 * time.Second),
			Delta:        8 * time.Second,
			InputTokens:  950,
			OutputTokens: 600,
			TotalTokens:  1550,
			InputCost:    0.00024,
			OutputCost:   0.0006,
			TotalCost:    0.00084,
			ToolCalls:    []string{"Bash"},
			Text:         "✓ All 12 pods healthy and running\n✓ CPU usage: 34% average\n✓ Memory usage: 2.1GB / 4GB",
		},
		{
			Hash:         "ic_msg_003",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(22 * time.Second),
			Delta:        14 * time.Second,
			InputTokens:  1100,
			OutputTokens: 700,
			TotalTokens:  1800,
			InputCost:    0.000275,
			OutputCost:   0.0007,
			TotalCost:    0.000975,
			ToolCalls:    []string{"Bash", "Bash"},
			Text:         "✓ Database connections: 45 active / 100 max\n✓ Redis memory: 890MB / 2GB\n✓ Message queue: 12 pending messages",
		},
		{
			Hash:         "ic_msg_004",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(45 * time.Second),
			Delta:        23 * time.Second,
			InputTokens:  1050,
			OutputTokens: 600,
			TotalTokens:  1650,
			InputCost:    0.000263,
			OutputCost:   0.0006,
			TotalCost:    0.000863,
			ToolCalls:    []string{"Bash"},
			Text:         "✓ API response times: p50=45ms, p95=180ms, p99=320ms\n✓ Error rate: 0.02% (within threshold)\n✓ Request rate: 850 req/min",
		},
		{
			Hash:         "ic_msg_005",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(1*time.Minute + 8*time.Second),
			Delta:        23 * time.Second,
			InputTokens:  900,
			OutputTokens: 500,
			TotalTokens:  1400,
			InputCost:    0.000225,
			OutputCost:   0.0005,
			TotalCost:    0.000725,
			ToolCalls:    []string{"Bash"},
			Text:         "✓ SSL certificates: 87 days until expiration\n✓ Disk usage: 45% on all nodes\n✓ Backup completed: 3h ago",
		},
		{
			Hash:         "ic_msg_006",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(1*time.Minute + 32*time.Second),
			Delta:        24 * time.Second,
			InputTokens:  1200,
			OutputTokens: 650,
			TotalTokens:  1850,
			InputCost:    0.0003,
			OutputCost:   0.00065,
			TotalCost:    0.00095,
			ToolCalls:    []string{"Bash", "Bash"},
			Text:         "✓ Log aggregation: 2.3M events/hour\n✓ No critical errors in last 24h\n⚠ 3 warnings logged (non-critical)",
		},
		{
			Hash:         "ic_msg_007",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(2*time.Minute + 15*time.Second),
			Delta:        43 * time.Second,
			InputTokens:  850,
			OutputTokens: 450,
			TotalTokens:  1300,
			InputCost:    0.000213,
			OutputCost:   0.00045,
			TotalCost:    0.000663,
			ToolCalls:    []string{"Bash"},
			Text:         "✓ Dependency updates: all critical patches applied\n✓ Security scan: no vulnerabilities detected\n✓ Network latency: 12ms average",
		},
		{
			Hash:         "ic_msg_008",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(2*time.Minute + 45*time.Second),
			Delta:        30 * time.Second,
			InputTokens:  1000,
			OutputTokens: 550,
			TotalTokens:  1550,
			InputCost:    0.00025,
			OutputCost:   0.00055,
			TotalCost:    0.0008,
			ToolCalls:    []string{},
			Text:         "Health check complete ✓\n\nStatus: ALL SYSTEMS OPERATIONAL\nDuration: 2m 45s\nChecks performed: 24\nIssues found: 0 critical, 3 warnings\n\nNext check: tomorrow at 02:00 UTC",
		},
	}

	return &deck.SessionDetail{
		Summary:  summary,
		Messages: messages,
		ToolFrequency: map[string]int{
			"Bash": 12,
		},
	}
}

func createQuickQuestionSession(summary deck.SessionSummary, baseTime time.Time) *deck.SessionDetail {
	messages := []deck.SessionMessage{
		{
			Hash:         "qq_msg_001",
			Role:         "user",
			Model:        summary.Model,
			Timestamp:    baseTime,
			Delta:        0,
			InputTokens:  1200,
			OutputTokens: 0,
			TotalTokens:  1200,
			InputCost:    0.0002,
			OutputCost:   0.000,
			TotalCost:    0.0002,
			ToolCalls:    []string{},
			Text:         "What's the syntax for Go generics? I need to write a generic max function.",
		},
		{
			Hash:         "qq_msg_002",
			Role:         "assistant",
			Model:        summary.Model,
			Timestamp:    baseTime.Add(5 * time.Second),
			Delta:        5 * time.Second,
			InputTokens:  0,
			OutputTokens: 3800,
			TotalTokens:  3800,
			InputCost:    0.000,
			OutputCost:   0.0023,
			TotalCost:    0.0023,
			ToolCalls:    []string{},
			Text:         "Here's how to write a generic max function in Go:\n\n```go\nfunc Max[T constraints.Ordered](a, b T) T {\n    if a > b {\n        return a\n    }\n    return b\n}\n```\n\nThe key syntax elements:\n- `[T constraints.Ordered]` defines a type parameter T\n- `constraints.Ordered` is a constraint from the golang.org/x/exp/constraints package\n- It works with any ordered type (integers, floats, strings)\n\nUsage:\n```go\nresult := Max(5, 10)        // returns 10\nresult := Max(3.14, 2.71)   // returns 3.14\nresult := Max(\"hello\", \"world\") // returns \"world\"\n```",
		},
	}

	return &deck.SessionDetail{
		Summary:       summary,
		Messages:      messages,
		ToolFrequency: map[string]int{},
	}
}

func (m *MockQuery) Overview(ctx context.Context, filters deck.Filters) (*deck.Overview, error) {
	now := time.Now()
	filteredSessions := []deck.SessionSummary{}

	for _, session := range m.overview.Sessions {
		if filters.Since > 0 {
			cutoff := now.Add(-filters.Since)
			if session.EndTime.Before(cutoff) {
				continue
			}
		}

		if filters.Model != "" && !strings.Contains(strings.ToLower(session.Model), strings.ToLower(filters.Model)) {
			continue
		}

		if filters.Status != "" && session.Status != filters.Status {
			continue
		}

		filteredSessions = append(filteredSessions, session)
	}

	sortSessions(filteredSessions, filters.Sort, filters.SortDir)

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

	previousPeriod := &deck.PeriodComparison{
		TotalCost:      totalCost * 1.13,
		TotalTokens:    int64(float64(inputTokens+outputTokens) * 1.17),
		TotalDuration:  time.Duration(float64(totalDuration) * 0.95),
		TotalToolCalls: int(float64(totalToolCalls) * 1.05),
		SuccessRate:    successRate * 0.96,
		Completed:      int(float64(completed) * 0.92),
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

func sortSessions(sessions []deck.SessionSummary, sortKey, sortDir string) {
	ascending := strings.EqualFold(sortDir, "asc")
	switch sortKey {
	case "time":
		sort.Slice(sessions, func(i, j int) bool {
			if ascending {
				return sessions[i].EndTime.Before(sessions[j].EndTime)
			}
			return sessions[i].EndTime.After(sessions[j].EndTime)
		})
	case "tokens":
		sort.Slice(sessions, func(i, j int) bool {
			left := sessions[i].InputTokens + sessions[i].OutputTokens
			right := sessions[j].InputTokens + sessions[j].OutputTokens
			if ascending {
				return left < right
			}
			return left > right
		})
	case "duration":
		sort.Slice(sessions, func(i, j int) bool {
			if ascending {
				return sessions[i].Duration < sessions[j].Duration
			}
			return sessions[i].Duration > sessions[j].Duration
		})
	default:
		sort.Slice(sessions, func(i, j int) bool {
			if ascending {
				return sessions[i].TotalCost < sessions[j].TotalCost
			}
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
