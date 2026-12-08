<div align="center">

# fun-cli

**Companion CLI for the [fun](https://github.com/chiyilab/fun) RPC framework**

Project Scaffolding · Client Codegen · Hot-Reload Dev Loop · Interactive API Docs

[![Go Version](https://img.shields.io/badge/Go-1.26%2B-00ADD8?style=flat-square&logo=go)](https://go.dev/)
[![Release](https://img.shields.io/github/v/release/chiyilab/fun-cli?style=flat-square)](https://github.com/chiyilab/fun-cli/releases)

**English** · [简体中文](README.zh.md)

[Installation](#installation) · [Commands](#commands-overview) · [How It Works](#how-it-works) · [Metadata JSON](#metadata-json)

</div>

---

Implemented purely with the Go standard library (zero external dependencies) and works out of the box with `go install`. Requires **zero changes to `fun` itself** and supports `fun v1.3.7+`.

> [!NOTE]
> - **Current Module**: `github.com/chiyilab/fun-cli` (since v1.6.0)
> - **Legacy Paths**: `github.com/chiyiyilab/fun-cli` (v1.4.5–v1.5.1) and `github.com/cyi-cc/fun-cli` (≤ v1.4.4) still resolve via GitHub redirects; use the current path for new setups.
> - **Target Framework**: Compatible with `github.com/chiyilab/fun` (v1.6.1+) as well as legacy module paths.

---

## Installation

```bash
go install github.com/chiyilab/fun-cli/cmd/fun@latest
```

Verify installation:

```bash
fun version
```

---

## Commands Overview

| Command | Purpose | Quick Example |
|---|---|---|
| `fun new` | Scaffold a ready-to-run `fun` project | `fun new myapp` |
| `fun gen` | Generate strongly-typed TypeScript / Go clients | `fun gen ts -o ./frontend/src/api` |
| `fun run` | Watch source files and hot-restart on changes | `fun run -p ./cmd/server` |
| `fun docs` | Launch an interactive local API docs & test console | `fun docs -upstream http://127.0.0.1:9000` |

---

## How It Works

How does `fun-cli` generate clients without modifying your project or connecting to a live database?

```mermaid
flowchart LR
    A["AST Scan<br/>Locate BindService / BindServiceForGen"] --> B["Temporary go test<br/>helper in target package"]
    B --> C["Invoke BindServiceForGen + GenCode<br/>Collect metadata & delete helper"]
    C --> D["Emit TS / Go clients<br/>or serve fun docs"]
```

1. **AST Static Scan**: Discovers every `BindService` and `BindServiceForGen` call across your module (supporting `&pkg.Svc{}`, same-package `&Svc{}`, and `for _, x := range []any{...}` loops). Multi-entrypoint projects are automatically merged and deduplicated.
2. **Zero-Intrusion Extraction**: Writes a temporary `go test` helper inside the target package—test files naturally have access to unexported/package-local types (even inside `package main`)—and deletes it immediately after execution.
3. **Byte-Identical Output**: Delegates directly to `fun`'s `BindServiceForGen + SetOutput + GenCode`, producing output identical to the built-in generator.

---

## Command Reference

### 1. `fun new` — Project Scaffolding

Creates a runnable `fun` skeleton (`go.mod`, `main.go`, `README.md`, `.gitignore`), runs `go mod tidy`, and is ready for `go run .`.

```bash
fun new myapp                              # create ./myapp (depends on fun v1.6.1)
fun new github.com/me/myapp                # full module path; directory uses the last segment
fun new myapp -local ../fun                # add replace directive pointing to local fun source
fun new myapp -port 9000                   # set sample server port (default 18080)
```

### 2. `fun gen` — Client Codegen

```bash
fun gen                                    # generate both Go + TypeScript → ./gen
fun gen ts                                 # TypeScript only
fun gen go                                 # Go only
fun gen ts -o ./frontend/src/api           # custom output directory
fun gen -p ./cmd/server                    # specify target main package (default .)
fun gen -from meta.json                    # render from metadata JSON (skips go test, CI-friendly)
```

| Flag | Default | Description |
|---|---|---|
| `-o` | `./gen` | Output root directory |
| `-p` | `.` | Target `main` package path |
| `-from` | — | Read from metadata JSON instead of scanning Go source |

### 3. `fun run` — Hot-Reload Dev Loop

Watches `.go`, `go.mod`, and `go.sum` for changes and automatically rebuilds and restarts your server:

```bash
fun run                                    # watch current directory
fun run -p ./cmd/server                    # specify entrypoint package
fun run -- -config dev.yaml                # pass flags through to the child process
```

> [!TIP]
> **Zero-Downtime Reloads**: `fun run` **builds the new binary before stopping the old process**. If compilation fails, the previous process stays alive so frontend work isn't interrupted. `Ctrl+C` cleanly terminates both the watcher and child process.

### 4. `fun docs` — Interactive API Docs

Compiles and starts your backend alongside a local API documentation & testing UI, reverse-proxying `/cell` so there are no CORS issues.

```bash
fun docs                                   # auto-start backend + docs UI (default 127.0.0.1:7788)
fun docs -addr 0.0.0.0:7788                # custom docs UI listen address
fun docs -upstream http://127.0.0.1:9000   # backend address (default http://127.0.0.1:8080)
fun docs -no-run                           # do not start backend (use an already-running server)
fun docs -from meta.json -no-run           # static metadata mode (no source watching)
```

**Key Capabilities:**

- **Live Reload**: Watches `.go` / `go.mod` / `go.sum`, re-extracts metadata, restarts the backend, and refreshes the UI (smartly deferred while editing descriptions).
- **Service Tree & Search**: Sidebar with service/method tree (`stream` badges) and `/` shortcut to focus search.
- **Typed Forms & Enums**: Generates structured DTO parameter tables (types, sample values, nullable indicators, nested objects, enum dropdowns) synced live with the JSON payload.
- **Editable Descriptions**: Edit method descriptions and field notes directly in the UI; saved automatically to `fun-docs-edits.json` (configurable via `-edits`).
- **State Injection**: Key-value `state` editor (persisted in `localStorage`) injected into every request for testing Guard-protected endpoints.
- **Streaming & Deep Links**: Syntax-highlighted JSON responses, live line-by-line NDJSON streaming output, and one-click shareable deep links (`#Service.Method?req=...`) that restore the full request.

| Flag | Default | Description |
|---|---|---|
| `-addr` | `127.0.0.1:7788` | Docs UI listen address |
| `-upstream` | `http://127.0.0.1:8080` | Backend upstream URL for `/cell` proxy |
| `-p` | `.` | Target `main` package path |
| `-no-run` | `false` | Skip auto-starting the backend process |
| `-from` | — | Load from a metadata JSON file |
| `-edits` | `fun-docs-edits.json` | File path for persisted method/field notes |

---

## Metadata JSON

Schema consumed by `fun gen -from` and `fun docs -from` (can also be reconstructed from generated TS output):

```json
{
  "services": [
    {
      "name": "userSvc",
      "methods": [
        {
          "name": "login",
          "dto": {
            "kind": "struct",
            "name": "loginDto",
            "fields": [
              { "name": "email", "type": { "kind": "string", "name": "string" } }
            ]
          },
          "returns": { "kind": "string", "name": "string" }
        }
      ]
    }
  ]
}
```

---

## Known Limitations

- `fun` ≤ v1.4.1 TS templates emit a duplicated type prefix `dto: dto:X` for methods that take a DTO and return a stream (fixed in `fun` v1.4.2). `fun-cli`'s docs parser handles both formats seamlessly; generated TS clients for older `fun` versions retain that framework template behavior.

---

## Development & Testing

```bash
go test ./... # runs codegen regression tests, metadata round-trip tests, and Node-gated TS client tests
```

---

## Community & Contact

- **Support QQ**: `1114639355`
- **QQ Group**: `605067997`
- **Email**: `1114639355@qq.com`
