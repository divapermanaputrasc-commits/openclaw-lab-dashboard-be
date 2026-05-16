package models

import (
	"time"

	"github.com/google/uuid"
)

type TestRunStatus string

const (
	StatusSuccess   TestRunStatus = "success"
	StatusError     TestRunStatus = "error"
	StatusTimeout   TestRunStatus = "timeout"
	StatusCancelled TestRunStatus = "cancelled"
)

type TestRun struct {
	ID           uuid.UUID     `json:"id"`
	Provider     string        `json:"provider"`
	Model        string        `json:"model"`
	TestName     string        `json:"test_name"`
	TaskType     string        `json:"task_type"`
	BeforeTokens int           `json:"before_tokens"`
	AfterTokens  int           `json:"after_tokens"`
	TokenDelta   int           `json:"token_delta"`
	Status       TestRunStatus `json:"status"`
	ErrorMessage *string       `json:"error_message"`
	Notes        *string       `json:"notes"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}

type DashboardSummary struct {
	TotalRuns       int     `json:"total_runs"`
	SuccessCount    int     `json:"success_count"`
	ErrorCount      int     `json:"error_count"`
	TimeoutCount    int     `json:"timeout_count"`
	CancelledCount  int     `json:"cancelled_count"`
	SuccessRate     float64 `json:"success_rate"`
	TotalTokenDelta int     `json:"total_token_delta"`
	AvgTokenDelta   float64 `json:"avg_token_delta"`
	HighestTokenRun int     `json:"highest_token_run"`
}
