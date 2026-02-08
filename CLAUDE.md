# CLAUDE.md - AI Assistant Guide for ag-cli

## Project Overview

**ag-cli** is a smart CLI command manager written in Go. It allows users to save, recall, search, and execute shell commands organized by tool groups (domains). Commands are persisted as JSON at `~/.ag/commands.json`.

Install: `go install github.com/agaonker/ag-cli/cmd/ag@latest`

## Repository Structure

```
ag-cli/
├── cmd/
│   └── ag/
│       └── main.go              # Entry point — calls commands.Execute()
├── internal/
│   └── commands/
│       ├── root.go              # Root cobra command, initializes ~/.ag directory
│       ├── storage.go           # CommandStore: JSON persistence layer
│       ├── add.go               # `ag add` — save a new command
│       ├── list.go              # `ag list` — list commands (optionally by group)
│       ├── search.go            # `ag search` — search across alias/command/description
│       ├── run.go               # `ag run` — execute a stored command
│       ├── remove.go            # `ag remove` — delete a command by alias
│       └── explain.go           # `ag explain` — show full command details
├── .gitignore
└── README.md
```

## Tech Stack

- **Language:** Go
- **CLI framework:** [Cobra](https://github.com/spf13/cobra) (`github.com/spf13/cobra`)
- **Storage:** JSON file (`~/.ag/commands.json`)
- **No external dependencies** beyond Cobra and the Go standard library

## Build & Run

```bash
# Build the binary
go build ./cmd/ag

# Install globally
go install github.com/agaonker/ag-cli/cmd/ag@latest

# Run directly
go run ./cmd/ag <subcommand>
```

There is no Makefile, no CI/CD pipeline, and no test infrastructure at this time.

## Architecture

### Entry Point

`cmd/ag/main.go` calls `commands.Execute()` which delegates to Cobra's root command.

### Command Registration Pattern

Each subcommand is defined in its own file under `internal/commands/`. Every file follows the same pattern:

1. Declare a package-level `*cobra.Command` variable (e.g., `addCmd`, `listCmd`)
2. Register it with `rootCmd` inside an `init()` function
3. Use `RunE` (not `Run`) for error propagation

### Storage Layer (`storage.go`)

- `Command` struct: `Alias`, `Command`, `Group`, `Description` (all strings, JSON-tagged)
- `CommandStore` manages a `[]Command` slice backed by `~/.ag/commands.json`
- `NewCommandStore()` loads from disk on creation; mutations call `save()` immediately
- Search uses prefix-based matching via a custom `contains()` function (checks if string starts with the substring)

### Command Execution (`run.go`)

- Commands are split by whitespace with `strings.Fields()`
- Executed via `os/exec.Command()` with stdin/stdout/stderr attached
- Does not support shell features like pipes or redirects within stored commands

## Coding Conventions

### File Organization
- `cmd/` for executable entry points, `internal/` for private packages
- One file per Cobra subcommand
- Storage/utility code in dedicated files (`storage.go`)

### Naming
- Go files: lowercase, single-word or snake_case (`storage.go`, `root.go`)
- Command aliases (user-facing): kebab-case (`k8s-pods`)
- Package names: lowercase, single word (`commands`)

### Error Handling
- All command handlers use `RunE` and return errors (never `os.Exit` in commands)
- Errors wrapped with `fmt.Errorf` providing context
- `root.go` init is the only place that calls `os.Exit(1)` directly

### Output Formatting
- Tabular output uses `text/tabwriter` with columns: `ALIAS`, `GROUP`, `DESCRIPTION` (and `COMMAND` for search)
- Success messages use `fmt.Printf` with the alias name

### Flags
- Flags use Cobra's `StringP` for short/long forms (e.g., `-g`/`--group`, `-d`/`--desc`)
- Flags are registered in each command's `init()` function

## Key Data Types

```go
type Command struct {
    Alias       string `json:"alias"`
    Command     string `json:"command"`
    Group       string `json:"group"`
    Description string `json:"description"`
}

type CommandStore struct {
    Commands []Command `json:"commands"`
    filePath string
}
```

## Important Notes for AI Assistants

- **No go.mod file exists.** The project references `github.com/agaonker/ag-cli` as its module path but may need `go mod init` run to generate the module file.
- **No tests exist.** If adding tests, follow Go conventions: `*_test.go` files alongside source, use `testing` package.
- **The `contains()` function in `storage.go` is a prefix match**, not a substring search. It checks if `s` starts with `substr`, which may not match user expectations of "search."
- **Command execution is whitespace-split only.** Shell features (pipes, redirects, globbing) in stored commands will not work as expected.
- The storage path `~/.ag/commands.json` is hardcoded. The `~/.ag/` directory is created in `root.go`'s `init()`.
