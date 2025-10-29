# Quick Start Guide

Get up and running with `gh-notify` in less than 5 minutes!

## 1. Build the Application

```bash
# Make sure you're in the go-github-notify directory
cd go-github-notify

# Download dependencies
go mod tidy

# Build the binary
go build -o gh-notify
```

## 2. Get a GitHub Token

1. Go to: https://github.com/settings/tokens/new?scopes=notifications,repo
2. Add a description: "GitHub Notifications Manager"
3. Click "Generate token"
4. **Copy the token** (you won't see it again!)

## 3. Configure Environment

Create a `.env` file:

```bash
echo "GITHUB_TOKEN=your_token_here" > .env
```

Or export it directly:

```bash
export GITHUB_TOKEN=your_token_here
```

## 4. Try It Out!

### Test Desktop Notifications

```bash
./gh-notify watch --test
```

You should see a test notification appear on your desktop!

### Clean Stale Notifications (Dry Run)

```bash
./gh-notify clean --dry-run
```

This will show you what notifications would be cleaned without actually doing it.

### Actually Clean Stale Notifications

```bash
./gh-notify clean
```

### Start Watching for New Notifications

```bash
./gh-notify watch
```

This will:
- Check for new notifications every minute
- Filter out stale ones automatically
- Send desktop notifications for new actionable items
- Keep running until you press Ctrl+C

## 5. Optional: Install Globally

```bash
# Install to $GOPATH/bin
go install

# Or copy to a directory in your PATH
sudo cp gh-notify /usr/local/bin/

# Then run from anywhere
gh-notify watch
```

## Common Use Cases

### Morning Cleanup

```bash
# Clean up overnight notifications
./gh-notify clean

# Start monitoring
./gh-notify watch
```

### Weekly Deep Clean

```bash
# Clean everything older than 7 days
./gh-notify clean --days 7
```

### Check Every 5 Minutes (Less Frequent)

```bash
./gh-notify watch --interval 5
```

## Troubleshooting

### "GITHUB_TOKEN not set"

Make sure you created the `.env` file or exported the variable:

```bash
# Check if it's set
echo $GITHUB_TOKEN

# Set it if needed
export GITHUB_TOKEN=your_token_here
```

### "401 Bad credentials"

Your token may be invalid or expired. Generate a new one at:
https://github.com/settings/tokens

### Desktop Notifications Not Showing

**macOS:**
- System Preferences → Notifications → Terminal (or your terminal app)
- Make sure notifications are allowed

**Linux:**
- Install libnotify: `sudo apt-get install libnotify-bin`

## Next Steps

Check out the full [README.md](README.md) for:
- Detailed command options
- Customizing filter rules
- Running as a background service
- Architecture details

Happy notification managing! 🔔
