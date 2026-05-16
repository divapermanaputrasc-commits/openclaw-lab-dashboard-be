package runs

import (
	"testing"

	"github.com/username/openclaw-lab-dashboard/internal/models"
)

func TestValidateTestRun(t *testing.T) {
	tests := []struct {
		name    string
		run     *models.TestRun
		wantErr error
	}{
		{
			name: "Valid run",
			run: &models.TestRun{
				Provider:     "OpenRouter",
				Model:        "owl-alpha",
				TestName:     "Test 1",
				TaskType:     "coding",
				Status:       models.StatusSuccess,
				BeforeTokens: 100,
				AfterTokens:  200,
			},
			wantErr: nil,
		},
		{
			name: "Missing provider",
			run: &models.TestRun{
				Model:    "owl-alpha",
				TestName: "Test 1",
				TaskType: "coding",
				Status:   models.StatusSuccess,
			},
			wantErr: ErrProviderRequired,
		},
		{
			name: "Invalid token delta",
			run: &models.TestRun{
				Provider:     "OpenRouter",
				Model:        "owl-alpha",
				TestName:     "Test 1",
				TaskType:     "coding",
				Status:       models.StatusSuccess,
				BeforeTokens: 200,
				AfterTokens:  100,
			},
			wantErr: ErrInvalidTokenDelta,
		},
		{
			name: "Negative tokens",
			run: &models.TestRun{
				Provider:     "OpenRouter",
				Model:        "owl-alpha",
				TestName:     "Test 1",
				TaskType:     "coding",
				Status:       models.StatusSuccess,
				BeforeTokens: -1,
				AfterTokens:  100,
			},
			wantErr: ErrNegativeTokens,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateTestRun(tt.run)
			if err != tt.wantErr {
				t.Errorf("ValidateTestRun() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCalculateSummary(t *testing.T) {
	runs := []models.TestRun{
		{Status: models.StatusSuccess, TokenDelta: 100},
		{Status: models.StatusSuccess, TokenDelta: 200},
		{Status: models.StatusError, TokenDelta: 50},
		{Status: models.StatusTimeout, TokenDelta: 0},
	}

	summary := CalculateSummary(runs)

	if summary.TotalRuns != 4 {
		t.Errorf("expected 4 runs, got %d", summary.TotalRuns)
	}
	if summary.SuccessCount != 2 {
		t.Errorf("expected 2 successes, got %d", summary.SuccessCount)
	}
	if summary.SuccessRate != 50.0 {
		t.Errorf("expected 50%% success rate, got %f", summary.SuccessRate)
	}
	if summary.TotalTokenDelta != 350 {
		t.Errorf("expected 350 total delta, got %d", summary.TotalTokenDelta)
	}
}
