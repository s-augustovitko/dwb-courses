# Architecture

One server runs every container with Podman Quadlets. Cloudflare proxies the public hostnames, and
Caddy is the only service reachable from outside; the other containers publish at most on
`127.0.0.1`.

```mermaid
flowchart LR
    registrant([Registrant browser])
    staff([Staff browser])
    culqijs[Culqi Checkout JS and 3DS<br/>js.culqi.com, 3ds.culqi.com]

    subgraph cloudflare[Cloudflare]
        cfproxy[DNS and proxy<br/>APP_HOST, MONITOR_HOST]
    end

    subgraph server[Server: Podman Quadlets]
        caddy[Caddy<br/>TLS, SPA files, CSP]
        subgraph dwbnet[dwb network]
            api[API: Go + Fiber<br/>River jobs in process]
            dozzle[Dozzle<br/>container logs]
            litestream[Litestream<br/>optional]
        end
        migrate[[migrate<br/>oneshot]]
        restore[[litestream-restore<br/>oneshot]]
        db[(SQLite WAL<br/>/data/main.db)]
        socket[/Podman socket/]
    end

    culqiapi[Culqi API<br/>charges, webhooks]
    zoho[Zoho Mail API]
    s3[(S3 bucket)]
    healthchecks[healthchecks.io]

    registrant -- HTTPS --> cfproxy
    staff -- HTTPS --> cfproxy
    registrant -. card form, 3DS .-> culqijs
    culqijs -. card token .-> culqiapi
    cfproxy -- HTTPS, CF-Connecting-IP --> caddy

    caddy -- "/api/v1 → 127.0.0.1:3000" --> api
    caddy -- "MONITOR_HOST, IP allow list → 127.0.0.1:8080" --> dozzle

    api --> db
    api -- charges --> culqiapi
    culqiapi -- "POST /api/v1/public/webhooks/culqi" --> cfproxy
    api -- emails sent by jobs --> zoho

    dozzle --> socket

    restore -- restore if missing --> db
    restore --> migrate
    migrate -- apply migrations --> db
    migrate --> api
    litestream -- stream WAL --> s3
    litestream -. reads .-> db
    litestream -- heartbeat --> healthchecks
```

- **Cloudflare** proxies `APP_HOST` and `MONITOR_HOST`. Caddy trusts only Cloudflare's ranges and
  reads the client IP from `CF-Connecting-IP`.
- **Caddy** serves the SPA from `/srv` and proxies `/api/v1` to the API. `MONITOR_HOST` reaches
  Dozzle only from `MONITOR_ALLOW_IPS`.
- **API** owns the SQLite database. River runs the background jobs (emails, reminders, expired
  drafts) on that same database.
- **Startup order:** `litestream-restore` restores a missing database from the replica, `migrate`
  applies the migrations, then the API and Litestream start. With Litestream off, its
  units are not installed and `migrate` runs first.
- **Payments:** the browser gets a card token from Culqi's scripts and the API charges it. Culqi
  reports payment updates to the public webhook.

Locally (`make run`), Mailpit stands in for Zoho and a WireMock fake stands in for Culqi; see
[local payments](local-payments.md).
