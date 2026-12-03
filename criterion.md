# Coding Merchant — Engineering Criterion & Architectural Contract

> **Program**: `Coding Merchant`  
> **Channel**: `Alpha` (`v20261203 - Alpha`)  
> **Internal Build**: `20261203`  
> **Status**: Single Source of Truth for All Iterations

---

## 1. Core Architectural Redlines (架构红线)

1. **Zero-CGO Pure Go Backend**
   - All backend code MUST be written in pure Go (`CGO_ENABLED=0`).
   - Any dependency requiring C toolchains (`gcc`, `clang`, `cgo`) is strictly prohibited.
   - SQLite MUST use the pure Go driver `modernc.org/sqlite`, storing data in `data/merchant.db`.

2. **Zero-Build Native Frontend (HCJ)**
   - The frontend (`web/`) MUST use pure native **HTML + CSS + JavaScript** only.
   - No Node.js bundlers (Webpack/Vite/Rollup), TypeScript compilers, or external runtime CDNs are allowed.
   - Styling MUST separate structural layout (`web/css/base.css`) from theme tokens and overrides (`resources/themes/<Theme>/theme.css`) via CSS Custom Properties.
   - All user-visible UI strings MUST support dynamic i18n via `resources/languages/<lang>.json`.

3. **Cross-Platform Parity (4 Targets)**
   - Official target matrix:
     - `windows/amd64`
     - `windows/arm64`
     - `linux/amd64`
     - `linux/arm64`
   - **NEVER** hardcode `/` or `\` when constructing filesystem paths in Go. Always use `path/filepath` (`filepath.Join`, `filepath.Clean`, `filepath.FromSlash`).
   - URL/API paths always use forward slashes (`path` package or explicit URL strings), never `filepath`.
   - Runtime MUST detect `runtime.GOOS` and `runtime.GOARCH` to resolve:
     - Executable suffix (`.exe` on Windows, empty on Linux).
     - Architecture-specific binary directory: `libraries/bin/<os>_<arch>`.

4. **Cloudreve-Style Startup & Self-Healing Bootstrap**
   - Default HTTP listen port: `7963`.
   - On startup, `internal/bootstrap` MUST automatically verify and create missing directories, default `configs/*.json`, default `resources/*`, and SQLite schema tables before starting HTTP listeners.
   - Terminal output MUST render a crisp ASCII Banner, platform/build metadata, and concise colored status logs, and MUST NOT block waiting for interactive keyboard input during server mode.

5. **Companion CLI (`cm-cli`)**
   - Provide a companion interactive CLI (`cmd/cli/main.go`, also invokable via main server `cli` subcommand).
   - Must allow reading/updating `configs/*.json`, inspecting/managing `resources/`, and querying/managing `data/merchant.db` whether the HTTP server is running or stopped.

6. **Sandboxed Algorithm Runner**
   - Code execution MUST run inside isolated temporary working directories under `data/sandbox/` with automatic cleanup.
   - Every execution MUST enforce strict timeout circuit breakers (`context.WithTimeout`), output byte caps, and step count limits (`max_steps`).
   - Tracer probes (`libraries/cpp/cm_tracer.h`, `libraries/go/cmtracer`) emit structured `__CM_TRACE__:{...}` JSON-line snapshots parsed by `internal/runner`.

---

## 2. Canonical Directory Contract

```text
Coding-Merchant/
├── criterion.md                  # Engineering Criterion (This Document)
├── .gitignore                    # Ignores build artifacts, data/*.db, sandbox, IDE files
├── .gitattributes                # Enforces LF line endings across platforms
├── build.sh                      # Cross-platform build script (Bash)
├── build.ps1                     # Cross-platform build script (PowerShell)
├── go.mod                        # Zero-CGO Go module definition
├── cmd/
│   ├── server/main.go            # Main server entry point
│   └── cli/main.go               # Companion CLI entry point
├── internal/
│   ├── bootstrap/                # Self-healing initialization
│   ├── config/                   # Config managers (main.json, languages.json, themes.json)
│   ├── database/                 # SQLite DAO layer (modernc.org/sqlite)
│   ├── loader/                   # Dynamic scanner for resources/
│   ├── runner/                   # Sandboxed execution & trace capture engine
│   └── webapi/                   # RESTful Web API & static asset routing
├── configs/                      # Runtime JSON configuration
├── data/                         # Runtime SQLite DB & ephemeral sandboxes (git-ignored)
├── libraries/                    # Architecture toolchains, tracer probes & web-vendor JS
├── resources/                    # Themes, languages, code packages, extensions, documents
└── web/                          # Native HCJ frontend
```

---

## 3. Configuration & Resource Contracts

### 3.1 `configs/main.json`
- `app`: `{ "name": "Coding Merchant", "channel": "Alpha", "build": "20261203" }`
- `server`: `{ "host": "0.0.0.0", "port": 7963 }`
- `runtime`: `{ "timeout_ms": 5000, "compile_timeout_ms": 10000, "max_steps": 2000, "max_output_bytes": 262144, "sandbox_dir": "data/sandbox" }`
- `defaults`: `{ "language": "zh_cn", "theme": "Pure", "package": "cpp_standard" }`

### 3.2 `configs/languages.json`
- Stores supported language codes (e.g. `["zh_cn", "zh_tw", "en_us"]`) and active default language.

### 3.3 `configs/themes.json`
- Stores registered theme names and active theme (default: `"Pure"`).

### 3.4 Trace Protocol (`__CM_TRACE__`)
Each line emitted by a tracer probe prefixed with `__CM_TRACE__:` contains a JSON object:
```json
{
  "step": 1,
  "type": "compare",
  "array": [5, 3, 8, 1],
  "active": [0, 1],
  "sorted": [],
  "pivot": -1,
  "vars": {"i": 0, "j": 0},
  "message": "Compare arr[0]=5 and arr[1]=3"
}
```
Supported `type` values: `init`, `compare`, `swap`, `set`, `mark`, `sorted`, `done`, `info`.

---

## 4. Git Engineering Norms

1. **Line Endings**: `.gitattributes` enforces `eol=lf` for all text/script files (`.sh`, `.go`, `.md`, `.json`, `.html`, `.css`, `.js`, etc.) to guarantee safe cross-platform execution.
2. **Ignored Artifacts**: Never commit compiled binaries (`dist/`, `*.exe`, `coding-merchant*`, `cm-cli*`), runtime SQLite files (`data/*.db`, `data/*.db-wal`, `data/*.db-shm`), or sandbox files (`data/sandbox/`).
3. **Commit Convention** (Conventional Commits):
   - `feat(scope): ...` — New feature or resource pack
   - `fix(scope): ...` — Bug fix
   - `arch(scope): ...` — Architectural or criterion update
   - `docs(scope): ...` — Documentation updates
   - `chore(scope): ...` — Build scripts, dependency maintenance
4. **Verification Gate**: Before every commit, run:
   - `CGO_ENABLED=0 go test ./...`
   - Cross-compile check across `windows/amd64`, `windows/arm64`, `linux/amd64`, `linux/arm64`.
