package main

import (
	"context"
	"fmt"
	"os"
	"time"

	deckcmder "github.com/papercomputeco/tapes/cmd/tapes/deck"
	"github.com/papercomputeco/tapes/pkg/deck"
)

func main() {
	ctx := context.Background()

	// Create mock data
	mockQuery := NewMockQuery()

	// Set up default filters (can be modified for testing different views)
	filters := deck.Filters{
		Sort:  "cost",            // Options: cost, time, tokens, duration
		Since: 30 * 24 * time.Hour, // Default to 30 days
		// Model: "claude-sonnet-4.5", // Uncomment to filter by model
		// Status: deck.StatusCompleted, // Uncomment to filter by status
	}

	fmt.Println("🎨 Starting Deck TUI Sandbox")
	fmt.Println("This is a design sandbox with mock data for iterating on the UI")
	fmt.Println()

	// Run the TUI with mock data
	if err := deckcmder.RunDeckTUI(ctx, mockQuery, filters); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
