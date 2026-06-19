package render

import (
	"fmt"
	"sort"
	"strings"

	"github.com/mehrabr/env-outline/internal/model"
)

// Human renders the document as the default human view. It is a pure projection
// of the same struct JSON uses: it reads only what is already in the document
// and probes nothing, which is what structurally keeps the two outputs in sync.
func Human(doc model.Document) string {
	var b strings.Builder

	priv := "no"
	if doc.Privileged {
		priv = "yes"
	}
	fmt.Fprintf(&b, "as_of: %s   platform: %s   privileged: %s\n", doc.AsOf, doc.Platform, priv)

	if len(doc.Runtimes) > 0 {
		b.WriteString("\nruntimes:\n")
		w := nameWidth(runtimeNames(doc.Runtimes))
		for _, r := range doc.Runtimes {
			b.WriteString("  " + pad(r.Name, w))
			if r.Status == model.StatusOK {
				b.WriteString("  " + r.Version)
				if r.ProbedVia != "" {
					b.WriteString("   via " + r.ProbedVia)
				}
				if extra := formatExtra(r.Extra); extra != "" {
					b.WriteString("   " + extra)
				}
			} else {
				b.WriteString("  " + string(r.Status))
			}
			b.WriteByte('\n')
		}
	}

	if len(doc.Ports) > 0 {
		b.WriteString("\nservices / ports (listening):\n")
		for _, p := range doc.Ports {
			fmt.Fprintf(&b, "  :%d  %s\n", p.Port, portLabel(p))
		}
	}

	if doc.Env != nil {
		b.WriteString("\nenv (project-relative):\n")
		b.WriteString("  safe:        " + formatSafe(doc.Env.Safe) + "\n")
		b.WriteString("  sensitive:   " + formatSensitive(doc.Env.Sensitive) + "\n")
		if m := doc.Env.Manifest; m != nil {
			line := fmt.Sprintf("%s -> %d declared, %d present", m.Source, m.Declared, m.Present)
			if len(m.Missing) > 0 {
				line += ", MISSING: " + strings.Join(m.Missing, " ")
			}
			b.WriteString("  manifest:    " + line + "\n")
		}
	}

	if doc.Tools != nil {
		b.WriteString("\ntools:\n")
		b.WriteString("  present:  " + formatPresent(doc.Tools.Present) + "\n")
		b.WriteString("  missing:  " + strings.Join(doc.Tools.Missing, "  ") + "\n")
	}

	if len(doc.Caveats) > 0 {
		b.WriteString("\ncaveats:\n")
		for _, c := range doc.Caveats {
			b.WriteString("  - " + c + "\n")
		}
	}

	return b.String()
}

func runtimeNames(rs []model.Runtime) []string {
	names := make([]string, len(rs))
	for i, r := range rs {
		names[i] = r.Name
	}
	return names
}

func nameWidth(names []string) int {
	w := 0
	for _, n := range names {
		if len(n) > w {
			w = len(n)
		}
	}
	return w
}

func pad(s string, w int) string {
	if len(s) >= w {
		return s
	}
	return s + strings.Repeat(" ", w-len(s))
}

// formatExtra renders the extra map in sorted key order so the line is stable.
func formatExtra(extra map[string]string) string {
	if len(extra) == 0 {
		return ""
	}
	keys := make([]string, 0, len(extra))
	for k := range extra {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = k + ": " + extra[k]
	}
	return "(" + strings.Join(parts, ", ") + ")"
}

func portLabel(p model.Port) string {
	switch p.Status {
	case model.StatusOK:
		if p.Guess != nil {
			return *p.Guess
		}
		return "(unidentified)"
	case model.StatusDenied:
		label := "(unidentified)"
		if p.Guess != nil {
			label = *p.Guess
		}
		return label + "    (owner hidden — run with sudo)"
	default:
		return "status: " + string(p.Status)
	}
}

func formatSafe(safe []model.SafeVar) string {
	if len(safe) == 0 {
		return "(none)"
	}
	parts := make([]string, len(safe))
	for i, v := range safe {
		parts[i] = v.Name + "=" + v.Value
	}
	return strings.Join(parts, "  ")
}

func formatSensitive(sens []model.SensitiveVar) string {
	if len(sens) == 0 {
		return "(none)"
	}
	parts := make([]string, len(sens))
	for i, v := range sens {
		parts[i] = fmt.Sprintf("%s (present, %d chars)", v.Name, v.Length)
	}
	return strings.Join(parts, "  ")
}

func formatPresent(present []model.Tool) string {
	if len(present) == 0 {
		return "(none)"
	}
	parts := make([]string, len(present))
	for i, t := range present {
		if t.ProbedVia != "" && t.ProbedVia != t.Name {
			parts[i] = t.Name + " (via " + t.ProbedVia + ")"
		} else {
			parts[i] = t.Name
		}
	}
	return strings.Join(parts, "  ")
}
