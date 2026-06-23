package env

import "testing"

func TestClassify(t *testing.T) {
	cases := []struct {
		name string
		tier Tier
	}{
		{"NODE_ENV", Safe},
		{"PORT", Safe},
		{"LC_CTYPE", Safe},
		{"OPENAI_API_KEY", Sensitive},
		{"STRIPE_SECRET", Sensitive},
		{"GITHUB_TOKEN", Sensitive},
		{"DB_PASSWORD", Sensitive},
		{"DATABASE_URL", Sensitive},
		{"AWS_ACCESS_KEY_ID", Sensitive},
		{"AWS_REGION", Sensitive}, // conservative: AWS_* is redacted wholesale
		{"MY_CREDENTIALS", Sensitive},
		{"HOME", Unknown},
		{"RANDOM_THING", Unknown},
	}
	for _, c := range cases {
		if got := Classify(c.name); got != c.tier {
			t.Errorf("Classify(%q) = %v, want %v", c.name, got, c.tier)
		}
	}
}

// TestResolveRedactsValues is the core safety unit test: a sensitive value is
// reported only as present + length, never copied.
func TestResolveRedactsValues(t *testing.T) {
	env := Resolve([]string{
		"NODE_ENV=production",
		"OPENAI_API_KEY=sk-secretvalue1234567890",
	})
	if len(env.Safe) != 1 || env.Safe[0].Value != "production" {
		t.Fatalf("safe tier = %+v", env.Safe)
	}
	if len(env.Sensitive) != 1 {
		t.Fatalf("sensitive tier = %+v", env.Sensitive)
	}
	s := env.Sensitive[0]
	if s.Name != "OPENAI_API_KEY" || !s.Present || s.Length != len("sk-secretvalue1234567890") {
		t.Fatalf("sensitive entry = %+v", s)
	}
}

// TestUnknownTierDropped confirms arbitrary keys never reach default output.
func TestUnknownTierDropped(t *testing.T) {
	env := Resolve([]string{"SOME_RANDOM_VAR=whatever"})
	if len(env.Safe) != 0 || len(env.Sensitive) != 0 {
		t.Fatalf("unknown key leaked into output: %+v", env)
	}
}

// TestDenylistCoverage is the coverage gate: every documented sensitive shape
// must classify as Sensitive. Adding an env-touching path without keeping these
// covered breaks the build.
func TestDenylistCoverage(t *testing.T) {
	mustRedact := []string{
		"FOO_KEY", "FOO_SECRET", "FOO_TOKEN", "FOO_PASSWORD", "FOO_PASSWD",
		"FOO_DSN", "FOO_CREDENTIALS", "X_CREDENTIAL_Y", "APIKEY_X",
		"AWS_X", "AZURE_X", "GCP_X", "DATABASE_URL", "REDIS_URL", "MONGODB_URI",
	}
	for _, name := range mustRedact {
		if Classify(name) != Sensitive {
			t.Errorf("denylist gap: %q is not classified Sensitive", name)
		}
	}
	if DenylistVersion == "" {
		t.Error("denylist must be versioned")
	}
}
