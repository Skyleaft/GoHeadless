---
name: pr-flow
description: >-
  Use this skill when the user asks to create a PR, push changes, open a pull
  request, or finish a task with the repository's branch-commit-push-PR workflow.
---

# PR Flow

Standard pull request workflow for GoHeadless: branch from `main`, verify
changes, commit cleanly, push, open a GitHub PR with `gh`, and return to `main`.

## Steps

1. **Inspect repository state**
   Check the current branch, modified/untracked files, and open/recent PRs:
   ```sh
   git status -s
   git branch --show-current
   gh pr list --state all --limit 5
   ```
   - Watch for stray or generated files (e.g., root `.svelte-kit/`, `*.exe`,
     `tmp/`, `uploads/`) and remove or exclude them before staging.
   - If already on an open feature branch with an existing PR that the user
     wants updated, commit and push to that branch instead of opening a new PR.

2. **Verify affected builds (skip if docs-only)**
   - If Go files changed:
     ```sh
     go build -o NUL cmd/api/main.go
     ```
   - If `Panel/` files changed:
     ```sh
     bun run --cwd Panel build
     ```
   - Fix any build errors before continuing.

3. **Create a feature branch** (when starting from `main`)
   Use a short, descriptive Conventional-Commit-style branch name:
   - `feat/<short-topic>`
   - `fix/<short-topic>`
   - `refactor/<short-topic>`
   - `docs/<short-topic>`
   ```sh
   git checkout -b <type>/<short-topic>
   ```

4. **Stage and commit**
   Stage only the intended files (avoid accidentally committing secrets such as
   `.env` or stray build artifacts):
   ```sh
   git add -A
   git status -s
   git commit -m "<type>: <concise summary>"
   ```

5. **Push the branch**
   ```sh
   git push -u origin <type>/<short-topic>
   ```

6. **Create the Pull Request**
   Use `gh pr create` with a clear title and concise summary of changes and
   verification commands run:
   ```sh
   gh pr create --base main --head <type>/<short-topic> \
     --title "<type>: <concise summary>" \
     --body "<bulleted summary of changes and verification>"
   ```

7. **Return to `main`**
   Switch back to `main` after the PR is created:
   ```sh
   git checkout main
   ```

## Validation & Reporting

Report back to the user with:
- Branch name and commit SHA/message
- Diff summary (files changed, insertions/deletions)
- Pull request URL
- Confirmation that the workspace is back on `main` (and note if local `main`
  is behind `origin/main`)
