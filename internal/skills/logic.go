package skills

import (
	"errors"

	"github.com/username/openclaw-lab-dashboard/internal/models"
)

var (
	ErrSkillNameRequired      = errors.New("skill name is required")
	ErrSourceRequired         = errors.New("source is required")
	ErrInvalidRiskLevel       = errors.New("risk level must be low, medium, or high")
	ErrInvalidInstallDecision = errors.New("install decision must be install, reject, or needs_review")
	ErrCredentialRiskLow      = errors.New("risk level cannot be low if credential access risk is true")
	ErrRemoteScriptRisk       = errors.New("risk level should be medium or high if remote script is present")
	ErrSuspiciousCmdRisk      = errors.New("risk level should be high if suspicious install command is present")
)

func ValidateSkillReview(r *models.SkillReview) error {
	if r.SkillName == "" {
		return ErrSkillNameRequired
	}
	if r.Source == "" {
		return ErrSourceRequired
	}

	switch r.RiskLevel {
	case "low", "medium", "high":
		// OK
	default:
		return ErrInvalidRiskLevel
	}

	switch r.InstallDecision {
	case "install", "reject", "needs_review":
		// OK
	default:
		return ErrInvalidInstallDecision
	}

	if r.CredentialAccessRisk && r.RiskLevel == "low" {
		return ErrCredentialRiskLow
	}

	if r.HasRemoteScript && r.RiskLevel == "low" {
		return ErrRemoteScriptRisk
	}

	if r.SuspiciousInstallCommand && r.RiskLevel != "high" {
		return ErrSuspiciousCmdRisk
	}

	if (r.UnknownDependency || r.AsksForSecrets) && r.RiskLevel == "low" {
		return ErrInvalidRiskLevel // Should be medium or high
	}

	return nil
}

func CalculateSummary(reviews []models.SkillReview) models.SkillReviewSummary {
	s := models.SkillReviewSummary{}
	s.TotalReviews = len(reviews)
	if s.TotalReviews == 0 {
		return s
	}

	for _, r := range reviews {
		switch r.RiskLevel {
		case "low":
			s.LowRiskCount++
		case "medium":
			s.MediumRiskCount++
		case "high":
			s.HighRiskCount++
		}

		if r.InstallDecision == "reject" {
			s.RejectedCount++
		} else if r.InstallDecision == "needs_review" {
			s.NeedsReviewCount++
		}
	}

	return s
}
