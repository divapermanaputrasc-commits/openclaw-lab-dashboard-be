package runs

import (
	"errors"
	"fmt"

	"github.com/username/openclaw-lab-dashboard/internal/models"
)

var (
	ErrProviderRequired  = errors.New("provider is required")
	ErrModelRequired     = errors.New("model is required")
	ErrTestNameRequired  = errors.New("test name is required")
	ErrTaskTypeRequired  = errors.New("task type is required")
	ErrInvalidStatus     = errors.New("invalid status")
	ErrNegativeTokens    = errors.New("token counts cannot be negative")
	ErrInvalidTokenDelta = errors.New("after_tokens cannot be less than before_tokens")
)

func ValidateTestRun(r *models.TestRun) error {
	if r.Provider == "" {
		return ErrProviderRequired
	}
	if r.Model == "" {
		return ErrModelRequired
	}
	if r.TestName == "" {
		return ErrTestNameRequired
	}
	if r.TaskType == "" {
		return ErrTaskTypeRequired
	}

	switch r.Status {
	case models.StatusSuccess, models.StatusError, models.StatusTimeout, models.StatusCancelled:
		// OK
	default:
		return fmt.Errorf("%w: %s", ErrInvalidStatus, r.Status)
	}

	if r.BeforeTokens < 0 || r.AfterTokens < 0 {
		return ErrNegativeTokens
	}

	if r.AfterTokens < r.BeforeTokens {
		return ErrInvalidTokenDelta
	}

	r.TokenDelta = r.AfterTokens - r.BeforeTokens
	return nil
}

func CalculateSummary(runs []models.TestRun) models.DashboardSummary {
	s := models.DashboardSummary{}
	s.TotalRuns = len(runs)
	if s.TotalRuns == 0 {
		return s
	}

	for _, r := range runs {
		switch r.Status {
		case models.StatusSuccess:
			s.SuccessCount++
		case models.StatusError:
			s.ErrorCount++
		case models.StatusTimeout:
			s.TimeoutCount++
		case models.StatusCancelled:
			s.CancelledCount++
		}

		s.TotalTokenDelta += r.TokenDelta
		if r.TokenDelta > s.HighestTokenRun {
			s.HighestTokenRun = r.TokenDelta
		}
	}

	s.SuccessRate = float64(s.SuccessCount) / float64(s.TotalRuns) * 100
	s.AvgTokenDelta = float64(s.TotalTokenDelta) / float64(s.TotalRuns)

	return s
}
