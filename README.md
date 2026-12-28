<div align="center">

# iconfigly-cli

**Zero-disk developer control-plane CLI (`iconfigly` / `icfg`) written in Go 1.27.**

[![Release](https://img.shields.io/badge/release-v1.0.2-A7F175?style=flat-square&labelColor=0e1318)](https://github.com/PathumSandeepa/iconfigly-cli/releases)
[![Go](https://img.shields.io/badge/Go-1.27.2-00ADD8?style=flat-square&logo=go&logoColor=white&labelColor=0e1318)](https://go.dev/)
[![Cobra](https://img.shields.io/badge/CLI-spf13%2Fcobra-white?style=flat-square&labelColor=0e1318)](https://github.com/spf13/cobra)
[![License: MIT](https://img.shields.io/badge/license-MIT-white?style=flat-square&labelColor=0e1318)](https://opensource.org/licenses/MIT)

[Live Docs](https://pathumsandeepa.github.io/iconfigly-docs/docs#cli-zero-disk-run) | [Backend API](https://github.com/PathumSandeepa/iconfigly-api) | [Releases](https://github.com/PathumSandeepa/iconfigly-cli/releases)

</div>

---

## What It Does

`iconfigly-cli` brings the **iconfigly** control plane into your terminal so developers do not have to copy `.env` files, manually look up resource connection details, or paste database passwords into local shells.

- **Runs local apps without `.env` files**: `iconfigly run` fetches your service's approved config items, bound resource metadata, and resolved OpenBao secrets from `iconfigly-api`, merges them into memory, and passes them directly to the child process environment.
- **Reports live instance status**: While your command runs, the CLI sends heartbeats to `iconfigly-api` so the console shows your running process as `IN_SYNC` or `DRIFTED`, and deregisters cleanly when you press `Ctrl+C`. With `--watch`, it restarts the child process when config changes require a reload.
- **Inspects and compares environments**: Shows a service's owner team, bound resources, and active config version (`service context`), prints bundles to stdout (`config pull`), and highlights differences between two environments (`config diff`).
- **Requests temporary database access**: Submits time-boxed access requests (`access request`), retrieves short-lived OpenBao database credentials (`access credentials`), and can launch `psql` with `PGPASSWORD` injected in memory (`--psql`).
- **Protects credentials locally**: Verifies Personal Access Tokens against `/api/v1/auth/me`, saves them with strict `0600` permissions on Unix, and refuses to load insecure credential files.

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
    CLI->>API: POST /api/v1/telemetry/heartbeat (every 30s +/- jitter)
    Dev->>CLI: Ctrl+C (SIGINT)
    CLI->>Child: Forward SIGINT & wait
    CLI->>API: POST /api/v1/telemetry/deregister
```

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
| `--project` | (none) | (none) | Project slug or UUID |
| `--env` | (none) | (none) | Environment slug (`dev`, `qa`, `uat`, `prod`) |
| `--output` | (none) | `table` | Output format (`table\|json`) |
| (none) | `ICONFIGLY_TOKEN` | (none) | PAT override (bypasses credentials file) |
| (none) | `ICONFIGLY_CONFIG_PATH` | `~/.config/iconfigly/credentials.json` | Custom credentials store path |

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
| [**iconfigly-cli**](https://github.com/PathumSandeepa/iconfigly-cli) | Cross-platform Go CLI (this repo) |
| [iconfigly-api](https://github.com/PathumSandeepa/iconfigly-api) | Go 1.27 modular monolith control-plane API |
| [iconfigly-web](https://github.com/PathumSandeepa/iconfigly-web) | Next.js 16 web console |
| [iconfigly-infra](https://github.com/PathumSandeepa/iconfigly-infra) | Docker Compose stack & tool runners |
| [iconfigly-docs](https://github.com/PathumSandeepa/iconfigly-docs) | Marketing site, docs & engineering blueprints |
| [iconfigly-sdk-js](https://github.com/PathumSandeepa/iconfigly-sdk-js) | Zero-dependency Node.js / TypeScript SDK (`@iconfigly/sdk`) |
| [iconfigly-sdk-go](https://github.com/PathumSandeepa/iconfigly-sdk-go) | Zero-dependency Go SDK (`atomic.Pointer` snapshots) |
| [iconfigly-sdk-ja](https://github.com/PathumSandeepa/iconfigly-sdk-ja) | Java 21 client & Spring Boot 3.4 Starter SDK |
| [iconfigly-operator](https://github.com/PathumSandeepa/iconfigly-operator) | Kubernetes Operator for `ServiceConfigBinding` CRDs |

---

## License

MIT License.
