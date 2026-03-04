package services

import "time"

// RevocationSummary provides aggregate counts of revocation events.
type RevocationSummary struct {
	TotalQueued      int  `json:"total_queued"`
	TotalCompleted   int  `json:"total_completed"`
	TotalFailed      int  `json:"total_failed"`
	TotalSkipped     int  `json:"total_skipped"`
	TotalResolved    int  `json:"total_resolved"`
	FailedLast24h    int  `json:"failed_last_24h"`
	CompletedLast24h int  `json:"completed_last_24h"`
	NatsConnected    bool `json:"nats_connected"`
}

// RevocationEventEntry represents a single revocation event with parsed metadata.
type RevocationEventEntry struct {
	ID               string    `json:"id"`
	Action           string    `json:"action"`
	UserEmail        string    `json:"user_email,omitempty"`
	ApplicationID    string    `json:"application_id,omitempty"`
	ApplicationName  string    `json:"application_name,omitempty"`
	RoleID           string    `json:"role_id,omitempty"`
	GoogleGroupEmail string    `json:"google_group_email,omitempty"`
	Error            string    `json:"error,omitempty"`
	Reason           string    `json:"reason,omitempty"`
	Attempts         int       `json:"attempts,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

// RevocationEventResult holds a paginated list of revocation events.
type RevocationEventResult struct {
	Events []RevocationEventEntry `json:"events"`
	Total  int                    `json:"total"`
}

// RevocationEventFilter specifies criteria for querying revocation events.
type RevocationEventFilter struct {
	Status    string
	UserEmail string
	StartDate *time.Time
	EndDate   *time.Time
}
