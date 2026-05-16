package skills

import (
	"testing"

	"github.com/username/openclaw-lab-dashboard/internal/models"
)

func TestValidateSkillReview(t *testing.T) {
	tests := []struct {
		name    string
		rev     *models.SkillReview
		wantErr error
	}{
		{
			name: "Valid low risk",
			rev: &models.SkillReview{
				SkillName:       "Test Skill",
				Source:          "local",
				RiskLevel:       "low",
				InstallDecision: "install",
			},
			wantErr: nil,
		},
		{
			name: "Credential risk must not be low",
			rev: &models.SkillReview{
				SkillName:            "Test Skill",
				Source:               "local",
				RiskLevel:            "low",
				InstallDecision:      "install",
				CredentialAccessRisk: true,
			},
			wantErr: ErrCredentialRiskLow,
		},
		{
			name: "Remote script must be medium or high",
			rev: &models.SkillReview{
				SkillName:       "Test Skill",
				Source:          "local",
				RiskLevel:       "low",
				InstallDecision: "install",
				HasRemoteScript: true,
			},
			wantErr: ErrRemoteScriptRisk,
		},
		{
			name: "Suspicious cmd must be high",
			rev: &models.SkillReview{
				SkillName:                "Test Skill",
				Source:                   "local",
				RiskLevel:                "medium",
				InstallDecision:          "reject",
				SuspiciousInstallCommand: true,
			},
			wantErr: ErrSuspiciousCmdRisk,
		},
		{
			name: "Unknown dependency must not be low",
			rev: &models.SkillReview{
				SkillName:         "Test Skill",
				Source:            "local",
				RiskLevel:         "low",
				InstallDecision:   "install",
				UnknownDependency: true,
			},
			wantErr: ErrInvalidRiskLevel,
		},
		{
			name: "Asks for secrets must not be low",
			rev: &models.SkillReview{
				SkillName:       "Test Skill",
				Source:          "local",
				RiskLevel:       "low",
				InstallDecision: "install",
				AsksForSecrets:  true,
			},
			wantErr: ErrInvalidRiskLevel,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSkillReview(tt.rev)
			if err != tt.wantErr {
				t.Errorf("ValidateSkillReview() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCalculateSummary(t *testing.T) {
	revs := []models.SkillReview{
		{RiskLevel: "low", InstallDecision: "install"},
		{RiskLevel: "high", InstallDecision: "reject"},
		{RiskLevel: "medium", InstallDecision: "needs_review"},
	}

	s := CalculateSummary(revs)

	if s.TotalReviews != 3 {
		t.Errorf("expected 3 reviews, got %d", s.TotalReviews)
	}
	if s.LowRiskCount != 1 || s.MediumRiskCount != 1 || s.HighRiskCount != 1 {
		t.Errorf("risk counts mismatch: %+v", s)
	}
	if s.RejectedCount != 1 || s.NeedsReviewCount != 1 {
		t.Errorf("decision counts mismatch: %+v", s)
	}
}
