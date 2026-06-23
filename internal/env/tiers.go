// Package env is the secrets boundary. It classifies environment variables into
// tiers and emits only what is safe: safe-tier values, sensitive-tier presence
// and length, never a sensitive value. The denylist is security-critical and
// versioned.
package env

import "strings"

// DenylistVersion tags the sensitive-pattern set. Bump it whenever the patterns
// change so a denylist regression is visible in history and review.
const DenylistVersion = "2026.06.1"

// Tier is the classification of one variable name.
type Tier int

const (
	Unknown   Tier = iota // arbitrary key; withheld from default output
	Safe                  // curated allowlist; value is non-sensitive
	Sensitive             // matches a denylist pattern; value never leaves the process
)

// safeAllow is the curated allowlist of names whose values are non-sensitive
// and useful for setup/config context.
var safeAllow = map[string]bool{
	"NODE_ENV": true, "PORT": true, "TZ": true, "LANG": true,
	"SHELL": true, "CI": true, "VIRTUAL_ENV": true, "GOPATH": true,
	"GOROOT": true, "PWD": true, "EDITOR": true, "TERM": true,
}

// safePrefixes covers locale variables (LC_ALL, LC_CTYPE, ...) without listing
// each one.
var safePrefixes = []string{"LC_"}

// sensitivePatterns is the denylist. Matching is conservative on purpose: a name
// that looks credential-shaped is redacted even if the specific value is benign,
// because over-redacting costs nothing and under-redacting leaks a secret.
var sensitiveSuffixes = []string{
	"_KEY", "_SECRET", "_TOKEN", "_PASSWORD", "_PASSWD", "_DSN", "_CREDENTIALS",
}

var sensitiveSubstrings = []string{"CREDENTIAL", "SECRET", "TOKEN", "PASSWORD", "APIKEY", "PRIVATE_KEY"}

var sensitivePrefixes = []string{"AWS_", "AZURE_", "GCP_"}

var sensitiveExact = map[string]bool{
	"DATABASE_URL": true, "REDIS_URL": true, "MONGODB_URI": true,
}

// Classify assigns a tier to a variable name. Sensitive wins over safe so a name
// that matches both is never treated as safe.
func Classify(name string) Tier {
	up := strings.ToUpper(name)
	if isSensitive(up) {
		return Sensitive
	}
	if safeAllow[name] {
		return Safe
	}
	for _, p := range safePrefixes {
		if strings.HasPrefix(name, p) {
			return Safe
		}
	}
	return Unknown
}

func isSensitive(up string) bool {
	if sensitiveExact[up] {
		return true
	}
	for _, s := range sensitiveSuffixes {
		if strings.HasSuffix(up, s) {
			return true
		}
	}
	for _, s := range sensitiveSubstrings {
		if strings.Contains(up, s) {
			return true
		}
	}
	for _, p := range sensitivePrefixes {
		if strings.HasPrefix(up, p) {
			return true
		}
	}
	return false
}
