package probe

import (
	"errors"
	"reflect"
	"testing"

	"github.com/mehrabr/env-outline/internal/model"
)

func fakeLook(present map[string]bool) lookFunc {
	return func(name string) (string, error) {
		if present[name] {
			return "/usr/bin/" + name, nil
		}
		return "", errors.New("not found")
	}
}

func TestToolPresentRecordsProbedVia(t *testing.T) {
	spec := toolSpec{name: "git", candidates: []string{"git"}}
	got := spec.run(fakeLook(map[string]bool{"git": true}))
	if !got.present || got.probedVia != "git" {
		t.Fatalf("got %+v, want present via git", got)
	}
}

// TestPodmanAnswersForDocker is the rename the axis exists for: docker is
// absent but podman is on PATH, so the tool is present, probed via podman.
func TestPodmanAnswersForDocker(t *testing.T) {
	spec := toolSpec{name: "docker", candidates: []string{"docker", "podman"}}
	got := spec.run(fakeLook(map[string]bool{"podman": true}))
	if !got.present || got.probedVia != "podman" {
		t.Fatalf("got %+v, want present via podman", got)
	}
}

func TestToolMissing(t *testing.T) {
	spec := toolSpec{name: "terraform", candidates: []string{"terraform"}}
	got := spec.run(fakeLook(nil))
	if got.present {
		t.Fatalf("got %+v, want missing", got)
	}
}

// TestAssembleTools checks the present/missing split keeps catalog order and
// puts probed_via only on present entries.
func TestAssembleTools(t *testing.T) {
	results := []toolResult{
		{name: "git", probedVia: "git", present: true},
		{name: "docker", probedVia: "podman", present: true},
		{name: "gh"},
		{name: "terraform"},
	}
	got := assembleTools(results)
	want := model.Tools{
		Present: []model.Tool{
			{Name: "git", ProbedVia: "git"},
			{Name: "docker", ProbedVia: "podman"},
		},
		Missing: []string{"gh", "terraform"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("assembleTools = %+v, want %+v", got, want)
	}
}
