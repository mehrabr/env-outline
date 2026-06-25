package render_test

import (
	"testing"

	"github.com/mehrabr/env-outline/internal/model"
	"github.com/mehrabr/env-outline/internal/render"
)

// Both ceilings are 400 but measure different surfaces, and both must hold.
// jsonBudget is the §0 gate: the agent-facing JSON content (compact-serialized,
// whitespace-independent) is what an agent ingests as context, so it is what
// "more context hurts" actually bounds. humanBudget is a readability ceiling on
// the human view. "More context hurts" is a build-breaking rule, not advice: any
// axis that bloats either surface past its ceiling fails CI.
const (
	jsonBudget  = 400
	humanBudget = 400
)

// estTokens approximates token count with the four-chars-per-token heuristic.
// A real tokenizer is not worth a dependency for a ceiling check.
func estTokens(s string) int {
	return (len(s) + 3) / 4
}

// fullDefaultDoc is a representative populated snapshot — every default axis
// filled in, mirroring the spec's worked example — so the gate measures a
// realistic worst case rather than an empty document.
func fullDefaultDoc() model.Document {
	guess := func(s string) *string { return &s }
	return model.Document{
		SchemaVersion: model.SchemaVersion,
		AsOf:          "2026-06-25T07:17:01-07:00",
		Platform:      "macos",
		Privileged:    false,
		Runtimes: []model.Runtime{
			{Name: "python", Version: "3.11.9", Status: model.StatusOK, ProbedVia: "python3", Extra: map[string]string{"venv": ".venv"}},
			{Name: "node", Version: "20.14.0", Status: model.StatusOK, ProbedVia: "node"},
			{Name: "go", Version: "1.22.1", Status: model.StatusOK, ProbedVia: "go"},
			{Name: "rustc", Status: model.StatusMissing},
		},
		Ports: []model.Port{
			{Port: 5432, Proto: "tcp", Guess: guess("postgres"), Status: model.StatusDenied},
			{Port: 6379, Proto: "tcp", Guess: guess("redis"), Status: model.StatusOK},
			{Port: 8080, Proto: "tcp", Status: model.StatusUnbound},
		},
		Env: &model.Env{
			Safe: []model.SafeVar{
				{Name: "NODE_ENV", Value: "development"},
				{Name: "PORT", Value: "8080"},
				{Name: "TZ", Value: "UTC"},
			},
			Sensitive: []model.SensitiveVar{
				{Name: "DATABASE_URL", Length: 61},
				{Name: "OPENAI_API_KEY", Length: 51},
			},
			Manifest: &model.Manifest{Source: ".env.example", Declared: 6, Present: 5, Missing: []string{"STRIPE_WEBHOOK_SECRET"}},
		},
		Tools: &model.Tools{
			Present: []model.Tool{
				{Name: "git", ProbedVia: "git"}, {Name: "make", ProbedVia: "make"},
				{Name: "curl", ProbedVia: "curl"}, {Name: "jq", ProbedVia: "jq"},
				{Name: "rg", ProbedVia: "rg"}, {Name: "docker", ProbedVia: "docker"},
			},
			Missing: []string{"gh", "terraform"},
		},
		Caveats: []string{"running unprivileged; some port owners hidden"},
	}
}

// TestJSONTokenBudget is the primary §0 gate: the compact-serialized JSON
// content -- the surface an agent actually ingests -- stays under budget. Pretty-
// printing adds whitespace on top for humans; that whitespace is display, not
// context, so it is excluded here on purpose.
func TestJSONTokenBudget(t *testing.T) {
	out, err := render.CompactJSON(fullDefaultDoc())
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if got := estTokens(string(out)); got > jsonBudget {
		t.Fatalf("compact JSON content is %d tokens, over the %d budget:\n%s", got, jsonBudget, out)
	}
}

// TestTokenBudget is the readability ceiling: the default human snapshot stays
// under budget.
func TestTokenBudget(t *testing.T) {
	out := render.Human(fullDefaultDoc())
	if got := estTokens(out); got > humanBudget {
		t.Fatalf("default snapshot is %d tokens, over the %d budget:\n%s", got, humanBudget, out)
	}
}
