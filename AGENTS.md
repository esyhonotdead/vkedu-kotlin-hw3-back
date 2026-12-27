# Repository Guidelines

## Project structure

The repository contains a single Go module, `vasko.vkedu.hw3.back`. The root `go.mod` declares Go 1.27.4. The server entry point is in `cmd/server/`. HTTP handlers live in `internal/httpapi/`, and endpoint tests live in `tests/httpapi/`. Route models and filters live in `internal/routes/`, the embedded demo catalog in `data/`, and MongoDB access code in `internal/mongostore/`. Use the module path as the prefix when importing another package from this repository.

## Build, test, and local development

Run these commands from the repository root.

- `go build ./...` compiles every package.
- `go test ./...` runs all package tests. Add `-cover` before `./...` to report statement coverage.
- `go vet ./...` checks packages for common coding mistakes.
- `go fmt ./...` formats all packages before review.

Run `go run ./cmd/server` to start the API locally on port 8080.

## Coding style and tests

Use standard Go formatting with tabs for indentation. Choose short, lowercase package names and use `MixedCaps` for multiword identifiers. Capitalize the first letter of exported names.

Use Go's `testing` package and `_test.go` filenames. Exercise HTTP endpoints through the public router with `httptest`. The repository has no configured coverage threshold.

## Commits and pull requests

Use Gitflow for branching. Create `feature/*` branches from `develop` and open feature pull requests into `develop`. Cut `release/*` branches from `develop` and `hotfix/*` branches from the production branch. Merge releases and hotfixes into both the production branch and `develop`.

Both existing commits use the subject `Initial commit`. For new changes, use a short, descriptive subject such as `Add request parser`. In a pull request, explain the behavior change and list the verification commands you ran. Link a related issue when applicable.
