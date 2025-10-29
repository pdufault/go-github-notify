package main

import (
	"fmt"

	"github.com/fatih/color"
)

// CleanOptions holds options for the clean command
type CleanOptions struct {
	DryRun bool
	Days   int
}

// CleanCommand handles cleaning stale notifications
type CleanCommand struct {
	client   *GitHubClient
	analyzer *NotificationAnalyzer
	filter   *FilterEngine
}

// NewCleanCommand creates a new clean command
func NewCleanCommand(client *GitHubClient) *CleanCommand {
	return &CleanCommand{
		client:   client,
		analyzer: NewNotificationAnalyzer(client),
		filter:   NewFilterEngine(),
	}
}

// Execute runs the clean command
func (c *CleanCommand) Execute(opts CleanOptions) error {
	yellow := color.New(color.FgYellow).SprintFunc()
	green := color.New(color.FgGreen).SprintFunc()
	gray := color.New(color.FgHiBlack).SprintFunc()

	fmt.Println("🧹 Finding stale notifications...")

	// Fetch all unread notifications
	notifications, err := c.client.GetNotifications(false, nil)
	if err != nil {
		return fmt.Errorf("failed to fetch notifications: %w", err)
	}

	if len(notifications) == 0 {
		fmt.Println(green("✨ No notifications to clean!"))
		return nil
	}

	// Convert to enriched notifications
	var enriched []*EnrichedNotification
	for _, n := range notifications {
		enriched = append(enriched, ConvertNotification(n))
	}

	// Analyze notifications
	fmt.Printf("Analyzing %d notifications...\n", len(enriched))
	if err := c.analyzer.AnalyzeNotifications(enriched); err != nil {
		return fmt.Errorf("failed to analyze notifications: %w", err)
	}

	// Get stale notifications
	stale := c.filter.GetStaleNotifications(enriched)

	// Also include notifications older than specified days
	if opts.Days > 0 {
		for _, n := range enriched {
			if IsOlderThanDays(n.UpdatedAt, opts.Days) {
				alreadyStale := false
				for _, s := range stale {
					if s.ID == n.ID {
						alreadyStale = true
						break
					}
				}
				if !alreadyStale {
					n.IsStale = true
					n.StaleReason = fmt.Sprintf("Older than %d days", opts.Days)
					stale = append(stale, n)
				}
			}
		}
	}

	if len(stale) == 0 {
		fmt.Println(green("✨ No stale notifications to clean!"))
		return nil
	}

	fmt.Printf(green("✓")+" Found %d stale notifications\n\n", len(stale))

	// Show what will be cleaned
	fmt.Println("Stale notifications to be marked as read:")
	for _, n := range stale {
		fmt.Printf("  • %s\n", n.SubjectTitle)
		if n.StaleReason != "" {
			fmt.Printf("    %s\n", gray(n.StaleReason))
		}
	}

	if opts.DryRun {
		fmt.Println(yellow("\n(Dry run - no changes made)"))
		return nil
	}

	// Mark as read
	fmt.Println("\n🧹 Marking notifications as read...")
	cleaned := 0

	for _, n := range stale {
		if err := c.client.MarkThreadAsRead(n.ID); err != nil {
			fmt.Printf("  ✗ Failed to mark %s as read: %v\n", n.SubjectTitle, err)
			continue
		}
		cleaned++
	}

	fmt.Println(green(fmt.Sprintf("✓ Marked %d notifications as read", cleaned)))

	return nil
}
