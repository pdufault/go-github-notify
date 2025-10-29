package main

import (
	"fmt"
	"strings"
	"time"
)

// NotificationAnalyzer analyzes and enriches notifications
type NotificationAnalyzer struct {
	client *GitHubClient
}

// NewNotificationAnalyzer creates a new analyzer
func NewNotificationAnalyzer(client *GitHubClient) *NotificationAnalyzer {
	return &NotificationAnalyzer{
		client: client,
	}
}

// AnalyzeNotifications enriches notifications with status and analysis
func (a *NotificationAnalyzer) AnalyzeNotifications(notifications []*EnrichedNotification) error {
	for _, n := range notifications {
		if err := a.analyzeNotification(n); err != nil {
			// Log error but continue with other notifications
			fmt.Printf("Warning: Failed to analyze notification %s: %v\n", n.ID, err)
		}
	}
	return nil
}

// analyzeNotification analyzes a single notification
func (a *NotificationAnalyzer) analyzeNotification(n *EnrichedNotification) error {
	// Determine priority and category
	a.determinePriority(n)
	a.determineCategory(n)

	// Check if we need to fetch additional status
	if n.SubjectURL == nil {
		return nil
	}

	itemType, number, owner, repo, err := ExtractPROrIssueNumber(*n.SubjectURL)
	if err != nil {
		return nil // Not a PR or Issue, skip
	}

	// Fetch status based on type
	if itemType == "pr" {
		return a.analyzePullRequest(n, owner, repo, number)
	} else if itemType == "issue" {
		return a.analyzeIssue(n, owner, repo, number)
	}

	return nil
}

// analyzePullRequest fetches and analyzes PR status
func (a *NotificationAnalyzer) analyzePullRequest(n *EnrichedNotification, owner, repo string, number int) error {
	pr, reviews, err := a.client.GetPullRequest(owner, repo, number)
	if err != nil {
		// PR might be deleted or inaccessible
		if strings.Contains(err.Error(), "404") {
			n.Status = &NotificationStatus{
				State:  "closed",
				Merged: false,
			}
			n.IsStale = true
			n.StaleReason = "PR no longer exists"
			return nil
		}
		return err
	}

	status := &NotificationStatus{
		State:     pr.GetState(),
		Merged:    pr.GetMerged(),
		Draft:     pr.GetDraft(),
		Mergeable: pr.Mergeable,
	}

	if pr.GetClosedAt().Time.IsZero() {
		status.ClosedAt = nil
	} else {
		t := pr.GetClosedAt().Time
		status.ClosedAt = &t
	}

	// Check reviews
	if reviews != nil {
		for _, review := range reviews {
			if review.GetUser().GetLogin() == a.client.username {
				status.ReviewedByMe = true
			}
			if review.GetState() == "APPROVED" {
				status.IsApproved = true
			}
			if review.GetState() == "CHANGES_REQUESTED" {
				status.HasRequestedChanges = true
			}
		}
	}

	n.Status = status

	// Determine if stale
	a.checkIfStale(n)

	return nil
}

// analyzeIssue fetches and analyzes issue status
func (a *NotificationAnalyzer) analyzeIssue(n *EnrichedNotification, owner, repo string, number int) error {
	issue, err := a.client.GetIssue(owner, repo, number)
	if err != nil {
		// Issue might be deleted or inaccessible
		if strings.Contains(err.Error(), "404") {
			n.Status = &NotificationStatus{
				State: "closed",
			}
			n.IsStale = true
			n.StaleReason = "Issue no longer exists"
			return nil
		}
		return err
	}

	status := &NotificationStatus{
		State: issue.GetState(),
	}

	if issue.GetClosedAt().Time.IsZero() {
		status.ClosedAt = nil
	} else {
		t := issue.GetClosedAt().Time
		status.ClosedAt = &t
	}

	n.Status = status

	// Determine if stale
	a.checkIfStale(n)

	return nil
}

// checkIfStale determines if a notification is stale
func (a *NotificationAnalyzer) checkIfStale(n *EnrichedNotification) {
	if n.Status == nil {
		return
	}

	// PR is merged
	if n.SubjectType == SubjectTypePullRequest && n.Status.Merged {
		n.IsStale = true
		n.StaleReason = "PR is already merged"
		return
	}

	// PR/Issue is closed
	if n.Status.State == "closed" {
		n.IsStale = true
		if n.SubjectType == SubjectTypePullRequest {
			n.StaleReason = "PR is closed"
		} else {
			n.StaleReason = "Issue is closed"
		}
		return
	}

	// Already reviewed
	if n.Reason == ReasonReviewRequested && n.Status.ReviewedByMe {
		n.IsStale = true
		n.StaleReason = "You have already reviewed this PR"
		return
	}

	// Draft PR review request
	if n.Reason == ReasonReviewRequested && n.Status.Draft {
		n.IsStale = true
		n.StaleReason = "PR is still a draft"
		return
	}

	// Old notification
	if IsOlderThanDays(n.UpdatedAt, 30) {
		n.IsStale = true
		daysSince := int(time.Since(n.UpdatedAt).Hours() / 24)
		n.StaleReason = fmt.Sprintf("Not updated for %d days", daysSince)
		return
	}
}

// determinePriority assigns priority based on notification attributes
func (a *NotificationAnalyzer) determinePriority(n *EnrichedNotification) {
	// Security alerts are urgent
	if n.Reason == ReasonSecurityAlert {
		n.Priority = PriorityUrgent
		n.ActionRequired = true
		return
	}

	// Review requests and mentions are high priority
	if n.Reason == ReasonReviewRequested || n.Reason == ReasonMention || n.Reason == ReasonTeamMention {
		n.Priority = PriorityHigh
		n.ActionRequired = true
		return
	}

	// CI activity and comments are medium
	if n.Reason == ReasonCIActivity || n.Reason == ReasonComment || n.Reason == ReasonStateChange {
		n.Priority = PriorityMedium
		return
	}

	// Default to low
	n.Priority = PriorityLow
}

// determineCategory assigns category based on reason
func (a *NotificationAnalyzer) determineCategory(n *EnrichedNotification) {
	switch n.Reason {
	case ReasonReviewRequested:
		n.Category = CategoryReview
	case ReasonMention, ReasonTeamMention:
		n.Category = CategoryMention
	case ReasonSecurityAlert:
		n.Category = CategorySecurity
	case ReasonCIActivity:
		n.Category = CategoryCI
	case ReasonComment, ReasonStateChange:
		n.Category = CategoryUpdate
	default:
		n.Category = CategoryInfo
	}
}
