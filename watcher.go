package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fatih/color"
	"github.com/gen2brain/beeep"
)

// WatchOptions holds options for the watch command
type WatchOptions struct {
	Interval int  // minutes
	Test     bool // send test notification
}

// NotificationWatcher watches for new GitHub notifications
type NotificationWatcher struct {
	client              *GitHubClient
	analyzer            *NotificationAnalyzer
	filter              *FilterEngine
	lastCheckTime       time.Time
	seenNotificationIDs map[string]bool
}

// NewNotificationWatcher creates a new notification watcher
func NewNotificationWatcher(client *GitHubClient) *NotificationWatcher {
	return &NotificationWatcher{
		client:              client,
		analyzer:            NewNotificationAnalyzer(client),
		filter:              NewFilterEngine(),
		lastCheckTime:       time.Now(),
		seenNotificationIDs: make(map[string]bool),
	}
}

// Start begins watching for notifications
func (w *NotificationWatcher) Start(opts WatchOptions) error {
	green := color.New(color.FgGreen).SprintFunc()
	gray := color.New(color.FgHiBlack).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()

	fmt.Println(green("🔔 GitHub Notification Watcher Started"))
	fmt.Println(gray(fmt.Sprintf("Checking every %d minute(s) for new notifications...", opts.Interval)))
	fmt.Println(gray("Press Ctrl+C to stop\n"))

	// Initial check
	if err := w.checkForNewNotifications(true); err != nil {
		return err
	}

	// Set up signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Set up ticker
	ticker := time.NewTicker(time.Duration(opts.Interval) * time.Minute)
	defer ticker.Stop()

	// Run loop
	for {
		select {
		case <-ticker.C:
			if err := w.checkForNewNotifications(false); err != nil {
				fmt.Printf("Error checking notifications: %v\n", err)
			}
		case <-sigChan:
			fmt.Println(yellow("\n\nStopping notification watcher..."))
			return nil
		}
	}
}

// SendTestNotification sends a test notification
func (w *NotificationWatcher) SendTestNotification() error {
	green := color.New(color.FgGreen).SprintFunc()

	fmt.Println("Sending test notification...")

	err := beeep.Notify(
		"🔔 GitHub Notifications Manager",
		"Watcher is working! You'll receive notifications for new GitHub activity.",
		"",
	)
	if err != nil {
		return fmt.Errorf("failed to send notification: %w", err)
	}

	fmt.Println(green("✓ Test notification sent!"))
	return nil
}

// checkForNewNotifications checks for new notifications
func (w *NotificationWatcher) checkForNewNotifications(isInitial bool) error {
	gray := color.New(color.FgHiBlack).SprintFunc()
	green := color.New(color.FgGreen).SprintFunc()

	if !isInitial {
		fmt.Print(gray("Checking for new notifications... "))
	}

	// Fetch unread notifications
	since := w.lastCheckTime
	notifications, err := w.client.GetNotifications(false, &since)
	if err != nil {
		if !isInitial {
			fmt.Println("✗")
		}
		return fmt.Errorf("failed to fetch notifications: %w", err)
	}

	if len(notifications) == 0 {
		if !isInitial {
			fmt.Println(green("✓ No new notifications"))
		}
		return nil
	}

	// Convert to enriched notifications
	var enriched []*EnrichedNotification
	for _, n := range notifications {
		enriched = append(enriched, ConvertNotification(n))
	}

	// Analyze notifications
	if err := w.analyzer.AnalyzeNotifications(enriched); err != nil {
		return fmt.Errorf("failed to analyze: %w", err)
	}

	// Apply filters
	filtered := w.filter.ApplyFilters(enriched, false)

	// Find truly new notifications (not seen before)
	var newNotifications []*EnrichedNotification
	for _, n := range filtered {
		if !w.seenNotificationIDs[n.ID] {
			newNotifications = append(newNotifications, n)
		}
	}

	if len(newNotifications) == 0 {
		if !isInitial {
			fmt.Println(green("✓ No new actionable notifications"))
		}
	} else {
		if !isInitial {
			fmt.Println(green(fmt.Sprintf("✓ Found %d new notification(s)", len(newNotifications))))
		}

		// Send desktop notifications and log
		for _, n := range newNotifications {
			if err := w.sendDesktopNotification(n); err != nil {
				fmt.Printf("Warning: Failed to send desktop notification: %v\n", err)
			}
			w.logNotification(n)
			w.seenNotificationIDs[n.ID] = true
		}
	}

	// Track all filtered notifications on initial load
	if isInitial {
		for _, n := range filtered {
			w.seenNotificationIDs[n.ID] = true
		}
		fmt.Println(gray(fmt.Sprintf("Tracking %d existing notifications", len(w.seenNotificationIDs))))
	}

	// Update last check time
	w.lastCheckTime = time.Now()

	return nil
}

// sendDesktopNotification sends a macOS notification
func (w *NotificationWatcher) sendDesktopNotification(n *EnrichedNotification) error {
	title := getNotificationTitle(n)
	message := n.SubjectTitle
	subtitle := n.RepoFullName

	// Combine title and subtitle for the notification title
	notifTitle := fmt.Sprintf("%s - %s", title, subtitle)

	// Note: beeep doesn't support sound/action customization on macOS like node-notifier
	// For full feature parity, you might want to use a native AppleScript approach
	return beeep.Notify(notifTitle, message, "")
}

// getNotificationTitle returns a formatted title based on notification attributes
func getNotificationTitle(n *EnrichedNotification) string {
	priorityEmoji := map[string]string{
		PriorityUrgent: "🚨",
		PriorityHigh:   "⚠️",
		PriorityMedium: "🔵",
		PriorityLow:    "⚪",
	}

	emoji := priorityEmoji[n.Priority]

	switch n.Reason {
	case ReasonReviewRequested:
		return fmt.Sprintf("%s Review Request", emoji)
	case ReasonMention:
		return fmt.Sprintf("%s You were mentioned", emoji)
	case ReasonTeamMention:
		return fmt.Sprintf("%s Team mention", emoji)
	case ReasonSecurityAlert:
		return "🚨 Security Alert"
	case ReasonCIActivity:
		return fmt.Sprintf("%s CI Activity", emoji)
	case ReasonComment:
		return fmt.Sprintf("%s New Comment", emoji)
	case ReasonStateChange:
		return fmt.Sprintf("%s State Changed", emoji)
	default:
		return fmt.Sprintf("%s GitHub Notification", emoji)
	}
}

// logNotification logs a notification to the console
func (w *NotificationWatcher) logNotification(n *EnrichedNotification) {
	typeIcon := "📝"
	if n.SubjectType == SubjectTypePullRequest {
		typeIcon = "🔀"
	}

	var colorFunc func(a ...interface{}) string
	switch n.Priority {
	case PriorityUrgent:
		colorFunc = color.New(color.FgRed).SprintFunc()
	case PriorityHigh:
		colorFunc = color.New(color.FgYellow).SprintFunc()
	case PriorityMedium:
		colorFunc = color.New(color.FgBlue).SprintFunc()
	default:
		colorFunc = color.New(color.FgHiBlack).SprintFunc()
	}

	gray := color.New(color.FgHiBlack).SprintFunc()

	fmt.Printf("%s %s %s\n", typeIcon, colorFunc(n.Priority), n.SubjectTitle)
	fmt.Printf("   %s\n\n", gray(fmt.Sprintf("%s • %s", n.RepoFullName, n.Reason)))
}
