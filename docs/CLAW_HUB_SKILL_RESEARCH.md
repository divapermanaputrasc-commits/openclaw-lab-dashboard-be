# ClawHub Skill Research

This document identifies candidate skills from ClawHub and the local registry that can improve the agentic development workflow for the OpenClaw Lab Dashboard project.

## Candidate Skills

| Skill Name | Registry Path / ID | Purpose | Install Command | Risk | Why Useful |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Security Review** | `security-review` | Performs world-class security assessments before installing external packages or integrations. | `openclaw skills install security-review` | Low | Essential for vetting third-party Go packages and HTMX/Tailwind dependencies. |
| **Documentation Writer** | `documentation-writer` | Generates clear, comprehensive READMEs, API docs, and user guides. | Already installed locally. | Low | Standardizes the documentation foundation as the app grows. |
| **Testing Patterns** | `testing-patterns` | Guidance for unit, integration, and E2E testing across frameworks. | Already installed locally. | Low | Ensures Go backend and HTMX interactions are properly tested. |
| **Memory Maintenance** | `memory-maintenance` | Intelligent memory management; reviews daily notes and updates `MEMORY.md`. | `openclaw skills install memory-maintenance` | Low | Keeps project-specific memory focused and prevents bloat in `app/docs/`. |
| **Workspace Janitor** | `workspace-janitor` | Maintenance and cleanup agent for repo organization and stale data. | `openclaw skills install workspace-janitor` | Medium | Automates filesystem hygiene and prevents "markdown sprawl". |
| **Code Quality Reviewer** | `code-quality-reviewer` | Analyzes code for bugs, security risks, and style suggestions. | `openclaw skills install code-quality-reviewer` | Low | Vital for maintaining high standards in Go and `templ` codebases. |

## Recommended Install Order

1. **Security Review**: Establish a safety baseline for vetting all subsequent additions.
2. **Code Quality Reviewer**: Ensure the Go foundation follows best practices from day one.
3. **Memory Maintenance**: Manage project memory early to prevent context dilution.

## Security Concerns

- **Supply Chain Risk**: Third-party skills may have malicious updates. Use `security-review` (or the local `security-auditor`) before every installation.
- **Over-Privilege**: Maintenance skills often require broad filesystem access. Restrict their execution to the `app/` directory when possible.
- **Data Leaks**: Research/monitoring skills might attempt to phone home. Monitor network calls.

## Skills Rejected

- **Vite/React Skills**: Rejected as they violate the project's core `SYSTEM_RULES.md` (No JS build chains).
- **Reddit Research**: Too specialized for social media; not relevant to Go/PostgreSQL development.
- **Quantitative Research**: Tailored for trading; out of scope for a dashboard/auditing tool.

## Top 3 Recommended Skills

1.  **Security Review (`security-review`)**: 
    *   **Why**: Critical for vetting Go packages and keeping the local environment safe from malicious scripts.
2.  **Code Quality Reviewer (`code-quality-reviewer`)**:
    *   **Why**: Provides automated feedback on Go concurrency patterns, error handling, and `templ` syntax.
3.  **Memory Maintenance (`memory-maintenance`)**:
    *   **Why**: Keeps the agent's long-term project memory (`app/docs/`) clean and focused on actual progress.

---
*Research conducted by Eli (OpenClaw Agent).*
