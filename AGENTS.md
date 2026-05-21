# Repository Instructions

## Command Execution

- Before running commands, check whether `mise.toml` exists:

  ```sh
  test -f mise.toml && echo "y" || echo "n"
  ```

- When `mise.toml` exists, run project commands through `mise exec -- ...`.
- Infrastructure commands are the exception, but destructive infrastructure actions must never run without explicit user confirmation and a clear explanation of the consequences.
- For Argo commands, use `ARGO_LOGIN` and `ARGO_PASSWORD` for login.

## Publishing Procedure

- Never publish from `main` or push directly to `main`.
- Never create a branch automatically during publish.
- If the current branch is `main`, stop and ask the user which existing branch or branch name to use.
- Publish only from the branch selected or confirmed by the user.
- To inspect the current branch:

  ```sh
  mise exec -- git branch --show-current
  ```

- Inspect the working tree before staging:

  ```sh
  mise exec -- git status --short --branch
  mise exec -- git diff --stat
  ```

- Stage only the files that belong to the requested change. Do not stage unrelated user changes.
- Use Conventional Commits 1.0.0 for commit messages:

  ```sh
  mise exec -- git commit -m "fix: describe the change"
  ```

- Run relevant validation before pushing. For Go changes, prefer:

  ```sh
  mise exec -- go test ./...
  ```

- Push only the selected non-`main` branch, with upstream tracking:

  ```sh
  mise exec -- git push -u origin "$(mise exec -- git branch --show-current)"
  ```

- Create a draft pull request targeting `main`. Prefer the GitHub connector when available; otherwise use `gh` through `mise exec --`.

## Go Code Style

- When writing functions, place guard clauses at the call site in the parent function rather than inside the called function, unless the function is public or has multiple callers.
- When writing methods, prefer colocating subfunctions as methods on the same struct instead of package-level helper functions used only by those methods.
- If the implementation is unclear or feels clumsy, ask the user for clarification.
