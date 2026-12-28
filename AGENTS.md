# Instructions for AI assistants

This file is the source of truth for any AI assistant working in this repository. The
[README](README.md) covers running, configuring and deploying the service. Every rule below always
applies; when two rules seem to conflict, or a rule doesn't cover the case, ask.

## Main focus: simple, readable, maintainable

The code must be easy to read, easy to change, and as simple as possible (KISS). When two
solutions meet the requirements, pick the simpler one.

### Same patterns everywhere

One problem has one solution, in the frontend and in the backend. Before writing code, find how the
codebase already solves the same problem and do it the same way: same helpers, names, file layout
and order of steps. Never add a second way to do something. If the existing pattern doesn't fit,
ask; an approved new pattern replaces the old one everywhere in the same change.

### Keep it simple

- Write the simplest code that works today. No interface, generic, package, option or abstraction
  until the code or its tests need it now. The interfaces in front of external services (rule 6)
  are the deliberate exception.
- Names say what things are and do; a reader shouldn't need a comment to follow the code.
- Keep functions short and flat: return early instead of nesting, no clever one-liners, no
  indirection. At most four parameters (`ctx` counts); group values that belong together in a
  struct instead.
- No hidden control flow: no `init()` side effects, no package-level mutable state, no
  dependency-injection containers. Dependencies are passed explicitly and wired once in `cmd/`.
  Side effects (network, files, env vars) stay at the edges of the code.
- Files have one job and stay under about 300 lines, not counting tests and generated code. Split
  by responsibility, in the same package, when a file grows.
- Don't restate defaults: set an option, flag or header only to change a tool's default. The
  `exhaustruct` lint is the exception: write every struct field, or add
  `//exhaustruct:ignore // <reason>` (library defaults wanted, a large external struct).
- Comment only what the code can't say, in two lines at most. No commented-out code.
- Build only what was asked. No unrequested features or refactors outside the code you're
  changing; mention them to the developer instead.
- Fix the root cause, not the symptom: find why it fails and fix it there, with a test that fails
  for that reason. No special-case `if`, retry, sleep, longer timeout, default value or
  catch-and-ignore that hides the failure. If the real fix is out of scope, say so and ask.

## Non-negotiable rules

1. Never invent product requirements. If a business rule or requirement isn't defined or clear,
   ask.
2. Keep `README.md` and `AGENTS.md` consistent with the code and with each other; a change that
   makes them wrong updates them in the same change.
3. User-facing text (UI, emails, exports) is in Spanish. Code, comments and commit messages are in
   English.
4. Secrets come only from the environment (`env/<env>.env`, never committed; `env/example.env`
   lists them) and are never logged, put in config files, or sent to the SPA. Missing config or a
   missing secret stops the app at startup; no silent fallbacks. Never log passwords, tokens,
   session IDs, payment data, or personal data beyond the IDs, client IP and user agent needed to
   debug.
5. Every API route declares its access level in its package's `Router` with
   `auth.Guard(s, auth.Permission…, handler)`. A public route lives under `/public/` and has its
   own `api.RateLimiter`; outside `/public/`, only login, logout and the health checks are public.
6. Every external service sits behind a small interface in its package (`mail.Sender`,
   `payments.Gateway`) so it can be swapped and faked in tests. Only its adapter package
   (`internal/mail/zoho`, `internal/mail/smtp`, `internal/payments/culqi`) imports the client
   library; River is imported only by `internal/jobs`, and by `internal/migrate` to apply its migrations.
7. The backend is authoritative. Every user input (body, query, path params, headers, cookies) is
   validated strictly: required fields, length limits, formats, enums, trimmed single-line text;
   invalid input is rejected, never repaired. The SPA's Valibot schema and the Go request struct
   enforce the same rules and change in the same change. Text lengths count code points on both
   sides, as Go's `max=N` counts runes (`maxCodePoints` in the SPA, never `v.maxLength` on text).

## Workflow

1. **Understand.** Read the code and README sections the change touches. If anything is unclear,
   ask (rule 1).
2. **Find the pattern.** Reuse code that already does the same thing, or copy the closest example.
   Prefer, in order: project code, an installed library (`go.mod`, `web/package.json`), a new
   library (ask first), then custom code.
3. **Read the docs.** Before using any library, read its documentation for the pinned version
   (the package's docs, README or source in the module cache / `node_modules`), never memory.
4. **Test first** (see Testing), then write the least code that passes.
5. **Verify** (see After implementing).

## Backend (Go)

### Layout

- `cmd/` only wires dependencies together; the logic lives in `internal/`.
- Each domain package in `internal/` (`registration`, `forms`, `discount`, ...) has `<package>.go`
  with its `Router`, shared types, errors and constants, then one file per handler (`create.go`,
  `list.go`, `updateorder.go`) holding the handler, its request struct and its logic. Tests sit
  next to them (`create_test.go`).
- Every package's `Router` has the same signature; its dependencies come through `api.Server`.
- Code used by more than one domain package lives in a shared package (`internal/api`,
  `internal/validate`, `internal/mail`); look there before writing a helper.

### Handlers and errors

- A handler binds and validates its request with `c.Bind()` and `validate` tags, calls the logic,
  and answers with `api.Success`. Validation lives in the request struct, never later in the
  handler. Use the project tags from `validate.New` wherever they apply (`trimmed,singleline` on
  user text, `emailaddress` on emails). A limit read from config is a tag that `validate.New`
  registers from the config it receives, never a check in the handler.
- Return errors, never panic, and add context when passing one up:
  `fmt.Errorf("load order %s: %w", id, err)`. Module logic returns plain sentinel errors
  (`ErrNotFound`, `ErrDiscountExpired`, declared in `<package>.go`).
- Only the handler maps sentinels, with one small `switch` over `errors.Is` (even for one case) in a
  `<handler>Error(err) error` function next to it, returning `api.Error(api.ErrorType…, err)`; the
  default case returns `err` unchanged. A handler with no sentinels to map returns the error as
  is; checks the handler makes itself (binding, the session) return `api.Error` directly.
- API writes are JSON only: `api.RequireJSON` answers any other `Content-Type` with `BAD_REQUEST`.
  Only Culqi's webhook is exempt: it uses no session and Culqi chooses its `Content-Type`.
- A list in a query string is one repeated key per value (`?status=A&status=B`), bound to a slice.
- Database errors are wrapped, never mapped, including in `api.WithTx` and
  `api.CheckAffectedRows` (no row matched returns `sql.ErrNoRows`); `api.ErrorHandler` classifies
  them with `api.ErrorTypeFromSQL`.
- `api.ErrorHandler` answers every error with the envelope `{ success, message, data }`, where
  `message` is a stable `ErrorType`. Never return internal details. A new `ErrorType` gets its
  status in `ErrorType.Code` and its Spanish text in `errorMessageMapping`
  (`web/src/utils/api.ts`) in the same change.
- Fiber reuses a request's memory after the handler returns: copy any value read from the context
  (`strings.Clone`, or bind it into a struct) before keeping it. Never hand the request context to
  a goroutine or a job.

### Database

- SQLite (WAL) through `database/sql` and sqlc. Write queries in `infra/queries/` and schema
  changes as new goose migrations in `infra/migrations/` (next sequential number, never edit a
  merged one), then run `make fix`. Never edit `internal/database/`; sqlc generates it.
- A data backfill that needs Go code is a goose Go migration in `internal/migrate`
  (`0013_submission_search_text.go`), numbered in the same sequence and registered in
  `newGooseProvider`. It is frozen like a SQL migration, so it owns its raw SQL and any helper it
  needs (no sqlc queries, no domain packages).
- Run multi-step writes in `api.WithTx`. A write that also queues a job runs in `api.WithSQLTx`
  and queues it in that transaction through `api.Jobs` (implemented by `internal/jobs`), so both
  commit or neither does.
- IDs are UUIDv7 generated in Go. Money is integer cents. Booleans are `TRUE`/`FALSE` in SQL,
  never `1`/`0`.

### Background jobs (River)

- Background work runs as River jobs (`internal/jobs`), on the same SQLite database. Each job kind
  has its own file with its `Args` and `Worker`; recurring work is a River periodic job.
- Emails are always sent by a job, never inside a request, so a slow or failing provider never
  fails a request and failed sends are retried. The only exception is the new-user welcome email,
  which carries the password and must not be stored in the job table.
- Jobs are idempotent and safe to retry: a worker re-reads the state it needs and does nothing when
  the work is already done.
- Email jobs retry with exponential backoff from the `jobs` config (the workers' `NextRetry`). When
  the last attempt fails, the worker records it so the scans skip that record; a scan never queues
  work that is already waiting, running or retrying. Emails a user is waiting for (confirmations)
  get priority 1. Periodic jobs run once; their next run is the retry.
- Job args hold IDs, never secrets or personal data; errors that River stores or logs carry no
  emails or names.

### Config

- Settings live in `config/<env>.yaml`; `config/example.yaml` lists every key with its default.
  Every key is either required (startup fails without it) or has a default in `defaultConfig`.
  Durations are `time.Duration`.
- Every key can be overridden by an env var (its `envconfig` tag); only secrets are set that way.
- Make changeable values (limits, timeouts, retries, hosts) configurable instead of hard-coding
  them.

### Logging and time

- Log with `log/slog`, never `log` or `fmt.Print*`. Every log line carries the `service` group
  (name, env, version).
- Get timestamps from `api.Now` / `api.FromUnix` so times are always UTC; `time.Now` is only for
  measuring durations. In SQL the current time is `unixepoch()`, never a parameter; time windows
  reach queries as cutoffs computed with `api.Now`.

## Frontend (`web/`)

### Layout

- Each kind of code has one folder under `web/src/`, split by domain where the kind has domains
  (`components/<domain>/`): put a file where its kind already lives, and code several domains
  share in that kind's shared folder.

### Solid 2.0

This project uses `solid-js` 2.x with `@solidjs/web`. Components run once; nothing re-renders.
Before the first edit, read `web/node_modules/solid-js/CHEATSHEET.md` (especially "What changed
from 1.x") and `web/node_modules/solid-js/skills/solid-2.0/SKILL.md`. The installed cheatsheet
wins over memory and over this list. Docs: https://docs.solidjs.com/llms.txt (append `.md` to any
docs page for Markdown).

- Props are read, never destructured: read `props.name` inside JSX, a memo or an effect. Pass
  values, not accessors (`<Child count={count()} />`).
- Read reactive values only inside JSX, a memo or an effect, never at the top of a component body.
- `createEffect(compute, apply)` takes two functions. Prefer derived values (`createMemo`, writable
  derived signals) to effects that write state.
- Never write a signal or store from a memo, an effect's compute function or a component body.
  Write from event handlers, `onSettled` or actions.
- Stores are written through a draft setter: `setStore((s) => { s.user.name = "Ada"; })`. No path
  setters, no `produce`.
- Load data with async `createMemo` read under `<Loading>`; errors go to `<Errored>`. Pending
  writes use `action` and `createOptimistic`; `isPending()` reports an in-flight change.
- Writes made while an action runs are held until it settles. A write that must show right away
  (closing a modal) goes in `onFlush(() => ...)`.
- Use only the 2.0 APIs, names and import paths, never a 1.x one the cheatsheet's "What changed
  from 1.x" replaces (`Loading`, not `Suspense`).
- Give signals, memos and effects a `name` option when the diagnostics need to tell them apart.
- A bracketed diagnostic code such as `[REACTIVE_WRITE_IN_OWNED_SCOPE]` is a defect: look it up in
  `web/node_modules/solid-js/skills/reactivity-diagnostics/SKILL.md` and fix it, never silence it.

### Forms, API and design

- Every form uses Formisch (`@formisch/solid/v2`) with one Valibot schema per form, built from the
  shared inputs in `web/src/components/global/`. Each input spreads `field.props` and takes
  `value={field.input}`, `error={field.errors?.[0]}`, `edited={field.isEdited}` and
  `submitted={form.isSubmitted}`; it shows the error once the field is edited or the form submitted.
- Mutations are `action`s with optimistic writes, run through `runAction`
  (`web/src/utils/action.ts`), which shows the success or Spanish error toast.
- Call the API only through the helpers in `web/src/utils/api.ts`; its `errorMessageMapping` is
  the one place error types map to Spanish text. They signal app-wide conditions (an expired
  session) with a `window` event that a store listens to, never with module state.
- Everything follows Bulma's documented markup, customized through its variables. Keep custom CSS
  minimal, with class names that can't be confused with Bulma's. No `innerHTML`, and inline
  styles only for values computed at runtime (positions, CSS custom properties).
- Every screen meets WCAG 2.2 AA: semantic Bulma markup, every control has an accessible name,
  full keyboard use with visible focus, AA contrast, and errors announced with their field.
- Every screen works from phone to large desktop (phone, tablet, small and large desktop widths)
  with no horizontal scrolling or clipped content, using Bulma's responsive helpers.
- A modal's form lives in a child mounted by `<Show when={props.open}>` and is built with
  `createMemo(() => createForm(...))` from its props; when the source can be re-fetched while open,
  read it through a memo with an identity `equals` (`sameRegistration`).

## Testing (TDD)

- Work test-first: write a unit test for the behavior, see it fail for the expected reason, write
  the least code that passes, then refactor while it stays green. A bug fix starts with a test
  that reproduces it.
- Every unit covers its happy path, each error it returns, and every edge case its inputs allow:
  each limit and one past it, and every unusual value its type admits (e.g. empty or Unicode text).
- Test behavior, not implementation: assert the observable result (return value, error, response
  status and envelope, rendered output). A test that still passes when the code is wrong is not a
  test.
- Tests are table-driven: one table of named cases per behavior, run as subtests. No logic beyond
  the table loop and no clever helpers.
- Tests never touch the real world and each passes alone and in any order.

### Go tests

- Tests sit next to the code, in the external `<pkg>_test` package. To test an unexported function,
  expose it in that package's `export_test.go` (`var NewToken = newToken`). The `cmd` package's
  tests live in `package main`, which cannot be imported.
- Every test and subtest calls `t.Parallel()`, except steps that depend on each other (pay, then
  refund): they run in order inside one test. Name tests by behavior
  (`TestCreateRejectsExpiredDiscount`) and table cases by what they check (`"email too long"`).
- Failure messages show input, result and expectation:
  `t.Errorf("FormatCents(%d) = %q, want %q", in, got, want)`. Check errors with `errors.Is` or
  `errors.AsType`, never by message text.
- Standard library plus Fiber's `app.Test`; no assertion or mock libraries. Use `t.Context()`,
  `t.TempDir()`, `t.Cleanup` and `t.Helper()`. Code that needs the database runs against a real
  migrated SQLite file in `t.TempDir()`; external services use an `httptest.Server` or a small
  hand-written fake of their interface. No sleeps; use `testing/synctest` for time.
- Handler tests go through `apitest.New(t, <package>.Router)`, which mounts the routes with the
  production error handler and validator over a migrated database and a fake mailer
  (`app.Mail`), without the app's middlewares; options set the other fakes and config before the
  routes mount (`apitest.WithJobs`, `apitest.WithConfig`). `app.Login(t, role)` returns a
  session cookie and the user's ID; `app.Do` returns the status and envelope. Every case asserts
  the status and `message`; guarded routes also test no session (401) and the wrong role (403).
- Tests run with `-race`, so a fake shared by parallel tests guards its state with a mutex.

### Web tests

- Vitest with jsdom and Solid Testing Library; run with `cd web && bun run test`. Tests sit next to
  the code (`money.ts` in `money.test.ts`). Import `describe`, `it`, `expect` and `vi` from
  `vitest`; table cases use `it.each([{ name, input, want }])("$name", ...)`.
- Test components as a user sees them: find elements by role or label with their Spanish names
  (never CSS classes or test IDs), interact with `userEvent`, assert with the `jest-dom` matchers.
- Fake only the network (mock the API helper) and browser APIs jsdom lacks (layout, canvas), with
  a one-line reason; never mock Solid, Formisch, the router or the component under test. No
  snapshot tests and no `.only`.
- Each view has a scenario test that runs under `captureArtifact` from `web/src/test/diagnostics.ts`
  (structural checks only; the wall-clock ones are off) and ends with
  `expect(artifact).toHaveNoDiagnostics()`; allow a code only with a reason.

## Linting

- Lints are strict (`.golangci.yml`, `web/biome.json`, and `web/.oxlintrc.json` with
  eslint-plugin-solid's v2-strict rules). Change the code to satisfy a lint; ask the developer
  before changing a lint config.
- Silence a lint only when the code cannot be written another way and the developer approved
  that silencer before it was added; on that line only, with a reason:
  `//nolint:lll // struct tags cannot be wrapped`, `// biome-ignore lint/...: reason` or
  `// oxlint-disable-next-line solid/<rule> -- reason`.
- `make lint` also runs the security and infrastructure checks: gitleaks over the working tree
  (`.gitleaks-dir.toml`) and history (`.gitleaks.toml`), govulncheck, osv-scanner over `go.mod` and
  `web/bun.lock`, actionlint, shellcheck on the scripts, hadolint on the Dockerfiles, ansible-lint
  plus a syntax check on every playbook, and the resource checker with its fixtures. Fix a
  finding; an allowlist entry needs a reason and the developer's approval (`.github/trivyignore`,
  `osv-scanner.toml`, `.gitleaks.toml`, `.gitleaks-dir.toml`). `make images` (and every `make
  deploy`, which builds the images) fails on a HIGH or CRITICAL Trivy finding; `.github/trivyignore`
  accepts findings for the web image only.

## Infrastructure

- The local stack (`make run`) never reaches a real external service: each has a local stand-in
  (emails land in Mailpit).
- Images are built on the developer's machine and deployed with Ansible to Podman Quadlets. Only
  Caddy is reachable from outside; other containers publish at most on `127.0.0.1`. No container
  runs as root, and its user is always explicit and numeric: `USER` in every Dockerfile we build,
  and `user:`, `User=` or `--user` for a third-party image.
- Every long-running container gets its memory ceiling (`--memory`), an equal `--memory-swap` and
  a CPU weight (`--cpu-shares`, never a hard CPU limit) from `podman_args` in
  `infra/ansible/host_vars/<env>.yml`; a long-running Go container also gets `GOMEMLIMIT` at 70-80%
  of its ceiling (`gomemlimit` in the same file). A `Type=oneshot` unit sets `--memory` and an
  equal `--memory-swap` in the unit itself. Every `podman run` job in a playbook or `group_vars`
  carries both. `infra/scripts/check-resources.sh`, with `check-resources.test.sh`, checks it in
  `make lint`.
- Pin an exact version of every dependency and tool, wherever it is declared (no ranges, no
  `latest`; e.g. `caddy:2.11.9-alpine`), and only by version, never by hash (no `@sha256:…`
  digests, no commit SHAs for GitHub Actions; lockfiles keep the hashes their tools write). The
  server's apt packages are the exception: they stay unpinned so automatic security updates reach
  them. The images also run `apk upgrade --no-cache` on their pinned base for Alpine security
  patches, in a layer the `BUILD_DATE` build argument refreshes daily; `make images` scans the
  result.
- The project's version is written once, in `VERSION`: images, logs and deploys read it. Bump it to
  release; never hard-code it elsewhere (`make lint` checks it).

## After implementing

1. Run `make fix` and keep its changes, then `make check`, which runs exactly what CI runs.
2. For any change in behavior, run the stack (`make run`) and exercise it: the happy path, invalid
   and edge-case input, no session, the wrong permission, and the emails in Mailpit
   (https://mail.localhost:3000). In the browser, check phone, tablet, small and large desktop
   widths, keyboard-only use, and the loading, empty and error states. If a check can't be run,
   say which and why.
3. Review the diff: happy and failure paths, connected code, security, and the patterns above.
