---
name: code-review
description: Guidelines for reviewing pull requests in this repository.
---

# Code Review Guidelines

This project is in **alpha** (pre-1.0, see `git tag`). Breaking API changes
are expected and acceptable at this stage.

- Do not flag breaking API changes as violations of the `refactor` commit
  convention (`refactor` means "no *new* behavior/functionality added"; it
  does not guarantee API stability during alpha).
- Only raise concerns about breaking changes if they appear unintentional,
  unrelated to the PR's stated purpose, or undocumented.

## Local variable naming

- Flag local variables whose short name is inconsistent with the type or
  constructor they are assigned from. Short names should be the initials of
  the type (e.g. `ad := NewAlertDialog()`, not `ac := NewAlertDialog()`).
- Suggest the rename and apply it to every use of the variable in scope.
- Also check that the same type uses the same short name throughout a file
  and across the package.
