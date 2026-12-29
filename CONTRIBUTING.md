# Contributing to go-url-shortener-microservice

Thank you for your interest in contributing to **go-url-shortener-microservice**! Every contribution—bug reports, documentation improvements, test coverage, and new features—is warmly welcomed.

## Getting Started

1. Fork the repository on GitHub and clone your fork locally:
   ```bash
   git clone https://github.com/<your-username>/go-url-shortener-microservice.git
   cd go-url-shortener-microservice
   ```
2. Ensure you have Go 1.24+ installed (`go version`).
3. Download dependencies and run the test suite to verify your setup:
   ```bash
   go mod download
   go test -race ./...
   ```

## Finding Something to Work On

- Browse [open issues](https://github.com/getSafiq/go-url-shortener-microservice/issues), especially those labeled `good first issue` and `help wanted`.
- For larger changes, open an issue first to discuss the design before investing significant effort.

## Branch & Commit Conventions

- Create a feature branch from `main`:
  ```bash
  git checkout -b feat/short-description
  ```
- Use [Conventional Commits](https://www.conventionalcommits.org/) for commit messages:
  - `feat:` a new feature
  - `fix:` a bug fix
  - `docs:` documentation updates
  - `test:` adding or improving tests
  - `refactor:` code restructuring without behavior changes
  - `chore:` build, CI, or tooling updates

## Code Quality & Testing

Before opening a pull request, please run:

```bash
gofmt -s -w .
go vet ./...
go test -race -v ./...
```

## Pull Request Process

1. Keep PRs focused and reasonably sized.
2. Add or update unit/integration tests for any behavior changes.
3. Update `README.md` or configuration docs when adding options or endpoints.
4. Ensure all GitHub Actions CI checks pass.

By contributing, you agree to abide by the [Code of Conduct](CODE_OF_CONDUCT.md) and license your contributions under the [MIT License](LICENSE).
