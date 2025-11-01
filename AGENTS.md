# Agent Instructions for secret repository

## Build Commands
- Build: `go build`
- Generate version: `go generate ./...`
- Release: `goreleaser release`

## Test Commands
No tests currently implemented.

## Code Style Guidelines
- **Imports**: Group standard library first, then third-party packages
- **Naming**: PascalCase for exported types/functions, camelCase for unexported
- **Error handling**: Use `fmt.Errorf` with `%w` verb for error wrapping
- **Types**: Use struct tags for configuration (e.g., `configspec:"project,desc=GCP Project ID"`)
- **Maps**: Use `maps` package for operations like `maps.Copy`, `maps.Equal`
- **Formatting**: Follow standard `gofmt` conventions
- **Comments**: Add method comments for exported functions only when necessary