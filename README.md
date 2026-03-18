# tersemcp.com

Catalog website for terse MCP tools — a collection of token-efficient MCP servers and CLI tools built for AI-augmented development workflows.

## Features

- Browse MCP tools organized by category (Search & Replace, Web & Content, File System, Development, etc.)
- Individual tool pages with descriptions, usage examples, performance stats, and install commands
- Server-rendered HTML using Go's templ templating library
- Embedded static assets via `go:embed`
- Zero JavaScript — fast, lightweight, accessible

## Installation

Requires Go 1.25+ and [templ](https://templ.guide/).

```bash
# Generate templ files
templ generate

# Build
go build -o tersemcp .

# Run
./tersemcp
```

The server listens on port 8082 by default. Set the `PORT` environment variable to override.

## Usage

```bash
# Start the server
./tersemcp

# Visit in browser
open http://localhost:8082
```

The home page lists all tools grouped by category. Click any tool to see its detail page with examples, stats, and install instructions.

## License

MIT — see [LICENSE](LICENSE).
