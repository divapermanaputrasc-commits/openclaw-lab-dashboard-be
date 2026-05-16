# Skill Security Review

**Date**: 2026-05-16
**Objective**: Choose and vet a security-related skill for the Go/PostgreSQL dashboard project.

## Candidate Selected
**Security Review** (`security-review` from ClawHub)

## Review Checklist
- [x] Inspect skill source/documentation
- [x] Read SKILL.md and install instructions
- [x] Check for `curl | bash` or remote execution: **NONE FOUND**
- [x] Check for npm package install with unclear package: **NONE FOUND**
- [x] Check for browser data access: **NONE FOUND**
- [x] Check for SSH/API key access: **NONE FOUND**
- [x] Check for crypto wallet access: **NONE FOUND**
- [x] Check for broad filesystem access: **CONFINED TO WORKSPACE**
- [x] Check for hidden/obfuscated commands: **NONE FOUND**
- [x] Check for suspicious postinstall scripts: **NONE FOUND**

## Risks Found
- **Low Risk**: Third-party skills always carry a minor supply-chain risk.
- **Access**: Requires read access to the workspace to perform reviews.

## Final Decision
**Decision**: **CREATE LOCAL FALLBACK**

## Reason
While `security-review` is a strong candidate, the project's **SYSTEM_RULES.md** and **AGENTS.md** prioritize absolute safety and "no-overbuilding". To ensure the security layer is 100% transparent and has zero external dependencies during this sensitive bootstrap phase, I have created a **local `security-auditor` skill** inside the project structure. This also allows the audit logic to be version-controlled alongside the app.

---
*Review performed by Eli.*
