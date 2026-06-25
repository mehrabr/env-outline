# Denylist review log

The env tier classifier (`internal/env/tiers.go`) is the secrets boundary. Its
sensitive-pattern set is versioned so any change to redaction behavior is a
deliberate, reviewed act, not a silent regression.

DenylistVersion: 2026.06.1

Two CI gates keep this honest (both run in the existing `test` job):

- `TestClassifyCorpus` pins ~40 variable names to their expected tier. Changing
  any pattern shifts the table; the diff is the security-review surface.
- `TestDenylistVersionRecorded` asserts the constant above equals
  `tiers.go`'s `DenylistVersion`. Editing patterns without bumping both fails CI.

## Pattern families and rationale

Matching is conservative on purpose: a name that looks credential-shaped is
redacted even if the specific value is benign. Over-redacting costs a hidden
non-secret; under-redacting leaks a secret.

- **Suffixes** (`_KEY`, `_SECRET`, `_TOKEN`, `_PASSWORD`, `_PASSWD`, `_DSN`,
  `_CREDENTIALS`) — the common shape of named credentials.
- **Substrings** (`CREDENTIAL`, `SECRET`, `TOKEN`, `PASSWORD`, `APIKEY`,
  `PRIVATE_KEY`) — catch credential-shaped names that do not end in a suffix.
- **Prefixes** (`AWS_`, `AZURE_`, `GCP_`) — cloud provider variables redacted
  wholesale; some carry non-secrets (e.g. `AWS_REGION`) but the cost of hiding
  them is lower than the cost of leaking a sibling key.
- **Exact** (`DATABASE_URL`, `REDIS_URL`, `MONGODB_URI`) — connection strings
  whose names carry no credential keyword but whose values embed secrets.

## Review log

- 2026.06.1 — initial pinned set carried over from the v0 build (s5).
