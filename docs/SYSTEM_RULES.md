# System Rules

## Go Coding Rules
- Use standard library `net/http` for handlers.
- Error handling is mandatory; no ignored errors.
- Keep `main.go` in `cmd/server/` thin; logic goes in `internal/`.
- Use `pgx/v5` for all database interactions.

## Database Rules
- No manual schema changes. All changes must go through `migrations/`.
- Queries must be parameterized.
- Use `JSONB` for flexible data like security checklists.

## templ & HTMX Rules
- Define UI components in `*.templ` files.
- Use HTMX attributes (`hx-get`, `hx-post`, `hx-swap`) for interactivity.
- Keep JavaScript to a bare minimum or avoid it entirely.

## Security Rules
- Sanitize all user inputs.
- Never commit secrets or connection strings to git.
- Audit all third-party Go packages before inclusion.

## No-Overbuilding Rule
- Do not add features that aren't in the MVP or Roadmap.
- Do not switch the tech stack.
- Do not introduce a JS build chain (Vite/Webpack).
