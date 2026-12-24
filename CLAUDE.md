# DockDeck

Web app for Docker: shows all containers with their status and health, starts, stops and
restarts them, and later analyzes CPU, RAM and logs. Personal project, one developer.

## Structure
- `Frontend/`: Vue 3, TypeScript 6, Vite 8
- `Backend/`: Go, MySQL, JWT (no implementation yet)
- Frontend and backend are separate projects, there is no package.json in the root.

Planned layout of the backend, create folders only when they are needed:
- `cmd/server/`: entry point, connects all parts
- `internal/api/`: routes, handlers, middleware
- `internal/auth/`: JWT and password hashing
- `internal/docker/`: the only place that talks to Docker
- `internal/store/`: the only place that contains SQL
- `migrations/`: SQL migrations

## Commands
Inside `Frontend/`:
- `npm install`
- `npm run dev` (port 5173)
- `npm run build` (includes the type check with `vue-tsc`)

Inside `Backend/` (only once `go.mod` exists):
- `go run ./cmd/server`
- `gofmt -w .` (fixes formatting)
- `go vet ./...`
- `go test ./...`
- `go build ./...`

## Language
- Code, file names, commits and README in English.
- Text shown in the app in German.
- Chat replies in German.

## Rules
- Only npm in the frontend, never pnpm or yarn.
- Use `github.com/moby/moby/client` for Docker, never the deprecated `github.com/docker/docker`.
- Docker is the source for the current container state. Never store the container list in MySQL,
  only users, metrics history and the audit log.
- Access to `docker.sock` is equivalent to root access. Every container route requires a valid JWT.
  Until the login exists, the backend listens on `127.0.0.1` only.
- Never build shell commands from user input, always use the Docker client.
- Store passwords only as a hash, never in plain text and never in logs.
- Never commit secrets, they belong in `.env`.

## Code
- Write code out step by step and in order, so that it is easy to follow.
- Prefer `for` loops over chained `map`/`filter`/`reduce` calls or nested one-liners.
- Prefer long, descriptive names over short ones, no abbreviations:
  `containerStatus` instead of `status`, `containerIndex` instead of `i`.
- No comments. Exception: a passage that really cannot be understood without an explanation.
  Then one short line at most.
- Keep code structured: one task per function, keep the existing folder structure and
  the existing style.

### Vue and TypeScript
- Variables and functions in camelCase, Vue components and types in PascalCase.
- Components always with `<script setup lang="ts">`.
- No `any`, TypeScript runs in strict mode.
- API calls only in `src/api/`, never directly in a component.

### Go
- Exported names in PascalCase, all others in camelCase, package names short and in lowercase.
- Established Go names such as `err` and `ctx` are allowed despite the rule on abbreviations.
- Always check errors and wrap them with context: `fmt.Errorf("start container: %w", err)`.
- No `panic` outside of `main`.
- Pass `context.Context` as the first parameter to everything that calls Docker or MySQL.
- Keep handlers thin: read the request, call `docker` or `store`, write JSON.

## SQL
- Tables and columns in snake_case, table names in the plural (`users`, `audit_logs`).
- ID columns include the table name: `user_id`, not `id`.
- Keywords in uppercase, each column and each part of the query on its own line.
- Write table names out, no short aliases such as `u` or `a`.
- No `SELECT *`, always list the columns.
- Primary keys and foreign keys as named constraints at the end of `CREATE TABLE`
  (`pk_audit_logs`, `fk_audit_logs_users`).
- Pass values only through placeholders (`?`), never through string concatenation.
- In Go code, put the query into its own variable first, then execute it.

```sql
SELECT
  audit_logs.audit_log_id,
  audit_logs.container_name,
  users.username
FROM audit_logs
INNER JOIN users
  ON users.user_id = audit_logs.user_id
WHERE audit_logs.action = ?
ORDER BY audit_logs.created_at DESC;
```

## Before every commit
There is no CI pipeline yet, so run these steps locally in every changed project:
- `Frontend/`: `npm ci`, `npm run build`
- `Backend/`: `gofmt -l .` (must print nothing), `go vet ./...`, `go test ./...`, `go build ./...`

Only commit once everything passes. If something fails, fix it and run all steps again.
Never bypass or disable checks.

## Git
- Only commit or push when explicitly told to.
- Branches: `feature/...`
- Commits and PR titles always follow this template (Conventional Commits), in English:

  `type(scope): short description (#issue-number)`

  | Type | Used for | Example |
  | :--- | :--- | :--- |
  | `feat` | new feature | `feat(backend): add container list route (#3)` |
  | `fix` | bug fixed | `fix(frontend): correct container status color (#21)` |
  | `docs` | documentation only | `docs(readme): add setup guide (#14)` |
  | `refactor` | code restructured, same behavior | `refactor(backend): extract docker client (#9)` |
  | `style` | formatting only | `style(frontend): format container table` |
  | `test` | tests | `test(backend): add login tests (#9)` |
  | `chore` | maintenance, packages, configuration | `chore(frontend): bump dependencies` |
  | `ci` | CI pipeline | `ci: add backend build step` |

- Type always in lowercase and only from this list, so `fix` instead of `bug` and `chore` instead of `core`.
- The scope is usually `frontend`, `backend` or `readme` and may be omitted if none fits.
- Keep the description short, in the imperative (`add`, not `added`), without a trailing period.
- Include the issue number if there is an issue. Never invent a number.
- A commit contains only one coherent change.

## Definition of done
All steps from "Before every commit" pass in the changed projects.