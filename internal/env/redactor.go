package env

import (
	"sort"
	"strings"

	"github.com/mehrabr/env-outline/internal/model"
)

// Resolve turns a raw environment (KEY=VALUE strings, as from os.Environ) into
// the default env view: safe-tier name+value, sensitive-tier name+presence+
// length. The unknown tier is dropped entirely in v0 default output -- it is
// both the worthless part and the credential-name-leak surface. A sensitive
// value is never copied into the result; only its length is.
func Resolve(environ []string) model.Env {
	safe := []model.SafeVar{}
	sensitive := []model.SensitiveVar{}

	for _, kv := range environ {
		name, value, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		switch Classify(name) {
		case Safe:
			safe = append(safe, model.SafeVar{Name: name, Value: value})
		case Sensitive:
			sensitive = append(sensitive, model.SensitiveVar{Name: name, Present: true, Length: len(value)})
		}
	}

	sort.Slice(safe, func(i, j int) bool { return safe[i].Name < safe[j].Name })
	sort.Slice(sensitive, func(i, j int) bool { return sensitive[i].Name < sensitive[j].Name })
	return model.Env{Safe: safe, Sensitive: sensitive}
}
