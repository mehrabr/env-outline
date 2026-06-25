package env

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// classifyCorpus is the pinned secrets-boundary gate. Every entry is a variable
// name mapped to the tier it must classify as, spanning every safe key, the LC_
// safe prefix, every sensitive pattern family, the sensitive-wins-over-safe
// collision case, and unknown names that must NOT match. Any change to the
// patterns in tiers.go shifts this table; CI goes red and the diff is the
// security-review surface.
var classifyCorpus = []struct {
	name string
	tier Tier
}{
	// safeAllow -- every key.
	{"NODE_ENV", Safe}, {"PORT", Safe}, {"TZ", Safe}, {"LANG", Safe},
	{"SHELL", Safe}, {"CI", Safe}, {"VIRTUAL_ENV", Safe}, {"GOPATH", Safe},
	{"GOROOT", Safe}, {"PWD", Safe}, {"EDITOR", Safe}, {"TERM", Safe},

	// safePrefixes -- LC_ locale family.
	{"LC_ALL", Safe}, {"LC_CTYPE", Safe},

	// sensitiveSuffixes -- one representative per suffix.
	{"FOO_KEY", Sensitive}, {"APP_SECRET", Sensitive}, {"GITHUB_TOKEN", Sensitive},
	{"DB_PASSWORD", Sensitive}, {"DB_PASSWD", Sensitive}, {"SENTRY_DSN", Sensitive},
	{"MY_CREDENTIALS", Sensitive},

	// sensitiveSubstrings -- one representative per substring.
	{"X_CREDENTIAL_Y", Sensitive}, {"A_SECRET_B", Sensitive}, {"A_TOKEN_B", Sensitive},
	{"A_PASSWORD_B", Sensitive}, {"MY_APIKEY", Sensitive}, {"GCP_PRIVATE_KEY", Sensitive},

	// sensitivePrefixes -- conservative wholesale redaction.
	{"AWS_REGION", Sensitive}, {"AZURE_CLIENT_SECRET", Sensitive}, {"GCP_PROJECT", Sensitive},

	// sensitiveExact.
	{"DATABASE_URL", Sensitive}, {"REDIS_URL", Sensitive}, {"MONGODB_URI", Sensitive},

	// Collision: LC_ is a safe prefix, but SECRET is a sensitive substring.
	// Sensitive must win.
	{"LC_SECRET", Sensitive},

	// Unknown -- arbitrary keys that must reach neither tier.
	{"HOME", Unknown}, {"USER", Unknown}, {"PATH", Unknown},
	{"RANDOM_THING", Unknown}, {"MY_CONFIG", Unknown}, {"BUILD_NUMBER", Unknown},
}

func TestClassifyCorpus(t *testing.T) {
	for _, c := range classifyCorpus {
		if got := Classify(c.name); got != c.tier {
			t.Errorf("Classify(%q) = %v, want %v", c.name, got, c.tier)
		}
	}
}

// TestDenylistVersionRecorded ties the DenylistVersion constant to the version
// recorded in DENYLIST_REVIEW.md. Editing the patterns without bumping both
// fails CI, forcing the bump to be a deliberate, reviewed act.
func TestDenylistVersionRecorded(t *testing.T) {
	const marker = "DenylistVersion:"
	path := filepath.Join("..", "..", "DENYLIST_REVIEW.md")
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer f.Close()

	recorded := ""
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, marker) {
			recorded = strings.TrimSpace(strings.TrimPrefix(line, marker))
			break
		}
	}
	if recorded == "" {
		t.Fatalf("%s records no %q line", path, marker)
	}
	if recorded != DenylistVersion {
		t.Fatalf("DENYLIST_REVIEW.md records %q but tiers.go DenylistVersion is %q; bump both", recorded, DenylistVersion)
	}
}
