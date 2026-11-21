# Contributing

Kakapo is an open-source service for user management and role-based access control. It manages users, roles, and permissions so other applications can delegate identity and authorization.

## Setup

- Go 1.25
- `pre-commit install`
- `pre-commit install --hook-type commit-msg`
- `make check` formats the code, runs the linter, and runs the tests

## Changes

- Write code, identifiers, and docs in English
- Leave no comments in code
- Put tests in `tests/` at the repository root
- Keep domain code in `internal/<context>`, the HTTP edge in `internal/app`, and each external system in `internal/infra/<service>`
- Ask before adding a dependency or a new context

## Commits

Use [Conventional Commits](https://www.conventionalcommits.org/). Allowed types: `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `chore`, `ci`.

```
feat: add role assignment
```

## Pull requests

Open a pull request with a short summary and how you tested it. `make check` should pass.
