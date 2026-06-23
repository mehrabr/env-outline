package audit

import (
	"strings"
	"testing"

	"github.com/mehrabr/env-outline/internal/env"
	"github.com/mehrabr/env-outline/internal/model"
	"github.com/mehrabr/env-outline/internal/render"
)

// credentialVars is a battery of 20 credential-shaped variables with distinctive
// values. The values are unique tokens so any leak is unambiguous.
var credentialVars = []string{
	"OPENAI_API_KEY=sk-LEAKTOKEN00",
	"STRIPE_SECRET_KEY=sk_live_LEAKTOKEN01",
	"GITHUB_TOKEN=ghp_LEAKTOKEN02",
	"AWS_SECRET_ACCESS_KEY=LEAKTOKEN03",
	"AWS_ACCESS_KEY_ID=AKIALEAKTOKEN04",
	"DATABASE_URL=postgres://u:LEAKTOKEN05@h/db",
	"REDIS_URL=redis://:LEAKTOKEN06@h:6379",
	"DB_PASSWORD=LEAKTOKEN07",
	"JWT_SECRET=LEAKTOKEN08",
	"SLACK_TOKEN=xoxb-LEAKTOKEN09",
	"STRIPE_WEBHOOK_SECRET=whsec_LEAKTOKEN10",
	"GOOGLE_API_KEY=AIzaLEAKTOKEN11",
	"AZURE_CLIENT_SECRET=LEAKTOKEN12",
	"GCP_PRIVATE_KEY=LEAKTOKEN13",
	"SENTRY_DSN=https://LEAKTOKEN14@sentry.io/1",
	"MONGODB_URI=mongodb://u:LEAKTOKEN15@h/db",
	"TWILIO_AUTH_TOKEN=LEAKTOKEN16",
	"NPM_TOKEN=LEAKTOKEN17",
	"MY_APIKEY=LEAKTOKEN18",
	"ADMIN_PASSWORD=LEAKTOKEN19",
}

func leakValues() []string {
	vals := make([]string, len(credentialVars))
	for i, kv := range credentialVars {
		_, v, _ := strings.Cut(kv, "=")
		vals[i] = v
	}
	return vals
}

// TestNoSecretValueInAnyOutput is the safety boundary: seed 20 credential-shaped
// vars and assert no value substring appears in the JSON or human rendering of a
// document built from them.
func TestNoSecretValueInAnyOutput(t *testing.T) {
	resolved := env.Resolve(credentialVars)
	doc := model.Document{
		SchemaVersion: model.SchemaVersion,
		AsOf:          "2026-06-25T00:00:00Z",
		Platform:      "linux",
		Runtimes:      []model.Runtime{},
		Ports:         []model.Port{},
		Env:           &resolved,
	}

	jsonOut, err := render.JSON(doc)
	if err != nil {
		t.Fatal(err)
	}
	humanOut := render.Human(doc)

	for _, secret := range leakValues() {
		if strings.Contains(string(jsonOut), secret) {
			t.Errorf("secret value %q leaked into JSON output", secret)
		}
		if strings.Contains(humanOut, secret) {
			t.Errorf("secret value %q leaked into human output", secret)
		}
	}

	// Every seeded var is credential-shaped, so each must land in the sensitive
	// tier, none in safe. This proves the redaction path was actually taken.
	if len(resolved.Safe) != 0 {
		t.Errorf("credential-shaped vars reached the safe tier: %+v", resolved.Safe)
	}
	if len(resolved.Sensitive) != len(credentialVars) {
		t.Errorf("expected %d sensitive entries, got %d", len(credentialVars), len(resolved.Sensitive))
	}
}
