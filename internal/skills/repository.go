package skills

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/username/openclaw-lab-dashboard/internal/models"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, review *models.SkillReview) error {
	query := `
		INSERT INTO skill_reviews (
			skill_name, source, purpose, risk_level, install_decision,
			has_remote_script, asks_for_secrets, broad_filesystem_access,
			suspicious_install_command, unknown_dependency, credential_access_risk, notes
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id, created_at, updated_at
	`
	err := r.pool.QueryRow(ctx, query,
		review.SkillName, review.Source, review.Purpose, review.RiskLevel, review.InstallDecision,
		review.HasRemoteScript, review.AsksForSecrets, review.BroadFilesystemAccess,
		review.SuspiciousInstallCommand, review.UnknownDependency, review.CredentialAccessRisk, review.Notes,
	).Scan(&review.ID, &review.CreatedAt, &review.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to insert skill review: %w", err)
	}
	return nil
}

func (r *Repository) List(ctx context.Context) ([]models.SkillReview, error) {
	query := `
		SELECT 
			id, skill_name, source, purpose, risk_level, install_decision,
			has_remote_script, asks_for_secrets, broad_filesystem_access,
			suspicious_install_command, unknown_dependency, credential_access_risk, notes,
			created_at, updated_at
		FROM skill_reviews
		ORDER BY created_at DESC
	`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query skill reviews: %w", err)
	}
	defer rows.Close()

	var reviews []models.SkillReview
	for rows.Next() {
		var rev models.SkillReview
		err := rows.Scan(
			&rev.ID, &rev.SkillName, &rev.Source, &rev.Purpose, &rev.RiskLevel, &rev.InstallDecision,
			&rev.HasRemoteScript, &rev.AsksForSecrets, &rev.BroadFilesystemAccess,
			&rev.SuspiciousInstallCommand, &rev.UnknownDependency, &rev.CredentialAccessRisk, &rev.Notes,
			&rev.CreatedAt, &rev.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan skill review: %w", err)
		}
		reviews = append(reviews, rev)
	}

	return reviews, nil
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM skill_reviews WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete skill review: %w", err)
	}
	return nil
}
