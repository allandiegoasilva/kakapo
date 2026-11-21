# Kakapo

Open-source service for user management and role-based access control. It manages users, roles, and permissions so other applications can delegate identity and authorization.

Go module `kakapo`. Process entrypoint in `cmd/kakapo`. Contributing basics live in `CONTRIBUTING.md`.

Read `.cursor/rules` before changing code. Those rules override generic framework habits.

## Layers

Application code lives in `internal`. Dependencies point toward the domain.

- `internal/<context>` — domain, the deepest layer. Entity, service, contract, event, and value object. Today: `user`, `project`, `shared`.
- `internal/app` — application, the outer layer. HTTP, routes, and edge orchestration.
- `internal/infra/<service>` — the only place that imports a library or external system. Example: `internal/infra/postgres`.
- `cmd/kakapo` — starts the process and injects infra into the domain.
- `tests/` — every test, at the repository root.

The domain does not import `app`, `infra`, drivers, or SDKs. Infra implements the contract declared by the domain. `app` does not open connections or talk to SDKs.

## Code

- Identifiers, files, and docs in English.
- No comments in code.
- Application errors go through `internal/shared`.
- Format with `gofumpt`. Lint with `golangci-lint`. Shortcuts live in the `Makefile`.
