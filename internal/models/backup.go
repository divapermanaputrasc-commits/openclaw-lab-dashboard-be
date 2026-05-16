package models

type BackupData struct {
	TestRuns     []TestRun     `json:"test_runs"`
	SkillReviews []SkillReview `json:"skill_reviews"`
}
