---
name: conventional-commit
description: >-
  Generate Conventional Commit messages with a domain scope and a changelog body for this project,
  splitting by domain when needed, and always confirming with the user before committing.
  Trigger when the user asks to commit changes, write a commit message, or perform git commits.
---

# Conventional Commit Workflow

When asked to commit changes in this repository, follow this exact procedure.

## 1. Format

```text
<type>(<domain>): <short summary>

- <changelog bullet 1>
- <changelog bullet 2>
```

**Types** (pick the one that best matches the change):
* `feat` — new feature / domain module / endpoint / capability
* `fix` — bug fix
* `chore` — tooling, dependencies, config, scripts, non-production code
* `refactor` — code change that neither fixes a bug nor adds a feature
* `docs` — documentation only (including `.agents/**`, `AGENTS.md`, `docs/**`, `README.md`)
* `test` — adding or fixing unit/integration tests
* `perf` — performance or query optimization
* `style` — formatting, whitespace only, no behavior change
* `build` — build system, Go toolchain, Makefile, Dockerfile
* `ci` — CI/CD pipeline changes

**Domain** = the module or area affected:
- Modules in `internal/modules/`: `auth`, `user`, `rbac`, `product`, `reseller`, `order`, `cashflow`, `expense`, `payable`, `receivable`, `capital`, `supplier`, `report`, `dashboard`, `sync`.
- Core areas: `bootstrap`, `config`, `telemetry`, `middleware`, `pkg`, `migrations`, `scripts`, `agents`, `deps`.

**Summary**: imperative mood, lowercase, no trailing period (e.g. `feat(sync): add idempotent powersync upload endpoint`).

**Changelog body**: bullet list detailing specific changes made, one line per meaningful change.

## 2. One Domain Per Commit

Before drafting a commit message, inspect `git status` and `git diff`. If changes span **more than one domain**, **split into multiple commits** — one per domain — instead of bundling unrelated changes.
- Stage only the files relevant to each domain (`git add <specific files>`), never a blanket `git add .` across unrelated domains.

## 3. Always Confirm Before Committing

Never run `git commit` without asking first. For each proposed commit:

1. Show the exact commit message and list of staged files to the user.
2. Ask for explicit approval.
3. Only run `git commit` after explicit approval.

## 4. Standard Git Safety & Verification

- Always run `go test -race ./...` and `go build ./...` before proposing a code commit.
- Never commit secrets, `.env` files, or binary outputs (`bin/`, `*.exe`).
- Create new commits rather than `--amend`ing published ones.
