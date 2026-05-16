# Security Auditor

A local-first security auditing skill for the OpenClaw Lab Dashboard.

## Overview
Security Auditor is a defensive skill designed to vet workspace contents and external additions. It operates on a "Read-Only by Default" principle for any files not owned by the audit process.

## Key Features
- **Script Vetting**: Analyzes `.sh`, `.go`, and `.js` files for dangerous patterns.
- **Dependency Audit**: Checks `go.mod` and manifest files for known risky packages.
- **Environment Check**: Verifies that no sensitive environment variables are leaked into logs or docs.

## Directory Structure
- `SKILL.md`: Skill definition and audit procedures.
- `example_input.md`: Template for requesting a security audit.
- `README.md`: Skill overview.
