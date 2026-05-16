# App Direction - OpenClaw Lab Dashboard

## Architecture Choice: Go + PostgreSQL + templ + HTMX

### Why this stack?
- **Go**: Fast, safe, and compiles to a single binary. It matches the high-performance requirements of the OpenClaw ecosystem.
- **PostgreSQL**: We are building a real application, not a prototype. PostgreSQL provides structured, durable persistence for test data and security logs.
- **templ**: Type-safe HTML components in Go. No more string-based templates or runtime errors in views.
- **HTMX**: Provides modern, reactive user experiences (SPAs feel) using server-driven HTML. It eliminates the need for complex JavaScript bundles.

### What this is NOT
- **Not a CLI**: While OpenClaw has a great CLI, this is a dedicated web UI for deep data analysis and review.
- **Not a Frontend Framework App**: There is no React, Next.js, or Vite. We avoid the "dependency hell" and complexity of modern JS build chains.
- **Not a JSON-based App**: We use a real database to ensure data integrity and query capability as the test logs grow.
