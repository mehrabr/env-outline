---
name: env-outline
description: >-
  Run when you start work in an unfamiliar repo, CI container, or remote host and
  need to know what is actually on the machine before acting -- which language
  runtimes and versions exist and how they are invoked, what CLI tools are
  installed, what services are listening on which ports, and whether the project's
  declared config is satisfied. Use it in place of a discovery ritual of version,
  which, ss/netstat, and printenv calls. It returns one bounded, secrets-safe JSON
  snapshot of facts. Do not use it to understand or summarize a codebase -- it
  reports facts only and never explains them.
---

# env-outline

`env-outline` is a single CLI that prints a compact, fact-only snapshot of the
local machine: runtimes, listening ports, installed tools, and project-relative
config gaps. It exists so you do not have to run a string of discovery commands
and re-parse their noisy output every session.

## When to run it

Run it once, first, when you are dropped into an environment you do not already
know: a fresh clone, a CI step, a container, a remote box. Run it before the
manual discovery ritual, not after.

Do not run it to learn what the code does or to get an overview of the project.
It does not do that, on purpose.

## How to run it

- `env-outline` — the default human snapshot. Use it to read the state yourself.
- `env-outline --json` — the same snapshot as JSON. Use it when you will branch
  on the contents. JSON is the primary interface; the human view is a projection
  of it.
- `env-outline --axes runtimes,ports,env,tools` — restrict to the axes you need.
- `env-outline --timeout MS` — change the per-probe timeout (default 500ms).
- `env-outline --manifest FILE` — point the manifest diff at a specific
  declared-needs file.

The exit code is `0` when a snapshot was produced, even if entries are `missing`
or `denied` — that is a successful run. `2` is a usage error, `3` is total
failure to produce a snapshot.

## How to read the result

Every entry carries a `status`. Branch on it:

- `ok` — data is present; use it.
- `missing` — the probe ran and the thing is not there; do not assume it exists.
- `timeout` — the probe exceeded its budget; retry that one axis or skip it.
- `denied` — a higher privilege is needed (e.g. a port owner); re-run with sudo
  for that axis if you need it.
- `partial` — some data is present, some withheld; use what is there.
- `unsupported` — no probe applies on this platform; fall back to manual checks.
- `unbound` — (ports) something is listening but nothing identifiable is behind
  it; probe the port directly if it matters.

Other fields:

- `probed_via` is the literal command that worked at snapshot time — e.g. node
  found via `nodejs`, pip via `pip3`. It is an observation, not an instruction;
  use it as the working invocation, but PATH may differ later.
- The env axis reports safe values, sensitive variables as presence + length
  (never the value), and a manifest diff of declared-vs-present project keys. A
  `missing` manifest key is a real config gap.
- Everything is best-effort at time T, not ground truth: a version string can be
  a shim, a bound port can front a dead service, a declared command may not run
  as-is. Treat the snapshot as observations and declarations, not guarantees.

The JSON snapshot's semantic content stays under 400 tokens by default. Pretty-
printing adds whitespace on top for readability; the budget measures content,
since that is what an agent ingests. Asking for more axes adds context; add them
only when the task needs them.
