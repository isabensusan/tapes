# Mock Data Scenarios

This document describes the 5 detailed mock sessions designed to stress test the detail view UI with realistic developer-agent interactions.

## Session Overview

| Session | Label | Type | Duration | Messages | Tool Calls | Cost | Complexity |
|---------|-------|------|----------|----------|------------|------|------------|
| 1 | Review authentication PR | Code Review | 18min | 12 | 15 | $0.615 | Medium |
| 2 | Debug memory leak in worker | Bug Hunt | 42min | 24 | 38 | $1.719 | High |
| 3 | Implement rate limiting middleware | Feature | 75min | 32 | 52 | $2.925 | Very High |
| 4 | Nightly health check - prod cluster | Infra Check | 3min | 8 | 12 | $0.006 | Low |
| 5 | What's the syntax for Go generics? | Quick Q&A | 1min | 2 | 0 | $0.0025 | Minimal |

## Session 1: Code Review
**ID:** `sess_code_review`
**Model:** claude-sonnet-4.5
**Scenario:** Developer submits authentication PR for security review

### Characteristics
- **Medium-length conversation** (18 minutes, 12 messages)
- **Tool-heavy** (15 tool calls: Read, Write, Edit, Glob, Grep, Bash)
- **Realistic back-and-forth** between developer and agent
- **Multiple iterations** of improvements based on feedback
- **Realistic token distribution**: User messages ~1-2K tokens, Assistant messages ~5-15K tokens

### Conversation Flow
1. Developer asks for security review of JWT authentication PR
2. Agent examines code structure (uses Read/Glob tools)
3. Agent identifies 5 security issues
4. Developer asks for fixes
5. Agent implements fixes (Edit/Write tools)
6. Developer requests additional features (refresh tokens, tests, revocation)
7. Agent iteratively adds each feature
8. Long pause (8+ minutes) while developer reviews
9. Final request for token revocation system
10. Agent completes comprehensive solution

### Key Features for UI Testing
- ✅ Varying message gaps (4s to 8+ minutes)
- ✅ Multiple tool calls per message
- ✅ Realistic user think-time
- ✅ Progressive cost accumulation
- ✅ Tool clustering in assistant responses

## Session 2: Bug Investigation
**ID:** `sess_bug_hunt`
**Model:** claude-sonnet-4.5
**Scenario:** Debugging a memory leak in production worker

### Characteristics
- **Long, complex session** (42 minutes, 24 messages)
- **Very tool-heavy** (38 tool calls: Read, Edit, Grep, Write, Glob, Bash)
- **Iterative debugging process** with multiple discoveries
- **Highest token usage** of all sessions (128K input, 89K output)
- **Expensive session** ($1.719 - good for testing cost visualization)

### Conversation Flow
1. Developer reports memory leak symptoms
2. Agent begins investigation (Glob, Read tools)
3. Agent identifies multiple root causes
4. Developer confirms the behavior
5. Agent fixes each issue sequentially (Edit tools)
6. Long pause (13+ minutes) while developer tests on staging
7. Developer confirms fix works
8. Discussion of tests and monitoring
9. Developer asks about applying to other workers
10. Agent proactively checks and fixes email worker

### Key Features for UI Testing
- ✅ Very long conversation for scrolling/pagination
- ✅ High tool call frequency
- ✅ Large token spikes in timeline
- ✅ Long user pauses (testing scenarios)
- ✅ Multiple phases of work
- ✅ Realistic debugging flow: investigate → identify → fix → verify

## Session 3: Feature Implementation
**ID:** `sess_feature_impl`
**Model:** gpt-4o
**Scenario:** Complete implementation of rate limiting middleware

### Characteristics
- **Very long session** (75 minutes, 32 messages)
- **Most tool-heavy** (52 tool calls)
- **Highest cost** ($2.925 - excellent for cost comparisons)
- **Comprehensive implementation** from planning to testing
- **28 messages auto-generated** to simulate extended work

### Conversation Flow
1. Developer describes rate limiting requirements
2. Agent asks clarifying questions about tech stack
3. Developer provides details (Express.js, Redis)
4. Agent outlines comprehensive plan (5 key features)
5. Extended implementation phase (28 messages)
   - Progressive token and cost increases
   - Tool usage throughout
   - Mix of user check-ins and agent progress updates

### Key Features for UI Testing
- ✅ Longest conversation (32 messages)
- ✅ Maximum tool usage (52 calls)
- ✅ Tests waveform visualization at scale
- ✅ Tests scrolling and navigation
- ✅ Progressive complexity increase
- ✅ Good for testing "vs avg" comparisons (most expensive session)

## Session 4: Scheduled Infrastructure Check
**ID:** `sess_infra_check`
**Model:** claude-haiku-4.5
**Scenario:** Automated nightly health check (no user interaction)

### Characteristics
- **Short, automated session** (3 minutes, 8 messages)
- **All assistant messages** (no user interaction)
- **Tool-focused** (12 Bash calls for system checks)
- **Very cheap** ($0.006 - tests low-cost visualization)
- **Unique pattern**: Only assistant role

### Conversation Flow
1. Agent starts health check
2. Checks pods, CPU, memory
3. Checks database, Redis, queue
4. Checks API performance metrics
5. Checks SSL, disk, backups
6. Checks logs and events
7. Checks dependencies and security
8. Completes with summary report

### Key Features for UI Testing
- ✅ Tests single-role conversations (no user messages)
- ✅ Tests automated/scheduled agent scenarios
- ✅ Tests waveform with all same color (all orange)
- ✅ Tests cheap session visualization
- ✅ Short duration for contrast
- ✅ High tool density (12 tools in 8 messages)
- ✅ Rapid-fire messages (8-30s gaps)

## Session 5: Quick Question
**ID:** `sess_quick_q`
**Model:** gpt-4o-mini
**Scenario:** Simple syntax question with immediate answer

### Characteristics
- **Minimal session** (1 minute, 2 messages)
- **No tools** (pure Q&A)
- **Tiny cost** ($0.0025)
- **Output-heavy** (1.2K input, 3.8K output)
- **Simplest pattern**: Ask → Answer

### Conversation Flow
1. Developer asks about Go generics syntax
2. Agent provides code example and explanation

### Key Features for UI Testing
- ✅ Minimal viable conversation
- ✅ Tests UI with very short sessions
- ✅ No tools (empty tool frequency)
- ✅ Single exchange
- ✅ Output > Input (knowledge retrieval pattern)
- ✅ Cheapest session (tests cost visualization floor)
- ✅ Fast turnaround (5 seconds)

## Additional Context Sessions

Three more sessions (`sess_misc_1`, `sess_misc_2`, `sess_misc_3`) provide context for overview aggregations:
- **sess_misc_1**: CSS fixes (gpt-4o, completed, $0.533)
- **sess_misc_2**: Dependency update (claude-haiku, **failed**, $0.012)
- **sess_misc_3**: API documentation (claude-sonnet, completed, $2.142)

These sessions only appear in the overview table but don't have detailed conversations - useful for testing the overview metrics without cluttering detail views.

## Testing Coverage

This mock data covers:

### Conversation Lengths
- ✅ Minimal (2 messages)
- ✅ Short (8 messages)
- ✅ Medium (12 messages)
- ✅ Long (24 messages)
- ✅ Very Long (32 messages)

### Token Patterns
- ✅ Balanced input/output
- ✅ Input-heavy (analysis/review)
- ✅ Output-heavy (generation/explanation)
- ✅ Small tokens (~1K)
- ✅ Large tokens (~20K)

### Tool Usage
- ✅ No tools (pure Q&A)
- ✅ Light tools (6-15 calls)
- ✅ Heavy tools (30+ calls)
- ✅ Tool clustering (multiple tools per message)
- ✅ Various tool types (Read, Write, Edit, Bash, Glob, Grep)

### Cost Ranges
- ✅ Micro ($0.0025)
- ✅ Small ($0.006)
- ✅ Medium ($0.615)
- ✅ Large ($1.719)
- ✅ Very Large ($2.925)

### Duration Patterns
- ✅ Instant (1 minute)
- ✅ Quick (3 minutes)
- ✅ Medium (18 minutes)
- ✅ Long (42 minutes)
- ✅ Extended (75 minutes)

### Conversation Dynamics
- ✅ Normal back-and-forth
- ✅ Long user pauses (thinking/testing)
- ✅ Rapid assistant responses
- ✅ Iterative refinement
- ✅ Automated/scheduled (no user)

### Roles
- ✅ Balanced user/assistant
- ✅ Assistant-only (automated)
- ✅ User-initiated
- ✅ Various message sizes per role

## UI Stress Tests

### Waveform Timeline
- **Short conversation** (Session 5): Tests minimal display
- **Long conversation** (Session 3): Tests full width utilization
- **Single role** (Session 4): Tests all-orange waveform
- **Tool-heavy** (Session 2/3): Tests dense tool markers
- **Varied heights** (All): Tests 8-level bar visualization

### Conversation Table
- **Scrolling** (Session 3): 32 messages test pagination
- **Sorting by cost** (Session 3): Highest cost items rise
- **Sorting by tokens** (Session 2): Largest messages rise
- **Sorting by delta** (Session 2): Long pauses appear
- **Tool indicators** (All): Tests ⚡ marker placement

### Message Detail Pane
- **Large messages** (Session 2/3): Tests text wrapping
- **Multiple tools** (Session 1/2): Tests tool list display
- **No tools** (Session 5): Tests empty state
- **High cost** (Session 3): Tests cost highlighting
- **Various roles** (All): Tests role formatting

### Metrics Section
- **vs avg comparisons** (All): Each session compares differently
- **Above average** (Session 2/3): Shows ↑ indicators
- **Below average** (Session 4/5): Shows ↓ indicators
- **Token distribution** (All): Various input/output ratios

## Realistic Details

All mock data includes:
- ✅ **Realistic timestamps** (relative to current time)
- ✅ **Realistic token counts** (user shorter, assistant longer)
- ✅ **Realistic costs** (based on actual model pricing)
- ✅ **Realistic tool combinations** (Read before Edit, Glob before Read)
- ✅ **Realistic message timing** (3-8s for quick, minutes for pauses)
- ✅ **Realistic content** (actual development scenarios)
- ✅ **Realistic deltas** (human thinking time, testing time)

## Usage

Navigate between sessions in the overview to see different patterns:

1. **Start with Session 5** (quick question) - simplest case
2. **Move to Session 1** (code review) - typical developer workflow
3. **Check Session 4** (infra check) - automated pattern
4. **Explore Session 2** (bug hunt) - complex debugging
5. **Finish with Session 3** (feature impl) - longest session

Each session stress tests different aspects of the UI!
