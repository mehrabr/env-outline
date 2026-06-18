package probe

import "github.com/mehrabr/env-outline/internal/model"

// Fake is the single hardcoded probe used by the walking skeleton (S0) to prove
// the pipeline before real probes exist. It is replaced by the runtimes axis in
// S2 and kept only for the golden test.
func Fake() model.Runtime {
	return model.Runtime{
		Name:      "python",
		Version:   "3.11.9",
		Status:    model.StatusOK,
		ProbedVia: "python3",
		Extra:     map[string]string{"venv": ".venv"},
	}
}
