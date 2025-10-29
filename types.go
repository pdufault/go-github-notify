package main

import "time"

// NotificationStatus represents the enriched status of a notification
type NotificationStatus struct {
	State              string
	Merged             bool
	Draft              bool
	Mergeable          *bool
	ReviewedByMe       bool
	IsApproved         bool
	HasRequestedChanges bool
	ClosedAt           *time.Time
}

// EnrichedNotification extends the GitHub notification with analysis
type EnrichedNotification struct {
	ID           string
	RepoFullName string
	RepoOwner    string
	RepoName     string
	SubjectTitle string
	SubjectType  string
	SubjectURL   *string
	Reason       string
	Unread       bool
	UpdatedAt    time.Time
	LastReadAt   *time.Time

	// Enriched fields
	Status         *NotificationStatus
	IsStale        bool
	StaleReason    string
	Priority       string
	Category       string
	ActionRequired bool
}

// Priority levels
const (
	PriorityUrgent = "urgent"
	PriorityHigh   = "high"
	PriorityMedium = "medium"
	PriorityLow    = "low"
)

// Categories
const (
	CategoryReview   = "review"
	CategoryMention  = "mention"
	CategoryUpdate   = "update"
	CategorySecurity = "security"
	CategoryCI       = "ci"
	CategoryInfo     = "info"
)

// Notification reasons
const (
	ReasonReviewRequested = "review_requested"
	ReasonMention         = "mention"
	ReasonTeamMention     = "team_mention"
	ReasonSecurityAlert   = "security_alert"
	ReasonCIActivity      = "ci_activity"
	ReasonComment         = "comment"
	ReasonStateChange     = "state_change"
	ReasonSubscribed      = "subscribed"
	ReasonAssign          = "assign"
	ReasonAuthor          = "author"
)

// Subject types
const (
	SubjectTypePullRequest = "PullRequest"
	SubjectTypeIssue       = "Issue"
	SubjectTypeRelease     = "Release"
	SubjectTypeDiscussion  = "Discussion"
	SubjectTypeCommit      = "Commit"
)
