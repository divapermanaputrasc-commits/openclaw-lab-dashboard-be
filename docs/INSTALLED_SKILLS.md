# Installed Skills

This document tracks all third-party skills installed from ClawHub after a successful security review by the local `security-auditor`.

## Installed Skills

| Skill Name | Source | Purpose | Install Command | Verification | Risk Notes |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Documentation Writer** | `documentation-writer` (ClawHub) | Generates clear, comprehensive documentation (READMEs, API docs, user guides). | `openclaw skills install documentation-writer` | Success. Files present in `skills/documentation-writer/`. | Low. Purely template-based; no active code execution. |
| **Code Quality Reviewer** | `code-quality-reviewer` (ClawHub) | Analyzes code for bugs, security risks, complexity, and style. | `openclaw skills install code-quality-reviewer` | Success. Files present in `skills/code-quality-reviewer/`. | Low. Knowledge-based skill for providing feedback on source code. |

## Verification Details

### Documentation Writer
- **Audit Date**: 2026-05-16
- **Result**: PASS. Static Markdown content.
- **Usage**: Trigger with "documentation", "readme", or "api docs".

### Code Quality Reviewer
- **Audit Date**: 2026-05-16
- **Result**: PASS. Informational skill for code analysis.
- **Usage**: Trigger with "code review" or "code quality". Useful for vetting the Go backend logic.

---
*Verified by Eli using the security-auditor workflow.*
