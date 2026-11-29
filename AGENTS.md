# AI Instructions

This file is the source of truth for any AI assistant working in this repository.
Every rule below MUST always be followed.

## Main focus

The code must be very easy to read and as simple as possible.
The same coding patterns are used everywhere, so any part of the code reads like the rest.

## Writing code

- Follow the KISS principle (Keep It Stupid Simple): write the simplest code that works.
- Use the same coding patterns that already exist in the codebase.
- Do not add an interface, generic or new package unless the code or its tests need it now.
- Every file has one clear purpose and stays short: under 300 lines, not counting tests. When a
  file grows past that, split it by topic into another file of the same package.
- Do not create tight coupling between packages. `cmd/` only wires things together; the logic
  lives in `internal/`.
- Variable and function names must be self-descriptive.
- Only add a comment when the code cannot express something on its own.
  Every comment must be short and concise.

## Backend (Go)

- Write idiomatic Go for the version in `mise.toml`.
- Each domain package in `internal/` has one file per handler (`create.go`, `list.go`, ...);
  follow the same layout for new endpoints.
- Return errors instead of panicking. Handlers return `api.Error(...)`; elsewhere add context
  when passing an error up: `fmt.Errorf("zoho send email: %w", err)`.
- Database access goes through sqlc: write queries in `infra/queries/`, schema changes as new
  goose migrations in `infra/migrations/`, then run `sqlc generate`. Never edit
  `internal/database/`, it is generated.
- Run multi-step writes in `api.WithTx`.
- Log with zerolog, never `log` or `fmt.Print*`. Get timestamps from `api.Now` / `api.FromUnix`
  so times are always UTC; `time.Now` is only for measuring durations.
- Keep side effects (network, files, env vars) at the edges of the code.

## Frontend (`web/`)

- Everything must follow Bulma design.
- Use as little custom CSS as possible.
- If there is a form, using modular-forms (`@modular-forms/solid`) is paramount.
- Call the API through the helpers in `web/src/utils/` and keep shared types in
  `web/src/models/`.

## Linting

- Strict lints are configured in `.golangci.yml` (Go) and `web/biome.json` (web). Change the
  code to satisfy a lint. Only silence one when the code cannot be written another way, on that
  line only and with a reason: `//nolint:lll // struct tags cannot be wrapped`, or
  `// biome-ignore lint/...: reason`. Ask the developer before changing a lint config.

## Testing

- Every backend change comes with unit tests. Cover the happy path, edge cases and error
  scenarios.
- Tests live next to the code they test: `create.go` is tested in `create_test.go`.
- Prefer table-driven tests when several cases check the same behavior.
- Tests never touch the real world: use `t.TempDir()` for files and databases, and an
  `httptest.Server` instead of Culqi or Zoho.
- Test names describe the behavior they check, like `TestCreateRejectsExpiredDiscount`.
- The web app has no test runner yet; ask the developer before adding one.

## Before implementing

- Check if another part of the code already does the same thing. If it does, reuse it.
- Check the installed libraries before implementing something yourself
  (`go.mod` for the backend, `web/package.json` for the frontend).
- Never add a library without asking first, and never use one without reading its
  documentation.

## After implementing

- All of these must pass (`make tools` provides them through mise):

  ```sh
  make lint
  go test ./...
  go build ./...
  cd web && bun run build
  ```

- Run the app (`make run`) and check the change works, including edge cases.

## Never invent

- Never invent anything that was not explicitly asked for.
- If something is not clear or not specified, ask the developer.
