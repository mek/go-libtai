# Agent Rules

This file defines how automated agents work in this repository.

## Scope

Applies to all files under this repository. The canonical authority for
governance is `SPEECHACT.md`. The canonical contribution process is
`CONTRIBUTING.md`.

## Build and Test

```
make lib-test   # go test -tags=unit ./lib/...
make vet        # go vet ./...
make fmt        # go fmt ./...
make all        # build all CLI tools into bin/
```

Run `make lib-test` and `make vet` before committing. Both must pass.

## Style

- Standard library only. No new dependencies without discussion.
- `gofmt` clean. No exceptions.
- Comments state what code does. Concise and direct.
- Error messages are lowercase, no trailing punctuation.
- Unit tests use the `unit` build tag.

## Documentation Freshness

Update documentation in the same commit as the change that affects it.
If a change does not affect documentation, say why in the commit message.

## Boundaries

- Do not modify files outside this repository.
- Do not push to `trunk` directly; use a branch and pull request.
- Do not weaken tests or pre-commit hooks.
- Do not commit secrets, tokens, or credentials.

## Felicity Gate

Before any state-mutating operation (write, commit, push), verify:

1. **Standing:** The action is within the authorized scope.
2. **Validity:** The change matches existing interfaces and conventions.
3. **Blast radius:** The working tree is clean or changes are isolated; a rollback path exists.
4. **Attestation:** Protected contracts and irreversible actions have explicit sign-off.

If any precondition fails, stop and report to the human principal.
