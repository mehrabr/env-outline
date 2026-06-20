package probe

import (
	"context"
	"errors"
	"testing"

	"github.com/mehrabr/env-outline/internal/model"
)

// TestParseSemver feeds real captured --version strings from linux, macos, and
// container toolchains and asserts the version extracted from each.
func TestParseSemver(t *testing.T) {
	cases := []struct {
		name string
		out  string
		want string
	}{
		{"python macos", "Python 3.11.9\n", "3.11.9"},
		{"python container", "Python 3.9.6\n", "3.9.6"},
		{"node macos", "v20.14.0\n", "20.14.0"},
		{"node debian", "v18.19.0\n", "18.19.0"},
		{"go linux", "go version go1.22.1 linux/amd64\n", "1.22.1"},
		{"rustc", "rustc 1.77.0 (aedd173a2 2024-03-17)\n", "1.77.0"},
		{"ruby macos", "ruby 3.3.0 (2023-12-25 revision 5124f9ac75) [arm64-darwin23]\n", "3.3.0"},
		{"java stderr", "openjdk version \"21.0.1\" 2023-10-17\nOpenJDK Runtime Environment\n", "21.0.1"},
		{"java legacy", "java version \"1.8.0_292\"\n", "1.8.0"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := parseSemver(c.out)
			if !ok || got != c.want {
				t.Fatalf("parseSemver(%q) = %q,%v; want %q", c.out, got, ok, c.want)
			}
		})
	}
}

func TestParseSemverNoMatch(t *testing.T) {
	if _, ok := parseSemver("command not found"); ok {
		t.Fatal("expected no version match")
	}
}

// fakeExec returns canned output for known command names and an error for the
// rest, standing in for a machine where only some candidates are installed.
func fakeExec(available map[string]string) execFunc {
	return func(ctx context.Context, name string, args ...string) (string, error) {
		if out, ok := available[name]; ok {
			return out, nil
		}
		return "", errors.New("exec: not found")
	}
}

// TestCandidateFallback covers the cases the axis exists for: python falling
// back to python3, and node falling back to Debian's nodejs. The winning
// command must surface as probed_via.
func TestCandidateFallback(t *testing.T) {
	cases := []struct {
		name      string
		spec      runtimeSpec
		available map[string]string
		wantVia   string
		wantVer   string
	}{
		{
			name:      "python falls back to python3",
			spec:      runtimeSpec{name: "python", candidates: []string{"python3", "python"}, args: []string{"--version"}, parse: parseSemver},
			available: map[string]string{"python3": "Python 3.11.9\n"},
			wantVia:   "python3",
			wantVer:   "3.11.9",
		},
		{
			name:      "node falls back to nodejs on debian",
			spec:      runtimeSpec{name: "node", candidates: []string{"node", "nodejs"}, args: []string{"--version"}, parse: parseSemver},
			available: map[string]string{"nodejs": "v18.19.0\n"},
			wantVia:   "nodejs",
			wantVer:   "18.19.0",
		},
		{
			name:      "first candidate wins when both present",
			spec:      runtimeSpec{name: "node", candidates: []string{"node", "nodejs"}, args: []string{"--version"}, parse: parseSemver},
			available: map[string]string{"node": "v20.14.0\n", "nodejs": "v18.19.0\n"},
			wantVia:   "node",
			wantVer:   "20.14.0",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := c.spec.run(context.Background(), fakeExec(c.available))
			if got.Status != model.StatusOK {
				t.Fatalf("status = %q, want ok", got.Status)
			}
			if got.ProbedVia != c.wantVia {
				t.Errorf("probed_via = %q, want %q", got.ProbedVia, c.wantVia)
			}
			if got.Version != c.wantVer {
				t.Errorf("version = %q, want %q", got.Version, c.wantVer)
			}
		})
	}
}

// TestNoCandidatePresent reports missing, not a crash or a guess.
func TestNoCandidatePresent(t *testing.T) {
	spec := runtimeSpec{name: "rustc", candidates: []string{"rustc"}, args: []string{"--version"}, parse: parseSemver}
	got := spec.run(context.Background(), fakeExec(nil))
	if got.Status != model.StatusMissing {
		t.Fatalf("status = %q, want missing", got.Status)
	}
	if got.Version != "" || got.ProbedVia != "" {
		t.Errorf("missing runtime should carry no version/probed_via, got %+v", got)
	}
}
