# GitHub Notifications Manager (Go) 🔔

A standalone Go application to monitor GitHub notifications, clean up stale notifications, and receive desktop notifications for new actionable items.

## Features

### 🧹 Clean Command
Automatically finds and marks stale notifications as read:
- Notifications for merged pull requests
- Notifications for closed PRs and issues
- Review requests for PRs you've already reviewed
- Review requests for draft PRs
- Notifications older than a specified number of days

### 🔔 Watch Mode
Real-time monitoring with desktop notifications:
- Polls GitHub API at regular intervals (default: 1 minute)
- Filters out stale notifications before alerting
- Sends native desktop notifications (macOS/Linux/Windows)
- Priority-based notification titles (🚨 urgent, ⚠️ high, 🔵 medium, ⚪ low)
- Tracks seen notifications to avoid duplicates

## Installation

### Prerequisites
- Go 1.21 or higher
- GitHub Personal Access Token with `notifications` and `repo` scopes

### Build from Source

```bash
# Clone or navigate to the directory
cd go-github-notify

# Download dependencies
go mod tidy

# Build the binary
go build -o gh-notify

# Optional: Install globally
go install
```

## Setup

### 1. Create a GitHub Personal Access Token

1. Go to https://github.com/settings/tokens/new?scopes=notifications,repo
2. Add a description (e.g., "GitHub Notifications Manager")
3. Select the following scopes:
   - `notifications` - Access notifications
   - `repo` - Access repository information
4. Click "Generate token"
5. Copy the token (⚠️ save it now, you won't see it again!)

### 2. Configure Environment

Create a `.env` file in the directory where you'll run the tool:

```bash
GITHUB_TOKEN=your_github_personal_access_token_here
```

Or set the environment variable directly:

```bash
export GITHUB_TOKEN=your_github_personal_access_token_here
```

## Usage

### Clean Command

Mark stale notifications as read:

```bash
# Dry run - see what would be cleaned
./gh-notify clean --dry-run

# Actually clean stale notifications
./gh-notify clean

# Clean notifications older than 7 days
./gh-notify clean --days 7

# Combine both - stale + old notifications (dry run)
./gh-notify clean --days 7 --dry-run
```

**Options:**
- `--dry-run` - Show what would be cleaned without making changes
- `-d, --days N` - Also include notifications older than N days

**Example output:**
```
🧹 Finding stale notifications...
Analyzing 42 notifications...
✓ Found 8 stale notifications

Stale notifications to be marked as read:
  • Add authentication system
    PR is already merged
  • Fix critical bug
    PR is closed
  • Update dependencies
    You have already reviewed this PR

🧹 Marking notifications as read...
✓ Marked 3 notifications as read
```

### Watch Mode

Monitor for new notifications with desktop alerts:

```bash
# Start watching (check every minute)
./gh-notify watch

# Check every 5 minutes instead
./gh-notify watch --interval 5

# Send a test notification
./gh-notify watch --test
```

**Options:**
- `-i, --interval N` - Check interval in minutes (default: 1)
- `--test` - Send a test desktop notification to verify setup

**Example output:**
```
🔔 GitHub Notification Watcher Started
Checking every 1 minute(s) for new notifications...
Press Ctrl+C to stop

Tracking 15 existing notifications
Checking for new notifications... ✓ Found 2 new notification(s)
🔀 high Add new feature
   myorg/backend • review_requested

📝 medium Security update needed
   myorg/frontend • mention
```

**Desktop Notifications:**

You'll receive native OS notifications with:
- **Title**: Priority emoji + notification type (e.g., "⚠️ Review Request - myorg/repo")
- **Message**: PR/Issue title
- **Priority-based titles**: Urgent (🚨), High (⚠️), Medium (🔵), Low (⚪)

## How It Works

### Smart Filtering

The tool analyzes each notification by:

1. **Fetching the actual state** of the PR/Issue from GitHub API
2. **Checking if it's stale:**
   - PR is already merged
   - PR/Issue is closed
   - You've already reviewed the PR
   - PR is still a draft
   - Notification is older than 30 days
3. **Assigning priority:**
   - **Urgent**: Security alerts
   - **High**: Review requests, mentions
   - **Medium**: CI activity, comments, state changes
   - **Low**: Everything else

### Filter Rules

Default filters automatically hide:
- ✅ Merged pull requests
- ✅ Closed PRs and issues
- ✅ Review requests you've already acted on
- ✅ Review requests for draft PRs
- ✅ Notifications older than 30 days (marked as low priority)

## Examples

### Morning Workflow

```bash
# Clean up overnight notifications
./gh-notify clean

# Start monitoring for new ones
./gh-notify watch
```

### Background Monitoring

Run as a background service (using a process manager like systemd, launchd, or PM2):

```bash
# Quick background mode (bash)
nohup ./gh-notify watch > /tmp/gh-notify.log 2>&1 &

# Or use screen/tmux for persistent sessions
screen -S gh-notify ./gh-notify watch
```

### Weekly Cleanup

```bash
# Clean notifications older than 7 days
./gh-notify clean --days 7
```

## Configuration

### Environment Variables

- `GITHUB_TOKEN` - (Required) Your GitHub Personal Access Token
- `GITHUB_API_URL` - (Optional) Custom GitHub API URL for GitHub Enterprise

### Customization

To modify filter rules, edit `filters.go` and rebuild:

```go
// Example: Add a custom filter
{
    Name:        "hide-dependabot",
    Description: "Hide Dependabot notifications",
    Enabled:     true,
    Condition: func(n *EnrichedNotification) bool {
        return strings.Contains(n.SubjectTitle, "dependabot")
    },
    Action: "hide",
}
```

## Troubleshooting

### Desktop Notifications Not Working

**macOS:**
- Grant notification permissions: System Preferences → Notifications → Terminal (or your terminal app)
- Test with: `./gh-notify watch --test`

**Linux:**
- Requires `libnotify` or `notify-send`
- Install: `sudo apt-get install libnotify-bin` (Debian/Ubuntu)

**Windows:**
- Notifications use Windows 10+ toast notifications
- Should work out of the box on Windows 10/11

### Authentication Errors

If you get `401 Unauthorized`:
1. Check your token has the correct scopes (`notifications`, `repo`)
2. Verify the token hasn't expired
3. Ensure `GITHUB_TOKEN` is set correctly

### Rate Limiting

GitHub API has rate limits (5000 requests/hour for authenticated users). This tool is designed to stay well within limits, but if you hit the limit:
- Increase the watch interval (`--interval 5` for 5 minutes)
- Use a different token
- Wait for the limit to reset

## Architecture

The application is structured into these components:

- **`client.go`** - GitHub API client wrapper
- **`analyzer.go`** - Analyzes notifications and checks PR/Issue status
- **`filters.go`** - Filter engine with smart rules
- **`clean.go`** - Clean command implementation
- **`watcher.go`** - Watch mode with notification tracking
- **`types.go`** - Type definitions
- **`main.go`** - CLI entry point with Cobra commands

## Comparison with TypeScript Version

This Go version includes only the **clean** and **watch** functionality from the original TypeScript codebase:

✅ **Included:**
- Clean command (mark stale notifications as read)
- Watch mode with desktop notifications
- Smart filtering (merged PRs, closed issues, etc.)
- Priority-based categorization

❌ **Not Included:**
- List command (display notifications in terminal)
- Stats command (statistics and analytics)
- Filters command (manage filter rules)
- Analyze command (detailed notification analysis)

## Development

```bash
# Run directly
go run . clean --dry-run
go run . watch --test

# Build
go build -o gh-notify

# Run tests (if added)
go test ./...

# Format code
go fmt ./...
```

## Contributing

Contributions are welcome! Feel free to:
- Add new filter rules
- Improve notification formatting
- Add cross-platform notification support
- Enhance error handling

## License

Apache License 2.0 - See [LICENSE](LICENSE) file for details

---

Built with ❤️ in Go to reduce notification fatigue and improve developer productivity.
