# Contributing to Mango Prep ⚡

First off, thank you for considering contributing to Mango Prep! It's people like you who make this platform a better tool for students everywhere.

## Development Workflow

1. Fork the repository and create your branch from `main`.
2. Ensure you have Docker and Docker Compose installed.
3. Install project dependencies:
   - Backend Go modules: `go mod download`
   - Frontend Node modules: `cd web && npm install`
4. Use `make dev` to spin up local containers with source directory mounts for real-time hot-reloading.
5. Make your modifications.
6. Verify your changes do not break existing configurations by running:
   ```bash
   make test
   make lint
   ```

## Pull Request Guidelines

- Follow typical Go and React/Vite style conventions.
- Keep commits granular and descriptive.
- Include unit tests for any new endpoints or utility services added.
- Update the documentation/README if you are changing interface behaviors or API routes.
