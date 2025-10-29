package main

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/google/go-github/v58/github"
	"golang.org/x/oauth2"
)

// GitHubClient wraps the GitHub API client
type GitHubClient struct {
	client   *github.Client
	ctx      context.Context
	username string
}

// NewGitHubClient creates a new GitHub client
func NewGitHubClient(token string) (*GitHubClient, error) {
	ctx := context.Background()
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: token},
	)
	tc := oauth2.NewClient(ctx, ts)
	client := github.NewClient(tc)

	// Get current user
	user, _, err := client.Users.Get(ctx, "")
	if err != nil {
		return nil, fmt.Errorf("failed to authenticate: %w", err)
	}

	return &GitHubClient{
		client:   client,
		ctx:      ctx,
		username: user.GetLogin(),
	}, nil
}

// GetNotifications fetches notifications from GitHub
func (c *GitHubClient) GetNotifications(all bool, since *time.Time) ([]*github.Notification, error) {
	opts := &github.NotificationListOptions{
		All: all,
		ListOptions: github.ListOptions{
			PerPage: 100,
		},
	}

	if since != nil {
		opts.Since = *since
	}

	var allNotifications []*github.Notification

	for {
		notifications, resp, err := c.client.Activity.ListNotifications(c.ctx, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch notifications: %w", err)
		}

		allNotifications = append(allNotifications, notifications...)

		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allNotifications, nil
}

// GetPullRequest fetches PR details
func (c *GitHubClient) GetPullRequest(owner, repo string, number int) (*github.PullRequest, []*github.PullRequestReview, error) {
	pr, _, err := c.client.PullRequests.Get(c.ctx, owner, repo, number)
	if err != nil {
		return nil, nil, err
	}

	reviews, _, err := c.client.PullRequests.ListReviews(c.ctx, owner, repo, number, nil)
	if err != nil {
		return pr, nil, err
	}

	return pr, reviews, nil
}

// GetIssue fetches issue details
func (c *GitHubClient) GetIssue(owner, repo string, number int) (*github.Issue, error) {
	issue, _, err := c.client.Issues.Get(c.ctx, owner, repo, number)
	if err != nil {
		return nil, err
	}
	return issue, nil
}

// MarkThreadAsRead marks a notification thread as read
func (c *GitHubClient) MarkThreadAsRead(threadID string) error {
	_, err := c.client.Activity.MarkThreadRead(c.ctx, threadID)
	return err
}

// UnsubscribeFromThread unsubscribes from a notification thread
func (c *GitHubClient) UnsubscribeFromThread(threadID string) error {
	_, err := c.client.Activity.DeleteThreadSubscription(c.ctx, threadID)
	return err
}

// DeleteNotification marks as read and unsubscribes
func (c *GitHubClient) DeleteNotification(threadID string) error {
	// Mark as read
	if err := c.MarkThreadAsRead(threadID); err != nil {
		return err
	}

	// Try to unsubscribe (non-critical)
	_ = c.UnsubscribeFromThread(threadID)

	return nil
}

// ExtractPROrIssueNumber extracts PR/Issue number from GitHub API URL
func ExtractPROrIssueNumber(url string) (string, int, string, string, error) {
	if url == "" {
		return "", 0, "", "", fmt.Errorf("empty URL")
	}

	// Pattern: https://api.github.com/repos/{owner}/{repo}/pulls/{number}
	prPattern := regexp.MustCompile(`repos/([^/]+)/([^/]+)/pulls/(\d+)`)
	if matches := prPattern.FindStringSubmatch(url); matches != nil {
		num, _ := strconv.Atoi(matches[3])
		return "pr", num, matches[1], matches[2], nil
	}

	// Pattern: https://api.github.com/repos/{owner}/{repo}/issues/{number}
	issuePattern := regexp.MustCompile(`repos/([^/]+)/([^/]+)/issues/(\d+)`)
	if matches := issuePattern.FindStringSubmatch(url); matches != nil {
		num, _ := strconv.Atoi(matches[3])
		return "issue", num, matches[1], matches[2], nil
	}

	return "", 0, "", "", fmt.Errorf("could not extract PR/Issue number from URL")
}

// IsOlderThanDays checks if a timestamp is older than specified days
func IsOlderThanDays(t time.Time, days int) bool {
	cutoff := time.Now().AddDate(0, 0, -days)
	return t.Before(cutoff)
}

// ConvertNotification converts GitHub notification to enriched notification
func ConvertNotification(n *github.Notification) *EnrichedNotification {
	en := &EnrichedNotification{
		ID:           n.GetID(),
		RepoFullName: n.GetRepository().GetFullName(),
		RepoOwner:    n.GetRepository().GetOwner().GetLogin(),
		RepoName:     n.GetRepository().GetName(),
		SubjectTitle: n.GetSubject().GetTitle(),
		SubjectType:  n.GetSubject().GetType(),
		Reason:       n.GetReason(),
		Unread:       n.GetUnread(),
		UpdatedAt:    n.GetUpdatedAt().Time,
	}

	if url := n.GetSubject().GetURL(); url != "" {
		en.SubjectURL = &url
	}

	if lastRead := n.GetLastReadAt(); !lastRead.IsZero() {
		t := lastRead.Time
		en.LastReadAt = &t
	}

	return en
}
