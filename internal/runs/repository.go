package runs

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

func (r *Repository) Create(ctx context.Context, run *models.TestRun) error {
	query := `
		INSERT INTO test_runs (provider, model, test_name, task_type, before_tokens, after_tokens, token_delta, status, error_message, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at, updated_at
	`
	err := r.pool.QueryRow(ctx, query,
		run.Provider, run.Model, run.TestName, run.TaskType,
		run.BeforeTokens, run.AfterTokens, run.TokenDelta,
		run.Status, run.ErrorMessage, run.Notes,
	).Scan(&run.ID, &run.CreatedAt, &run.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to insert test run: %w", err)
	}
	return nil
}

func (r *Repository) List(ctx context.Context) ([]models.TestRun, error) {
	query := `
		SELECT id, provider, model, test_name, task_type, before_tokens, after_tokens, token_delta, status, error_message, notes, created_at, updated_at
		FROM test_runs
		ORDER BY created_at DESC
	`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query test runs: %w", err)
	}
	defer rows.Close()

	var runs []models.TestRun
	for rows.Next() {
		var run models.TestRun
		err := rows.Scan(
			&run.ID, &run.Provider, &run.Model, &run.TestName, &run.TaskType,
			&run.BeforeTokens, &run.AfterTokens, &run.TokenDelta,
			&run.Status, &run.ErrorMessage, &run.Notes,
			&run.CreatedAt, &run.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan test run: %w", err)
		}
		runs = append(runs, run)
	}

	return runs, nil
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM test_runs WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete test run: %w", err)
	}
	return nil
}
