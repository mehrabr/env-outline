package probe

import (
	"context"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mehrabr/env-outline/internal/engine"
	"github.com/mehrabr/env-outline/internal/model"
)

// rawPort is one parsed listening socket before classification. owner is the
// process name when a backend (or privilege) exposed it, otherwise empty.
type rawPort struct {
	port  int
	proto string
	owner string
}

// portBackend is one way to list listening ports. They are tried in order; the
// first that runs without error wins, so the unprivileged path still produces
// output when a privileged backend is unavailable.
type portBackend struct {
	name  string
	args  []string
	parse func(string) []rawPort
}

func portBackends() []portBackend {
	return []portBackend{
		{name: "ss", args: []string{"-Htlnp"}, parse: parseSS},
		{name: "netstat", args: []string{"-an"}, parse: parseNetstat},
		{name: "lsof", args: []string{"-nP", "-iTCP", "-sTCP:LISTEN"}, parse: parseLsof},
	}
}

// Ports lists listening TCP ports under the timeout, trying each backend until
// one runs. The whole fallback chain is bounded by the engine task budget.
func Ports(timeout time.Duration) []model.Port {
	task := engine.Task[[]model.Port]{
		Run:       func(ctx context.Context) []model.Port { return probePorts(ctx, realExec) },
		OnTimeout: func() []model.Port { return []model.Port{} },
	}
	return engine.RunAll(timeout, []engine.Task[[]model.Port]{task})[0]
}

func probePorts(ctx context.Context, run execFunc) []model.Port {
	for _, b := range portBackends() {
		out, err := run(ctx, b.name, b.args...)
		if err != nil {
			continue // backend absent or refused; try the next
		}
		return assemblePorts(b.parse(out))
	}
	return []model.Port{}
}

// assemblePorts dedups by port+proto, attaches a service guess, classifies the
// status, and sorts by port so the output is deterministic.
func assemblePorts(raw []rawPort) []model.Port {
	seen := map[string]rawPort{}
	for _, r := range raw {
		key := r.proto + ":" + strconv.Itoa(r.port)
		// Prefer the variant that carries an owner.
		if prev, ok := seen[key]; !ok || (prev.owner == "" && r.owner != "") {
			seen[key] = r
		}
	}
	out := make([]model.Port, 0, len(seen))
	for _, r := range seen {
		status, owner := classifyPort(r.owner, guessService(r.port))
		out = append(out, model.Port{
			Port:   r.port,
			Proto:  r.proto,
			Guess:  guessService(r.port),
			Owner:  owner,
			Status: status,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Port < out[j].Port })
	return out
}

// classifyPort encodes the v0 rule: a known owner is ok; a listening port whose
// owner needs privilege we cannot get is denied; a port we can neither name nor
// attribute is unbound.
func classifyPort(owner string, guess *string) (model.Status, *string) {
	if owner != "" {
		o := owner
		return model.StatusOK, &o
	}
	if guess != nil {
		return model.StatusDenied, nil
	}
	return model.StatusUnbound, nil
}

// guessService maps a handful of well-known ports to a service name. Dev ports
// (8080, 3000, 8000) are intentionally absent so they surface as unbound rather
// than a misleading guess.
func guessService(port int) *string {
	known := map[int]string{
		22: "ssh", 25: "smtp", 53: "dns", 80: "http", 443: "https",
		3306: "mysql", 5432: "postgres", 6379: "redis", 5672: "rabbitmq",
		9200: "elasticsearch", 11211: "memcached", 27017: "mongodb",
	}
	if name, ok := known[port]; ok {
		return &name
	}
	return nil
}

var ssOwnerRe = regexp.MustCompile(`users:\(\("([^"]+)"`)

// parseSS handles `ss -Htlnp`. The optional users:(("name",...)) field is only
// present with privilege; without it the port is still listed, just ownerless.
func parseSS(out string) []rawPort {
	var ports []rawPort
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) < 4 {
			continue
		}
		port, ok := portFromAddr(f[3])
		if !ok {
			continue
		}
		owner := ""
		if m := ssOwnerRe.FindStringSubmatch(line); m != nil {
			owner = m[1]
		}
		ports = append(ports, rawPort{port: port, proto: "tcp", owner: owner})
	}
	return ports
}

// parseNetstat handles both the macOS form (`tcp4 ... 127.0.0.1.5432 ... LISTEN`)
// and the Linux form (`tcp ... 0.0.0.0:5432 ... LISTEN 123/postgres`).
func parseNetstat(out string) []rawPort {
	var ports []rawPort
	for _, line := range strings.Split(out, "\n") {
		if !strings.Contains(line, "LISTEN") {
			continue
		}
		f := strings.Fields(line)
		if len(f) < 4 || !strings.HasPrefix(f[0], "tcp") {
			continue
		}
		port, ok := portFromAddr(f[3])
		if !ok {
			continue
		}
		owner := ""
		// Linux netstat -p appends pid/name in the last column.
		if last := f[len(f)-1]; strings.Contains(last, "/") {
			owner = last[strings.IndexByte(last, '/')+1:]
		}
		ports = append(ports, rawPort{port: port, proto: "tcp", owner: owner})
	}
	return ports
}

var lsofPortRe = regexp.MustCompile(`:(\d+) \(LISTEN\)`)

// parseLsof handles `lsof -nP -iTCP -sTCP:LISTEN`, which exposes the owning
// command without root for the user's own processes.
func parseLsof(out string) []rawPort {
	var ports []rawPort
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) < 2 || f[0] == "COMMAND" {
			continue
		}
		m := lsofPortRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		port, _ := strconv.Atoi(m[1])
		ports = append(ports, rawPort{port: port, proto: "tcp", owner: f[0]})
	}
	return ports
}

// portFromAddr extracts the port from a local-address token. It handles
// ip:port (Linux/ss), ip.port (macOS netstat), and IPv6 forms like [::]:5432
// and ::1.5432.
func portFromAddr(addr string) (int, bool) {
	// Prefer the colon form when the tail is numeric (covers [::]:5432 too).
	if i := strings.LastIndexByte(addr, ':'); i >= 0 {
		if n, err := strconv.Atoi(addr[i+1:]); err == nil {
			return n, true
		}
	}
	if i := strings.LastIndexByte(addr, '.'); i >= 0 {
		if n, err := strconv.Atoi(addr[i+1:]); err == nil {
			return n, true
		}
	}
	return 0, false
}
