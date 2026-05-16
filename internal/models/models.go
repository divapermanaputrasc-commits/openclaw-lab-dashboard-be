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

type SkillReview struct {
	ID                       uuid.UUID `json:"id"`
	SkillName                string    `json:"skill_name"`
	Source                   string    `json:"source"`
	Purpose                  *string   `json:"purpose"`
	RiskLevel                string    `json:"risk_level"`
	InstallDecision          string    `json:"install_decision"`
	HasRemoteScript          bool      `json:"has_remote_script"`
	AsksForSecrets           bool      `json:"asks_for_secrets"`
	BroadFilesystemAccess    bool      `json:"broad_filesystem_access"`
	SuspiciousInstallCommand bool      `json:"suspicious_install_command"`
	UnknownDependency        bool      `json:"unknown_dependency"`
	CredentialAccessRisk     bool      `json:"credential_access_risk"`
	Notes                    *string   `json:"notes"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}

type SkillReviewSummary struct {
	TotalReviews     int `json:"total_reviews"`
	LowRiskCount     int `json:"low_risk_count"`
	MediumRiskCount  int `json:"medium_risk_count"`
	HighRiskCount    int `json:"high_risk_count"`
	RejectedCount    int `json:"rejected_count"`
	NeedsReviewCount int `json:"needs_review_count"`
}
