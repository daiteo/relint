# Repository Instructions

## Feature Workflow

When creating or updating a feature:

- Update the README when the user-facing behavior, setup, commands, or documented usage changes.
- Update the documentation/spec when the feature changes a rule, contract, expected behavior, or public convention.
- Update the analyzer implementation.
- Update or add tests for the feature.
- Test the feature directly.
- Run the full test suite.
- If all checks pass, ask the user whether they want to publish.
- When asking about publishing, provide the exact publish command:

  ```sh
  mise run publish
  ```
