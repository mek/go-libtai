# Contributing

## Workflow

1. Fork and create a branch from `trunk`.
2. Make changes. Run `make lib-test` and `make vet` — both must pass.
3. Update documentation in the same commit if behavior changes.
4. Open a pull request against `trunk`.

## Commit Messages

Short, imperative, lowercase. Example: `fix: handle attosecond carry in Add`.

## Pull Requests

- Describe what changed and why.
- List verification commands run and their outcomes.
- Link related issues with `Closes #<number>` when applicable.

## Reporting Security Issues

See `SECURITY.md`. Do not open public issues for vulnerabilities.
