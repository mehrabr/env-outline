# env-outline

One command that gives a coding agent a compact, secrets-safe, fact-only
snapshot of an unknown machine: runtimes, listening ports, available tooling,
and project-relative config gaps. It replaces a ritual of discovery shell calls
with one bounded call, and it reports facts only -- it never summarizes or
explains the environment.

Status: v0, in progress.

## Build

    go build -o env-outline ./cmd/env-outline

## Use

    env-outline --json
