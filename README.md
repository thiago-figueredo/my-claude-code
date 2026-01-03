# My Claude Code

A CLI implementation for learning how to create AI agents. Inspired by Claude Code.

## Prerequisites

- Go 1.25.5 or higher
- Anthropic API key

## Setup

1. Clone the repository
2. Copy `.env.example` to `.env` and add your Anthropic API key:
   ```
   ANTHROPIC_API_KEY=your_api_key_here
   ```
3. Install dependencies:
   ```bash
   go mod tidy
   ```

## Building

```bash
go build -o cli ./cmd/cli
```

## Usage

```bash
./cli ask "What is the meaning of life?"
```

## Running Tests

Run all tests:
```bash
./scripts/test.sh
```

Or manually:
```bash
go test ./... -v
```

### Test Coverage

```bash
go test ./... -cover
```

## Project Structure

```
.
├── cmd/cli/            # CLI entry point
├── internal/
│   ├── anthropic/      # Anthropic client wrapper
│   ├── chat/           # Chat session management
│   ├── commands/       # CLI commands (ask)
│   ├── constants/      # Application constants
│   ├── tools/          # AI tools (grep, etc.)
│   └── utils/          # Utility functions
├── pkg/
│   └── logger/         # Logger interface
└── scripts/            # Build and test scripts
```

## Architecture

The project uses dependency injection to enable testing:

- `AskCommand` accepts an optional `LLMClient` and `EnvLoader` for testing
- `MessagesClient` interface wraps Anthropic SDK for mocking
- `Logger` interface allows capturing log output in tests

## License

MIT