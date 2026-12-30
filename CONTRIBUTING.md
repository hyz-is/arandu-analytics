# Contributing

Thank you for considering a contribution.

## Before you open a pull request

Run the gates in [AGENTS.md](AGENTS.md). They are what CI runs.

A change to a `.kyse.go` is followed by `aru view:build`, and the compiled file
goes in the same commit.

## What a change has to keep true

The five properties in [AGENTS.md](AGENTS.md). A new tool follows
[docs/adding-a-destination.md](docs/adding-a-destination.md), and every fact about
it carries the address of the official page it came from.

## Style

Everything in the source is in English; what a visitor reads is in Portuguese.
Every exported symbol carries a doc comment saying what it does.

## Commits

One commit per logical change, and one per tool.

## Reporting a vulnerability

Do not open an issue. See [SECURITY.md](SECURITY.md).

## Licence

By contributing you agree that your contribution is licensed under the MIT
licence, the same as the rest of github.com/hyz-is/arandu-analytics.
