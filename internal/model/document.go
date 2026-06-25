// Package model defines the typed snapshot document. The struct mirrors
// schema/schema.json one-to-one; the renderer is the only thing that turns it
// into bytes, so JSON and human output can never drift.
package model

import "time"

// SchemaVersion is the frozen contract version. Bumping it is a breaking change.
// 0.4 dropped the redundant `present` field from sensitive entries.
const SchemaVersion = "0.4"

// Clock is the time source for as_of. The live path uses time.Now; tests pin it
// to keep golden output deterministic.
var Clock = time.Now

// Stamp returns the as_of timestamp in RFC3339, drawn from the injectable Clock.
func Stamp() string {
	return Clock().Format(time.RFC3339)
}

// Status is the per-entry outcome. Values are lowercase and fixed; agents
// branch on them, so they are part of the contract.
type Status string

const (
	StatusOK          Status = "ok"          // probe succeeded, data present
	StatusMissing     Status = "missing"     // probe ran, thing not present
	StatusTimeout     Status = "timeout"     // probe exceeded its budget
	StatusDenied      Status = "denied"      // needs higher privilege
	StatusPartial     Status = "partial"     // some data, some withheld
	StatusUnsupported Status = "unsupported" // platform has no probe for this
	StatusUnbound     Status = "unbound"     // listening but nothing identifiable behind it
)

// Document is one snapshot of the machine at a point in time. Field order here
// is the JSON key order; do not reorder without updating the goldens.
type Document struct {
	SchemaVersion string    `json:"schema_version"`
	AsOf          string    `json:"as_of"`
	Platform      string    `json:"platform"`
	Privileged    bool      `json:"privileged"`
	Runtimes      []Runtime `json:"runtimes"`
	Ports         []Port    `json:"ports"`
	Env           *Env      `json:"env,omitempty"`
	Tools         *Tools    `json:"tools,omitempty"`
	Caveats       []string  `json:"caveats,omitempty"`
}

// Runtime is one language runtime or interpreter.
type Runtime struct {
	Name      string            `json:"name"`
	Version   string            `json:"version,omitempty"`
	Status    Status            `json:"status"`
	ProbedVia string            `json:"probed_via,omitempty"`
	Extra     map[string]string `json:"extra,omitempty"`
}

// Port is one listening socket. Guess and Owner are nullable on purpose: a null
// owner (privilege denied) is a different fact than an absent field.
type Port struct {
	Port   int     `json:"port"`
	Proto  string  `json:"proto"`
	Guess  *string `json:"guess"`
	Owner  *string `json:"owner"`
	Status Status  `json:"status"`
}

// Env is the project-relative environment view. It never carries an unknown
// tier in v0 output; only safe values, sensitive presence, and a manifest diff.
type Env struct {
	Safe      []SafeVar      `json:"safe"`
	Sensitive []SensitiveVar `json:"sensitive"`
	Manifest  *Manifest      `json:"manifest,omitempty"`
}

// SafeVar is an allowlisted variable whose value is non-sensitive.
type SafeVar struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// SensitiveVar is a denylisted variable. Value never leaves the process; only
// length does. Appearing in the sensitive list is itself the presence signal, so
// no explicit `present` field is carried.
type SensitiveVar struct {
	Name   string `json:"name"`
	Length int    `json:"length"`
}

// Manifest is the declared-vs-present set operation over project-public keys.
type Manifest struct {
	Source   string   `json:"source"`
	Declared int      `json:"declared"`
	Present  int      `json:"present"`
	Missing  []string `json:"missing"`
}

// Tools is the present/missing split over a curated default tool set.
type Tools struct {
	Present []Tool   `json:"present"`
	Missing []string `json:"missing"`
}

// Tool is one present tool and the invocation that found it.
type Tool struct {
	Name      string `json:"name"`
	ProbedVia string `json:"probed_via,omitempty"`
}
