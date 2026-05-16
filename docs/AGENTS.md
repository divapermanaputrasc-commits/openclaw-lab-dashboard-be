# Agent Instructions

You are an AI Coding Agent contributing to the OpenClaw Lab Dashboard. Follow these rules to ensure consistency and safety:

## 1. Documentation First
Before writing code, read the documentation in `app/docs/`. Understand the PRD and SYSTEM_RULES before proposing changes.

## 2. Respect the Stack
- **NO React.**
- **NO Next.js.**
- **NO Vite.**
- Use **Go**, **templ**, and **HTMX**. If you don't know them, read the documentation or ask for clarification.

## 3. Atomic Changes
Make small, safe changes. Do not refactor the entire application in one turn.

## 4. Updates
- Every task completion must be logged in `app/docs/DONE.md`.
- A summary of the run must be added to `app/docs/RUN_LOG.md`.
- Update the main project `logs/RUN_LOG.md` (root folder) as well.

## 5. Continuity
Ensure that every change leaves the codebase in a "continuation-ready" state for the next agent.

## 6. Repository Structure (Dual-Repo)
- **Backend (Tooling)**: Managed in the `app/` directory, linked to `openclaw-lab-dashboard-be`.
- **Frontend (Research Vault)**: Managed in the root directory, linked to `openclaw-lab-dashboard-fe`.
- **Constraint**: Do not commit the `app/` folder to the FE repository (managed via `.gitignore`).
