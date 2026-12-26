# dwb-courses

## Summary

Course registration and admin CRM for DWB: public registration forms with Culqi payments, and an admin dashboard for forms, registrations and payments.

- **API:** Go + Fiber, SQLite (WAL), sqlc
- **Web:** SolidJS SPA + Bulma, built with Vite and Bun
- **Runtime:** Podman containers behind Caddy; Litestream can replicate the database to S3 (off in stage and prod)

## Development Run

Requires Podman, Make, a C toolchain (gcc; the SQLite driver uses CGO for the host-side `make build`, `make test` and `make migrate_up`) and [mise](https://mise.jdx.dev); `make tools` installs the pinned Go, Bun, sqlc, golangci-lint, the security scanners and uv from `mise.toml`, then Ansible.

```sh
cp env/example.env env/local.env   # fill in REGISTRATION_TOKEN_KEY and CULQI_RSA_PUBLIC_KEY (it says how)
make tools              # mise install, ansible
make deps               # go mod tidy, sqlc generate, bun i
make run                # starts the local stack
```

The API container applies the River and app migrations to `local/db_data/main.db` before every start, like the server does; `make migrate_up` does the same from your machine.

- App: https://web.localhost:3000
- Emails (Mailpit): https://mail.localhost:3000. Locally the API sends every email over SMTP to Mailpit, never to Zoho.
- Payments: a WireMock container (`local/culqi`) stands in for Culqi; the test cards are in [docs/local-payments.md](docs/local-payments.md).
- Logs (Dozzle): https://dozzle.localhost:3000

| Command | What it does |
|---|---|
| `make fix` | Regenerates the sqlc code and formats the Go and web code |
| `make check` | Exactly what CI runs: `make lint`, `make build`, `make test`, `make images` |
| `make lint` | sqlc vet, go vet, golangci-lint (lint and format check), biome, oxlint, the version and resource checks, the security scans (gitleaks, govulncheck, osv-scanner, actionlint, shellcheck, hadolint, ansible-lint) and the resource fixtures, without changing files |
| `make build` | Builds the API and the web app |
| `make images` | Builds both images and scans them with Trivy |
| `make test` | Go tests with the race detector, then the web tests (Vitest) |
| `make logs SERVICE=<name>`, `make clean`, `make help` | Tails a service's logs, stops the stack, lists every target |

## Deployments

Deploys run from your machine: images are built locally, copied over SSH and started with Ansible. `DEPLOY_ENV` is `stage` (default) or `prod`.

Needs `env/<env>.env` (from `env/example.env`) and `env/deploy.<env>.env` (from `env/deploy.example.env`); every deploy target first checks that their required keys are set. The images and the deploy output carry the version in `VERSION`.

```sh
make host_first                  # once per new server
make deploy                      # stage
make deploy DEPLOY_ENV=prod      # prod
make rollback                    # previous release (images, units, config); run again to undo
make db_restore                  # database from the replica (optional TIMESTAMP=...), needs Litestream on
```

Staff sessions live in the API's memory, so every API restart or deploy logs staff out.

## Configuration

| What | Where |
|---|---|
| App settings (hosts, CORS, timeouts, email provider, rate limits) | `config/<env>.yaml` (all keys in `config/example.yaml`) |
| App secrets (Zoho or SMTP, Culqi, registration token key) | `env/<env>.env` (`env/local.env`, `env/stage.env`, `env/prod.env`) |
| Server access, backups bucket, Dozzle login | `env/deploy.<env>.env` |
| Server sizing, monitor host, Litestream on/off | `infra/ansible/host_vars/<env>.yml` |
| Release version | `VERSION` (bump it to release) |

`email.provider` picks how emails are sent: `zoho` (stage, prod) or `smtp` (local Mailpit). Env vars override the YAML. Only the `env/*example.env` templates are in git, so keep the real files in a password manager. `CULQI_RSA_PUBLIC_KEY` is one line, with `\n` where the PEM has line breaks; the API decodes them and does not start with an invalid key. Locally any valid RSA public key works, and so do any values for the other Culqi keys.

The SPA loads Culqi's checkout and 3DS scripts from `culqi.checkout_url` and `culqi.threeds_url`, which the public payment config endpoint hands it. The server Caddyfile's Content-Security-Policy must allow those hosts, so change both together.

## Recovery

Litestream is off in stage and prod, so neither has database backups: a lost server or disk loses its data. The Litestream units, playbooks and settings stay ready. To turn it on for an environment:

1. Create the bucket and a token limited to it. Litestream does not create the bucket: without it the deploy still succeeds, but nothing is replicated and the heartbeat stays silent.
2. Set `litestream: true` in `infra/ansible/host_vars/<env>.yml`.
3. Uncomment and fill the `LITESTREAM_*` keys in `env/deploy.<env>.env` (see `env/deploy.example.env`).
4. `make deploy DEPLOY_ENV=<env>`.

Turning it off again (`litestream: false`, `make deploy`) removes its units, secrets and configuration but keeps its image; remove it as the deploy user with `podman rmi <litestream_image>` (from `infra/ansible/group_vars/all.yml`). `make db_restore` moves the replaced database to `~/app/data.<epoch>`, which holds personal data: the next `make db_restore` deletes copies older than 30 days, so delete it by hand (`rm -rf ~/app/data.<epoch>` as the deploy user) once the restored data is confirmed.

| Problem | What to do |
|---|---|
| Bad deploy | Rolls back by itself to the release that ran before (images, units, secrets, config) if any step fails; otherwise `make rollback`. After that automatic rollback, `make rollback` only restarts the same release: to go further back, deploy the older commit |
| Bad or deleted data | Only with Litestream on: `make db_restore TIMESTAMP=2026-10-18T09:00:00Z` (7 days of history) |
| Server lost | New server, update `DEPLOY_HOST`, `make host_first`, `make deploy`; only with Litestream on does the database restore from the replica |
| Check the backup | Only with Litestream on: `make db_verify` |

Each deploy that changes the images (a new commit, or the first build of the day, which adds the latest Alpine patches) keeps the units and `config.yaml` that ran before in `~/app/release/previous`, and `make rollback` swaps them along with the images (secrets stay as they are). A server whose last deploy used an older playbook has no such copy, so `make rollback` refuses until one deploy with this playbook has run.

**Rolling back to a release from before River**: `make rollback` puts back that release's own units (its migrate unit runs goose, not `-migrate`) and config, and gives Caddy's certificates back to the user its Caddy runs as, so the rollback itself needs nothing else. The old image does not keep `search_text`, so once the newer release runs again the staff search misses the people registered meanwhile and finds the edited ones by their old data (migration 0013 never runs again). List both with `SELECT id FROM submissions WHERE search_text = '' OR updated_at >= unixepoch('2026-10-18 09:00:00')`, using the UTC time of the rollback, and save each registrant's personal data once from the admin.

## Infra

```
cmd/                 API entry point
internal/            API packages (one per domain)
web/                 SolidJS SPA
config/              App config per environment (local, stage, prod)
infra/
  migrations/        goose migrations, embedded in the API binary
  queries/           sqlc queries
  Dockerfile         API image
  Dockerfile.web     Caddy image with the built SPA
  config/            Caddyfile and litestream.yml for the server
  scripts/           Checks run by make (version, resources with fixtures, deploy env)
  systemd/           Podman Quadlet units (api, caddy, dozzle, migrate, litestream, litestream-restore) and the dwb network
  ansible/           Playbooks: host setup, deploy, rollback, backups
local/               Local compose stack, Caddyfile and data
env/                 Secrets per environment (only the templates are in git)
docs/                Architecture and local payments
VERSION              The project's version
deploy.mk            Deployment make targets
```

See [the architecture diagram](docs/architecture.md). On the server, Caddy serves the SPA and proxies `/api/v1` to the API. The API uses `/data/main.db`. Where Litestream is on, it streams the database to an S3 bucket, and on start a missing database is restored from the replica. The API binary then applies the migrations (`-migrate /data/main.db`).
