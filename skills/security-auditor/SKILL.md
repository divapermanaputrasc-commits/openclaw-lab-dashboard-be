# Security Auditor Skill

This skill allows agents to perform comprehensive security audits of the repository, focused on safety, credentials, and environmental risks.

## Capabilities
- Audit repository safety and file permissions.
- Inspect `go.mod`, `package.json`, or requirements for dependency risks.
- Audit shell scripts or Go files for suspicious commands (e.g., `curl | bash`, base64 obfuscation).
- Identify secret exposure risks (scanning beyond basic patterns).
- Verify compliance with `app/docs/SYSTEM_RULES.md`.

## Security Procedures
1. **Source Inspection**: Before running any script or installing a package, read the code.
2. **Permission Check**: Identify if any file has unsafe world-writable permissions.
3. **Secret Scan**: Use `grep` to look for keys, tokens, and credentials in unexpected places.
4. **Logic Audit**: Look for obfuscated strings or suspicious `eval()` / `exec()` calls in Go or shell scripts.

## Reporting
All findings must be documented in `app/docs/SECURITY_AUDIT.md`. Reports must classify risks as LOW, MEDIUM, or HIGH.
