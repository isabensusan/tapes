#!/bin/bash
set -e

echo "🎨 Starting Deck TUI Sandbox..."
echo ""
echo "This is a design sandbox with mock data."
echo "Edit ../tui.go to make UI changes, then re-run this script."
echo ""

cd "$(dirname "$0")"
go run .
