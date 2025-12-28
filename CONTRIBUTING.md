# Contributing to doppelgoner

Thank you for your interest in contributing to doppelgoner!

## Development Setup

### Prerequisites

- Go 1.25 or later
- golangci-lint (for linting)

### Building

```bash
# Clone the repository
git clone https://github.com/MostlyDumbIdeas/doppelgoner
cd doppelgoner

# Build
go build -o doppelgoner ./cmd/doppelgoner

# Run tests
go test -race ./...

# Run linter
golangci-lint run
```

If you use devenv, simply run `devenv shell` to get a development environment with all dependencies.

## Making Changes

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/my-feature`)
3. Make your changes
4. Run tests and linting
5. Commit your changes with a descriptive message
6. Push to your fork
7. Open a Pull Request

## Code Style

- Follow standard Go conventions
- Run `gofmt` before committing
- Avoid inline comments unless necessary for complex logic
- Keep functions focused and small
- Add tests for new functionality

## Commit Messages

Use conventional commit style:

- `feat:` new features
- `fix:` bug fixes
- `docs:` documentation changes
- `test:` test additions or changes
- `refactor:` code changes that neither fix bugs nor add features
- `ci:` CI/CD changes
- `deps:` dependency updates

Example: `feat: add support for excluding files by pattern`

## Testing

- All new features should include tests
- Run the full test suite before submitting: `go test -race ./...`
- Tests should pass on Linux, macOS, and Windows

## Architecture

- Package structure
- Core algorithm (progressive filtering)
- Platform-specific implementations
- Key design decisions

## Reporting Issues

When reporting bugs, please include:

- doppelgoner version (`doppelgoner --version`)
- Operating system and version
- Steps to reproduce
- Expected vs actual behavior

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
