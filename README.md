# ag – Smart CLI Command Manager

A smart CLI tool to remember, explain, and execute commands across systems — organized by tool groups, and searchable.

## Installation

```bash
go install github.com/ashish/go-cli-meta/cmd/meta@latest
```

## Features

- Save and recall commands quickly
- Group commands by tool/domain
- Search and discover commands easily
- Provide explanations for commands
- Simple and persistent storage in JSON format

## Usage

### Add a new command
```bash
ag add <alias> "<command>" --group <group> --desc <description>
```

Example:
```bash
ag add k8s-pods "kubectl get pods -n default" --group k8s --desc "List pods in default namespace"
```

### Run a stored command
```bash
ag run <alias>
```

Example:
```bash
ag run k8s-pods
```

### List all commands
```bash
ag list [--group <group>]
```

Example:
```bash
ag list --group k8s
```

### Search for commands
```bash
ag search <term>
```

Example:
```bash
ag search pods
```

### Show command details
```bash
ag explain <alias>
```

Example:
```bash
ag explain k8s-pods
```

### Remove a command
```bash
ag remove <alias>
```

Example:
```bash
ag remove k8s-pods
```

## Data Storage

Commands are stored in `~/.ag/commands.json`. You can edit this file manually if needed.

## License

MIT 