# Database Schema

## Table: `test_runs`
Tracks individual provider/model test results.

| Column | Type | Description |
| :--- | :--- | :--- |
| id | UUID | PK (uuid-ossp) |
| provider | TEXT | e.g., OpenRouter, Gemini |
| model | TEXT | e.g., owl-alpha |
| test_name | TEXT | Human-readable test ID |
| task_type | TEXT | e.g., code-gen, research |
| before_tokens | INTEGER | Token count before task |
| after_tokens | INTEGER | Token count after task |
| token_delta | INTEGER | Difference (after - before) |
| status | TEXT | success/error/timeout/cancelled |
| error_message | TEXT | Nullable |
| notes | TEXT | |
| created_at | TIMESTAMPTZ | |
| updated_at | TIMESTAMPTZ | |

## Table: `skill_reviews`
Tracks the audit trail for agent skills.

| Column | Type | Description |
| :--- | :--- | :--- |
| id | UUID | PK (uuid-ossp) |
| skill_name | TEXT | |
| source | TEXT | URL or local path |
| purpose | TEXT | |
| risk_level | TEXT | low/medium/high |
| install_decision | TEXT | install/reject/needs_review |
| has_remote_script | BOOLEAN | |
| asks_for_secrets | BOOLEAN | |
| broad_filesystem_access | BOOLEAN | |
| suspicious_install_command | BOOLEAN | |
| unknown_dependency | BOOLEAN | |
| credential_access_risk | BOOLEAN | |
| notes | TEXT | |
| created_at | TIMESTAMPTZ | |
| updated_at | TIMESTAMPTZ | |
