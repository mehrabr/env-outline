package env

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mehrabr/env-outline/internal/model"
)

// ManifestDiff reports declared-vs-present over project-declared env keys. It is
// a pure set operation (declared ∩ present), which is why it passes the facts-
// only gate: it never enumerates the environment, only the names the project
// itself declares, and reports which of those are present or missing.
//
// explicit, when non-empty, is an operator-supplied manifest path (--manifest);
// otherwise dir is searched in priority order. Returns nil when no source is
// found -- the manifest line is simply absent.
func ManifestDiff(environ []string, dir, explicit string) *model.Manifest {
	source, declared := discoverManifest(dir, explicit)
	if source == "" {
		return nil
	}

	present := map[string]bool{}
	for _, kv := range environ {
		name, _, ok := strings.Cut(kv, "=")
		if ok {
			present[name] = true
		}
	}

	missing := []string{}
	presentCount := 0
	for _, key := range declared {
		if present[key] {
			presentCount++
		} else {
			missing = append(missing, key)
		}
	}
	sort.Strings(missing)

	return &model.Manifest{
		Source:   source,
		Declared: len(declared),
		Present:  presentCount,
		Missing:  missing,
	}
}

// discoverManifest resolves the manifest source and its declared keys. An
// explicit path wins; otherwise dotenv example files are preferred over compose.
func discoverManifest(dir, explicit string) (source string, declared []string) {
	if explicit != "" {
		data, err := os.ReadFile(explicit)
		if err != nil {
			return "", nil
		}
		return explicit, parseManifestFile(explicit, string(data))
	}

	for _, name := range []string{".env.example", ".env.sample"} {
		if data, err := os.ReadFile(filepath.Join(dir, name)); err == nil {
			return name, parseDotenvKeys(string(data))
		}
	}
	for _, name := range []string{"docker-compose.yml", "docker-compose.yaml", "compose.yml", "compose.yaml"} {
		if data, err := os.ReadFile(filepath.Join(dir, name)); err == nil {
			return name, parseComposeEnvKeys(string(data))
		}
	}
	return "", nil
}

// parseManifestFile picks a parser by filename: compose files get the compose
// extractor, everything else is treated as dotenv.
func parseManifestFile(path, content string) []string {
	base := strings.ToLower(filepath.Base(path))
	if strings.Contains(base, "compose") {
		return parseComposeEnvKeys(content)
	}
	return parseDotenvKeys(content)
}

// parseDotenvKeys extracts declared keys from a .env-style file: KEY=... or a
// bare KEY, ignoring blanks, comments, and an optional export prefix.
func parseDotenvKeys(content string) []string {
	var keys []string
	seen := map[string]bool{}
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, _, _ := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if isEnvName(key) && !seen[key] {
			seen[key] = true
			keys = append(keys, key)
		}
	}
	return keys
}

// parseComposeEnvKeys extracts keys from every environment: block in a compose
// file. It is a tolerant line scanner, not a full YAML parser (stdlib-first):
// it handles both the list form (- KEY=val / - KEY) and the map form (KEY: val).
func parseComposeEnvKeys(content string) []string {
	var keys []string
	seen := map[string]bool{}
	add := func(k string) {
		k = strings.TrimSpace(k)
		if isEnvName(k) && !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
	}

	lines := strings.Split(content, "\n")
	for i := 0; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) != "environment:" {
			continue
		}
		blockIndent := indentOf(lines[i])
		for j := i + 1; j < len(lines); j++ {
			raw := lines[j]
			if strings.TrimSpace(raw) == "" {
				continue
			}
			if indentOf(raw) <= blockIndent {
				break // dedented out of the environment block
			}
			item := strings.TrimSpace(raw)
			switch {
			case strings.HasPrefix(item, "- "):
				item = strings.TrimSpace(item[2:])
				key, _, _ := strings.Cut(item, "=")
				add(key)
			default:
				key, _, ok := strings.Cut(item, ":")
				if ok {
					add(key)
				}
			}
		}
	}
	return keys
}

func indentOf(line string) int {
	return len(line) - len(strings.TrimLeft(line, " \t"))
}

// isEnvName accepts the conventional environment-variable name shape so stray
// tokens (values, comments) are not mistaken for declared keys.
func isEnvName(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		switch {
		case r >= 'A' && r <= 'Z', r == '_':
		case r >= 'a' && r <= 'z':
		case r >= '0' && r <= '9' && i > 0:
		default:
			return false
		}
	}
	return true
}
