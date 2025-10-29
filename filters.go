package main

// FilterEngine applies filtering rules to notifications
type FilterEngine struct {
	rules []FilterRule
}

// FilterRule defines a filtering rule
type FilterRule struct {
	Name        string
	Description string
	Enabled     bool
	Condition   func(*EnrichedNotification) bool
	Action      string // "hide", "mark_low", "highlight", "auto_dismiss"
}

// NewFilterEngine creates a new filter engine with default rules
func NewFilterEngine() *FilterEngine {
	return &FilterEngine{
		rules: getDefaultFilters(),
	}
}

// getDefaultFilters returns the default filtering rules
func getDefaultFilters() []FilterRule {
	return []FilterRule{
		{
			Name:        "hide-merged-prs",
			Description: "Hide notifications for merged pull requests",
			Enabled:     true,
			Condition: func(n *EnrichedNotification) bool {
				return n.SubjectType == SubjectTypePullRequest && n.Status != nil && n.Status.Merged
			},
			Action: "hide",
		},
		{
			Name:        "hide-closed-prs",
			Description: "Hide notifications for closed pull requests",
			Enabled:     true,
			Condition: func(n *EnrichedNotification) bool {
				return n.SubjectType == SubjectTypePullRequest && n.Status != nil && n.Status.State == "closed"
			},
			Action: "hide",
		},
		{
			Name:        "hide-closed-issues",
			Description: "Hide notifications for closed issues",
			Enabled:     true,
			Condition: func(n *EnrichedNotification) bool {
				return n.SubjectType == SubjectTypeIssue && n.Status != nil && n.Status.State == "closed"
			},
			Action: "hide",
		},
		{
			Name:        "hide-reviewed-prs",
			Description: "Hide review requests for PRs you have already reviewed",
			Enabled:     true,
			Condition: func(n *EnrichedNotification) bool {
				return n.Reason == ReasonReviewRequested && n.Status != nil && n.Status.ReviewedByMe
			},
			Action: "hide",
		},
		{
			Name:        "hide-draft-reviews",
			Description: "Hide review requests for draft PRs",
			Enabled:     true,
			Condition: func(n *EnrichedNotification) bool {
				return n.Reason == ReasonReviewRequested && n.Status != nil && n.Status.Draft
			},
			Action: "hide",
		},
		{
			Name:        "deprioritize-old",
			Description: "Mark notifications older than 30 days as low priority",
			Enabled:     true,
			Condition: func(n *EnrichedNotification) bool {
				return IsOlderThanDays(n.UpdatedAt, 30)
			},
			Action: "mark_low",
		},
	}
}

// ApplyFilters filters notifications based on rules and options
func (f *FilterEngine) ApplyFilters(notifications []*EnrichedNotification, includeStale bool) []*EnrichedNotification {
	var filtered []*EnrichedNotification

	for _, n := range notifications {
		shouldHide := false

		// Apply rule-based filters
		for _, rule := range f.rules {
			if rule.Enabled && rule.Condition(n) {
				switch rule.Action {
				case "hide":
					shouldHide = true
				case "auto_dismiss":
					n.IsStale = true
				case "mark_low":
					n.Priority = PriorityLow
				}
			}
		}

		if shouldHide {
			continue
		}

		// Filter out stale unless includeStale is true
		if !includeStale && n.IsStale {
			continue
		}

		filtered = append(filtered, n)
	}

	return filtered
}

// GetStaleNotifications returns only stale notifications
func (f *FilterEngine) GetStaleNotifications(notifications []*EnrichedNotification) []*EnrichedNotification {
	var stale []*EnrichedNotification

	for _, n := range notifications {
		// Apply rules to mark as stale
		for _, rule := range f.rules {
			if rule.Enabled && rule.Condition(n) {
				if rule.Action == "hide" || rule.Action == "auto_dismiss" {
					if !n.IsStale {
						// If the filter would hide it, consider it stale
						n.IsStale = true
						if n.StaleReason == "" {
							n.StaleReason = rule.Description
						}
					}
				}
			}
		}

		if n.IsStale {
			stale = append(stale, n)
		}
	}

	return stale
}
