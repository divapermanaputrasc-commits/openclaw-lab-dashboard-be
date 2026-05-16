CREATE TABLE IF NOT EXISTS skill_reviews (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    skill_name TEXT NOT NULL,
    source TEXT NOT NULL,
    purpose TEXT,
    risk_level TEXT NOT NULL CHECK (risk_level IN ('low', 'medium', 'high')),
    install_decision TEXT NOT NULL CHECK (install_decision IN ('install', 'reject', 'needs_review')),
    has_remote_script BOOLEAN NOT NULL DEFAULT FALSE,
    asks_for_secrets BOOLEAN NOT NULL DEFAULT FALSE,
    broad_filesystem_access BOOLEAN NOT NULL DEFAULT FALSE,
    suspicious_install_command BOOLEAN NOT NULL DEFAULT FALSE,
    unknown_dependency BOOLEAN NOT NULL DEFAULT FALSE,
    credential_access_risk BOOLEAN NOT NULL DEFAULT FALSE,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TRIGGER update_skill_reviews_updated_at
BEFORE UPDATE ON skill_reviews
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
