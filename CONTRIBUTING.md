# Contributing

1. Open an issue for substantial design changes.
2. Keep changes focused and preserve the modular-monolith boundaries.
3. Add or update tests for behavior changes.
4. Run `gofmt -w core && go test -race ./... && go vet ./...`.
5. For the TypeScript SDK, run `cd packages/sdk && npm install && npm test`.
6. Update documentation when changing public contracts.

Use conventional commit messages (for example, `feat(core): add module dependency resolver`).
