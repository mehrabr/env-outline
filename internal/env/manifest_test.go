package env

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestParseDotenvKeys(t *testing.T) {
	content := `# database
DATABASE_URL=postgres://localhost/db
PORT=8080
export STRIPE_WEBHOOK_SECRET=
# a comment

BARE_KEY
1INVALID=x
`
	got := parseDotenvKeys(content)
	want := []string{"DATABASE_URL", "PORT", "STRIPE_WEBHOOK_SECRET", "BARE_KEY"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseDotenvKeys = %v, want %v", got, want)
	}
}

func TestParseComposeListForm(t *testing.T) {
	content := `services:
  web:
    image: app
    environment:
      - DATABASE_URL=postgres://db
      - REDIS_URL
    ports:
      - "8080:8080"
  worker:
    environment:
      - QUEUE_URL=amqp://q
`
	got := parseComposeEnvKeys(content)
	want := []string{"DATABASE_URL", "REDIS_URL", "QUEUE_URL"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("compose list form = %v, want %v", got, want)
	}
}

func TestParseComposeMapForm(t *testing.T) {
	content := `services:
  web:
    environment:
      DATABASE_URL: postgres://db
      LOG_LEVEL: info
    image: app
`
	got := parseComposeEnvKeys(content)
	want := []string{"DATABASE_URL", "LOG_LEVEL"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("compose map form = %v, want %v", got, want)
	}
}

// TestManifestDiffDotenv exercises the whole set operation from an .env.example.
func TestManifestDiffDotenv(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, ".env.example", "DATABASE_URL=\nPORT=\nSTRIPE_WEBHOOK_SECRET=\n")
	environ := []string{"DATABASE_URL=x", "PORT=8080"}

	m := ManifestDiff(environ, dir, "")
	if m == nil {
		t.Fatal("expected a manifest")
	}
	if m.Source != ".env.example" || m.Declared != 3 || m.Present != 2 {
		t.Fatalf("manifest = %+v", m)
	}
	if !reflect.DeepEqual(m.Missing, []string{"STRIPE_WEBHOOK_SECRET"}) {
		t.Fatalf("missing = %v, want [STRIPE_WEBHOOK_SECRET]", m.Missing)
	}
}

// TestManifestDiffOnlyReportsDeclared proves the diff never reports a present
// env var that the project did not declare -- it stays project-public.
func TestManifestDiffOnlyReportsDeclared(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, ".env.example", "DECLARED_ONE=\n")
	environ := []string{"DECLARED_ONE=x", "SECRET_TOKEN=leak", "RANDOM=y"}

	m := ManifestDiff(environ, dir, "")
	if m.Declared != 1 || m.Present != 1 || len(m.Missing) != 0 {
		t.Fatalf("manifest leaked non-declared names: %+v", m)
	}
}

func TestManifestPrefersExampleOverCompose(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, ".env.example", "FROM_DOTENV=\n")
	writeFile(t, dir, "docker-compose.yml", "services:\n  web:\n    environment:\n      - FROM_COMPOSE=\n")
	m := ManifestDiff(nil, dir, "")
	if m.Source != ".env.example" {
		t.Fatalf("source = %q, want .env.example", m.Source)
	}
}

func TestManifestExplicitPath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "needs.env")
	writeFile(t, dir, "needs.env", "ALPHA=\nBETA=\n")
	m := ManifestDiff([]string{"ALPHA=1"}, dir, path)
	if m == nil || m.Source != path || m.Declared != 2 || m.Present != 1 {
		t.Fatalf("explicit manifest = %+v", m)
	}
}

func TestManifestNoneFound(t *testing.T) {
	if m := ManifestDiff(nil, t.TempDir(), ""); m != nil {
		t.Fatalf("expected nil manifest, got %+v", m)
	}
}
