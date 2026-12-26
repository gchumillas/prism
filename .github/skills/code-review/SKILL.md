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

## Out of scope

- Do not suggest performance improvements (e.g. micro-optimizations,
  reducing allocations, caching). Only mention performance if a change
  introduces a clear, severe regression (e.g. an infinite loop or
  unbounded growth).

## Reporting bugs

When a comment points out a potential bug or behavioral regression, make it
easy to turn into a test:

- Include a minimal, concrete scenario (a short Go snippet or numbered steps)
  that reproduces it, with the exact calls in order.
- State the expected result and the actual result, using concrete values
  (e.g. rectangles, sizes, errors) instead of abstract descriptions.
- If the issue affects several variants (e.g. horizontal and vertical stacks),
  list each one.
- If you are not sure the scenario fails, say so rather than presenting it
  as confirmed.