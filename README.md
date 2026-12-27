<div align="center">

# iconfigly-cli

**Zero-disk developer control-plane CLI (`iconfigly` / `icfg`) written in Go 1.27.**

[![Release](https://img.shields.io/badge/release-v1.0.1-A7F175?style=flat-square&labelColor=0e1318)](https://github.com/PathumSandeepa/iconfigly-cli/releases)
[![Go](https://img.shields.io/badge/Go-1.27.2-00ADD8?style=flat-square&logo=go&logoColor=white&labelColor=0e1318)](https://go.dev/)
[![Cobra](https://img.shields.io/badge/CLI-spf13%2Fcobra-white?style=flat-square&labelColor=0e1318)](https://github.com/spf13/cobra)
[![License: MIT](https://img.shields.io/badge/license-MIT-white?style=flat-square&labelColor=0e1318)](https://opensource.org/licenses/MIT)

[Live Docs](https://pathumsandeepa.github.io/iconfigly-docs/docs#cli-zero-disk-run) &middot; [Backend API](https://github.com/PathumSandeepa/iconfigly-api) &middot; [Releases](https://github.com/PathumSandeepa/iconfigly-cli/releases)

</div>

---

## Overview

`iconfigly-cli` brings the **iconfigly** control plane to your terminal. Authenticate with a Personal Access Token, inspect service contexts, diff environments, request ephemeral OpenBao PostgreSQL credentials, and execute applications via `iconfigly run` — injecting configs, resource metadata, and resolved secrets **strictly into child process memory** with zero `.env` files written to disk.

```mermaid
sequenceDiagram
    actor Dev as Developer
    participant CLI as iconfigly run
    participant API as iconfigly-api
    participant Child as Child Process

    Dev->>CLI: iconfigly run --project core-banking --service payment-service --env uat -- npm start
    CLI->>API: GET /api/v1/runtime/bundle?resolve_secrets=true
    API-->>CLI: 200 OK (configs + resources + secrets + ETag)
    CLI->>Child: Spawn os/exec with in-memory Env (no .env file)
    CLI->>API: POST /api/v1/telemetry/heartbeat (every 30s ± jitter)
    Dev->>CLI: Ctrl+C (SIGINT)
    CLI->>Child: Forward SIGINT & wait
    CLI->>API: POST /api/v1/telemetry/deregister
```

---

## Key Features

- **Zero-Disk Secret Injection (`iconfigly run`)**: Merges `config_items`, bound resource metadata, and resolved OpenBao secrets into `cmd.Env` without touching disk.
- **Watch Mode & Heartbeats**: Reports `CLI` heartbeats, forwards `SIGINT`/`SIGTERM`, gracefully deregisters on exit, and auto-restarts on `reload_required` with `--watch`.
- **Hardened Credential Storage**: Stores PATs in `~/.config/iconfigly/credentials.json` (`XDG_CONFIG_HOME` / `ICONFIGLY_CONFIG_PATH` supported) with strict `0600` permission enforcement on Unix.
- **Environment Diff & Pull**: Color-coded `config diff` across environments and stdout-only `config pull` (`env` or `json` format).
- **Ephemeral Database Leases**: Submit temporary access requests and open interactive `psql` sessions with `PGPASSWORD` injected in memory (`access credentials --psql`).
- **Single Static Binary**: Zero runtime dependencies outside Go `1.27.2` and `spf13/cobra`.

---

## Installation

```bash
# Install via Go
go install github.com/PathumSandeepa/iconfigly-cli/cmd/iconfigly@latest

# Or build locally
go build -trimpath -ldflags="-s -w" -o bin/iconfigly ./cmd/iconfigly
```

Prebuilt binaries for `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, and `windows/amd64` are attached to each [GitHub Release](https://github.com/PathumSandeepa/iconfigly-cli/releases).

---

## Global Flags & Environment Variables

| Flag | Env Var | Default | Description |
| :--- | :--- | :--- | :--- |
| `--api-url` | `ICONFIGLY_API_URL` | `http://localhost:8080` | iconfigly API base URL |
| `--project` | — | — | Project slug or UUID |
| `--env` | — | — | Environment slug (`dev`, `qa`, `uat`, `prod`) |
| `--output` | — | `table` | Output format (`table\|json`) |
| — | `ICONFIGLY_TOKEN` | — | PAT override (bypasses credentials file) |
| — | `ICONFIGLY_CONFIG_PATH` | `~/.config/iconfigly/credentials.json` | Custom credentials store path |

---

## Command Reference

| Command | Example | Description |
| :--- | :--- | :--- |
| `login` | `iconfigly login --url http://localhost:8080 --token icfg_pat_...` | Verify PAT and save with `0600` permissions |
| `whoami` | `iconfigly whoami --output table` | Show authenticated user, org, teams, and auth method |
| `service context` | `iconfigly service context payment-service --project core-banking --env uat` | Show owner team, bound resources, and active config version |
| `config pull` | `iconfigly config pull payment-service --project core-banking --env uat --format env` | Print runtime bundle to `stdout` (`--resolve-secrets` optional) |
| `config diff` | `iconfigly config diff payment-service --project core-banking --from-env uat --to-env prod` | Compare configuration keys across environments |
| `run` | `iconfigly run --project core-banking --service payment-service --env uat --watch -- npm start` | Inject bundle in memory, heartbeat, forward signals |
| `access request` | `iconfigly access request --project core-banking --env prod --resource payments-db --role VIEWER --duration 60 --reason "Debug timeout"` | Request time-boxed temporary access |
| `access credentials` | `iconfigly access credentials <req-id> --project core-banking --psql` | Fetch ephemeral OpenBao creds or open `psql` |

---

## Testing & Development

```bash
go test ./...
```

Via Docker Compose (from `iconfigly-infra`):

```bash
docker compose --profile tools run --rm cli-dev
```

---

## Repository Structure

```text
cmd/iconfigly/main.go         # Entrypoint & exit code mapping
internal/
├── client/                   # Typed HTTP client (ETag & RFC 9457 errors)
├── cmd/                      # Cobra commands (login, whoami, service, config, run, access)
├── config/                   # 0600 credential store & auth resolution
├── runner/                   # In-memory env injector & child process supervisor
└── ui/                       # ANSI table, diff, env, and JSON formatters
.github/workflows/release.yml # Cross-platform binary build & release workflow
```

---

## Ecosystem

| Repository | Role |
| :--- | :--- |
| [**iconfigly-cli**](https://github.com/PathumSandeepa/iconfigly-cli) | Cross-platform Go CLI *(this repo)* |
| [iconfigly-api](https://github.com/PathumSandeepa/iconfigly-api) | Go 1.27 modular monolith control-plane API |
| [iconfigly-web](https://github.com/PathumSandeepa/iconfigly-web) | Next.js 16 web console |
| [iconfigly-infra](https://github.com/PathumSandeepa/iconfigly-infra) | Docker Compose stack & tool runners |
| [iconfigly-docs](https://github.com/PathumSandeepa/iconfigly-docs) | Marketing site, docs & 9-phase blueprints |
| [iconfigly-sdk-js](https://github.com/PathumSandeepa/iconfigly-sdk-js) | Node.js / TypeScript SDK (`@iconfigly/sdk`) |
| [iconfigly-sdk-go](https://github.com/PathumSandeepa/iconfigly-sdk-go) | Zero-dependency Go SDK |
| [iconfigly-sdk-ja](https://github.com/PathumSandeepa/iconfigly-sdk-ja) | Java 21 & Spring Boot 3.4 Starter SDK |
| [iconfigly-operator](https://github.com/PathumSandeepa/iconfigly-operator) | Kubernetes Operator (Phase 5) |

---

## License

MIT License.
