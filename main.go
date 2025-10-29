package main

import (
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
)

var (
	version = "1.0.0"
)

func checkAndCreateClient() (*GitHubClient, error) {
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		red := color.New(color.FgRed).SprintFunc()
		cyan := color.New(color.FgCyan).SprintFunc()
		gray := color.New(color.FgHiBlack).SprintFunc()
		yellow := color.New(color.FgYellow).SprintFunc()

		fmt.Println(red("Error: GITHUB_TOKEN environment variable is not set"))
		fmt.Println("\nTo use this tool, you need to:")
		fmt.Println("1. Create a GitHub Personal Access Token:")
		fmt.Println("   " + cyan("https://github.com/settings/tokens/new?scopes=notifications,repo"))
		fmt.Println("2. Copy the generated token")
		fmt.Println("3. Create a .env file with:")
		fmt.Println("   " + gray("GITHUB_TOKEN=your_token_here"))
		fmt.Println("\nOr set the environment variable directly:")
		fmt.Println("   " + gray("export GITHUB_TOKEN=your_token_here"))
		fmt.Println("\nQuick setup: " + yellow("Create a .env file in the current directory"))
		os.Exit(1)
	}

	return NewGitHubClient(token)
}

func main() {
	// Load .env file if it exists
	_ = godotenv.Load()

	// Create root command
	rootCmd := &cobra.Command{
		Use:     "gh-notify",
		Short:   "Smart GitHub notifications manager",
		Version: version,
		Long: `A smart CLI tool to filter out stale GitHub notifications and focus on what
actually needs your attention. No more notifications for already-merged PRs!`,
	}

	// Clean command
	var cleanDryRun bool
	var cleanDays int

	cleanCmd := &cobra.Command{
		Use:   "clean",
		Short: "Mark stale notifications as read",
		Long:  "Find and mark stale notifications (merged/closed PRs, closed issues, old notifications) as read",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := checkAndCreateClient()
			if err != nil {
				return fmt.Errorf("failed to create client: %w", err)
			}
			cleanCommand := NewCleanCommand(client)
			return cleanCommand.Execute(CleanOptions{
				DryRun: cleanDryRun,
				Days:   cleanDays,
			})
		},
	}

	cleanCmd.Flags().BoolVar(&cleanDryRun, "dry-run", false, "Show what would be cleaned without actually doing it")
	cleanCmd.Flags().IntVarP(&cleanDays, "days", "d", 0, "Also clean notifications older than N days")

	// Watch command
	var watchInterval int
	var watchTest bool

	watchCmd := &cobra.Command{
		Use:   "watch",
		Short: "Watch for new notifications and show desktop alerts",
		Long:  "Monitor GitHub notifications and send desktop notifications for new actionable items",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := checkAndCreateClient()
			if err != nil {
				return fmt.Errorf("failed to create client: %w", err)
			}
			watcher := NewNotificationWatcher(client)

			if watchTest {
				return watcher.SendTestNotification()
			}

			return watcher.Start(WatchOptions{
				Interval: watchInterval,
			})
		},
	}

	watchCmd.Flags().IntVarP(&watchInterval, "interval", "i", 1, "Check interval in minutes")
	watchCmd.Flags().BoolVar(&watchTest, "test", false, "Send a test notification")

	// Add commands to root
	rootCmd.AddCommand(cleanCmd)
	rootCmd.AddCommand(watchCmd)

	// Execute
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
