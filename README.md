# iconfigly-cli

Cross-platform Go CLI (`iconfigly` / alias `icfg`) for **iconfigly** — authenticate with a Personal Access Token, inspect service contexts, diff environments, request temporary OpenBao database credentials, and run child processes with zero-disk in-memory secret injection.

---

## Features

- **Zero-Disk Secret Injection (`iconfigly run`)**: Fetches the unified runtime bundle (`config_items`, bound resource metadata, and resolved OpenBao secrets) directly into memory and injects it into the child process `cmd.Env` without writing `.env` files to disk.
- **Live Heartbeats & Watch Mode**: Sends periodic heartbeats (`client_type = "CLI"`) with graceful `POST /api/v1/telemetry/deregister` on `SIGINT`/`SIGTERM`, and supports `--watch` auto-restart when `reload_required` is returned.
- **Strict Credential Storage**: Saves Personal Access Tokens (`icfg_pat_...`) to `~/.config/iconfigly/credentials.json` (respecting `XDG_CONFIG_HOME` and `ICONFIGLY_CONFIG_PATH`) with `0600` file permissions and refuses insecure permissions on Unix.
- **Environment Diffing & Pull**: Inspects environment-level configuration diffs (`config diff`) and streams runtime bundles to `stdout` (`config pull`).
- **Ephemeral DB Credentials**: Submits temporary access requests and launches interactive `psql` sessions with ephemeral OpenBao `PGPASSWORD` injected in memory (`access credentials --psql`).
- **Single Static Binary**: Built with Go `1.27.2`, `spf13/cobra`, and the standard library `net/http` client.

---

## Installation

### From Source

```bash
go install github.com/PathumSandeepa/iconfigly-cli/cmd/iconfigly@latest
```

### Build Locally

```bash
go build -trimpath -ldflags="-s -w" -o bin/iconfigly ./cmd/iconfigly
```

Prebuilt release binaries for `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, and `windows/amd64` are published via GitHub Releases on each `v*` tag.

---

## Global Flags & Environment Variables

| Flag | Env Var | Default | Description |
| :--- | :--- | :--- | :--- |
| `--api-url` | `ICONFIGLY_API_URL` | `http://localhost:8080` | iconfigly API base URL |
| `--project` | — | — | Project slug or UUID |
| `--env` | — | — | Environment slug (`dev`, `qa`, `uat`, `prod`) |
| `--output` | — | `table` | Output format (`table\|json`) |
| — | `ICONFIGLY_TOKEN` | — | Personal Access Token override (skips credentials file) |
| — | `ICONFIGLY_CONFIG_PATH` | `~/.config/iconfigly/credentials.json` | Custom credentials store path |

---

## Command Reference

### Authentication

```bash
# Verify PAT against GET /api/v1/auth/me and save with 0600 permissions
iconfigly login --url http://localhost:8080 --token icfg_pat_...

# Display current user, organization, teams, and auth method
iconfigly whoami --output table
```

### Service Context & Config Inspection

```bash
# Show owner team, bound resources, active config version, and access summary
iconfigly service context payment-service --project core-banking --env uat

# Print runtime bundle to stdout (never writes files to disk)
iconfigly config pull payment-service --project core-banking --env uat --format env
iconfigly config pull payment-service --project core-banking --env uat --format json --resolve-secrets

# Compare configuration keys across two environments
iconfigly config diff payment-service --project core-banking --from-env uat --to-env prod
```

### Zero-Disk Process Injection (`iconfigly run`)

```bash
# Inject configs, bound resource metadata, and resolved secrets in memory
iconfigly run --project core-banking --service payment-service --env uat -- npm start

# Restart automatically when a heartbeat reports reload_required
iconfigly run --project core-banking --service payment-service --env uat --watch -- npm start

# Supply a deterministic instance identifier
iconfigly run --project core-banking --service payment-service --env uat --instance-id dev-laptop-01 -- ./app
```

### Temporary Access & Ephemeral Database Leases

```bash
# Submit a time-boxed Temporary Access Request
iconfigly access request \
  --project core-banking \
  --env prod \
  --resource payments-db \
  --role VIEWER \
  --duration 60 \
  --reason "Investigate checkout timeout"

# Print ephemeral OpenBao credentials or launch interactive psql with PGPASSWORD in memory
iconfigly access credentials <request-id> --project core-banking
iconfigly access credentials <request-id> --project core-banking --psql
```

---

## Repository Structure

```text
cmd/iconfigly/main.go               # CLI entrypoint and exit-code propagation
internal/
├── client/                         # Typed HTTP client (ETag, RFC 9457 Problem Details)
├── cmd/                            # Cobra commands (login, whoami, service, config, run, access)
├── config/                         # 0600 credential store and env resolution
├── runner/                         # In-memory env injector & child process supervisor
└── ui/                             # ANSI table, diff, env, and JSON formatters
.github/workflows/release.yml       # Cross-platform binary build & GitHub Release workflow
```

---

## Testing

Run locally:

```bash
go test ./...
```

Or via Docker Compose from `iconfigly-infra`:

```bash
docker compose --profile tools run --rm cli-dev
```

---

## Related Repositories

- [iconfigly-infra](https://github.com/PathumSandeepa/iconfigly-infra) — Local Docker Compose stack & tool runners
- [iconfigly-api](https://github.com/PathumSandeepa/iconfigly-api) — Go modular monolith control-plane API
- [iconfigly-docs](https://github.com/PathumSandeepa/iconfigly-docs) — Documentation & engineering blueprints

---

## License

MIT License.
