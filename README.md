# TGSearch

A terminal-first search workspace for Linux, built with Go and Bubble Tea v2.

## Current status

Stage 1 establishes the terminal interface only. Search providers, AI requests, authentication, persistence, and settings are not connected yet. The interface deliberately does not fabricate search results or claim credentials are configured.

## Requirements

- Go 1.26 or newer
- A terminal with Unicode support

## Build and run

```bash
go mod tidy
go run ./cmd/tgsearch
```

Build an executable:

```bash
go build -o tgsearch ./cmd/tgsearch
./tgsearch
```

## Controls

- Type: enter a query
- Tab / Right: next section
- Shift+Tab / Left: previous section
- Enter: submit (provider integration is not implemented yet)
- Esc / Ctrl+C: quit

## Development stages

1. Terminal interface and navigation
2. Search provider interfaces and real web search
3. Secure credential storage using Linux Secret Service
4. AI provider integration
5. SQLite search history and settings
6. Polish, packaging, and automated tests

## Security direction

Provider credentials must never be committed, written to SQLite, or printed in logs. Authentication will use the desktop Secret Service via a dedicated credential manager. See [AUTHENTICATION.md](docs/AUTHENTICATION.md).

## License

MIT. See [LICENSE](LICENSE).
