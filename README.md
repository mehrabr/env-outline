# env-outline

One command that gives a coding agent a compact, secrets-safe, fact-only
snapshot of an unknown machine: language runtimes, listening ports, available
tooling, and project-relative config gaps. It replaces a ritual of discovery
shell calls with one bounded call.

It reports facts only. It does not summarize the codebase, explain the
architecture, or tell you what to do -- that narrative is the thing the tool
deliberately refuses to produce.

## Install

### Human

Download the binary for your platform from the latest release (pending first
release) and put it on your PATH, or build from source:

    go build -o env-outline ./cmd/env-outline

Release binaries are static (`CGO_ENABLED=0`) for `linux/amd64`, `linux/arm64`,
`darwin/amd64`, `darwin/arm64`, with a `SHA256SUMS` file to verify them.

### Agent

The `skill/` folder is an Agent Skill. Install `SKILL.md` into the skills
directory of your agent (Claude Code, Codex, Gemini CLI -- one format covers all
three) so the agent loads it when it lands in an unfamiliar environment. The
skill teaches the agent when to call `env-outline`, which flags to use, and how
to read the `status` values. The binary must be on PATH.

## Use

    env-outline                 # default human snapshot
    env-outline --json          # same snapshot as JSON (primary interface)

### Flags

    --json            emit JSON
    --timeout MS      per-probe timeout (default 500)
    --axes a,b,c      restrict to a subset: runtimes,ports,env,tools
    --manifest FILE   explicit declared-needs file for the env manifest diff

### Output

Every entry carries a `status`: `ok`, `missing`, `timeout`, `denied`, `partial`,
`unsupported`, or `unbound` (ports). `probed_via` is the literal command that
worked at snapshot time. The env axis shows safe values, sensitive variables as
presence + length (never the value), and a manifest diff of declared-vs-present
project keys.

### Exit codes

    0   snapshot produced (may contain missing/denied entries -- still a success)
    2   usage error (bad flag or argument)
    3   could not produce any snapshot

## Design

The contract is `schema/schema.json` (`schema_version 0.4`); the JSON is
canonical and the human view is a pure projection of it, so the two never drift.
Probes run in parallel under a per-probe timeout and never block; the command
returns in bounded time even if every probe hangs. The tool makes zero network
calls. Sensitive values never leave the process.

The boundaries that matter:

- the probe catalog (`internal/probe`) is the extension point -- a new runtime,
  tool, or platform is a new probe definition, not an engine change;
- the env tiers and redactor (`internal/env`) are the secrets boundary;
- the renderer (`internal/render`) is the only place output is shaped.
