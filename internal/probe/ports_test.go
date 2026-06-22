package probe

import (
	"context"
	"errors"
	"testing"

	"github.com/mehrabr/env-outline/internal/model"
)

func findPort(ports []model.Port, n int) (model.Port, bool) {
	for _, p := range ports {
		if p.Port == n {
			return p, true
		}
	}
	return model.Port{}, false
}

func ownerOf(p model.Port) string {
	if p.Owner == nil {
		return ""
	}
	return *p.Owner
}

// TestParseSSPrivileged: with the users:() field present, owners are known and
// the ports come back ok.
func TestParseSSPrivileged(t *testing.T) {
	out := `LISTEN 0 4096 0.0.0.0:5432 0.0.0.0:* users:(("postgres",pid=99,fd=7))
LISTEN 0 511 [::]:6379 [::]:* users:(("redis-server",pid=50,fd=6))`
	ports := assemblePorts(parseSS(out))

	pg, ok := findPort(ports, 5432)
	if !ok || pg.Status != model.StatusOK || ownerOf(pg) != "postgres" {
		t.Fatalf("5432 = %+v, want ok owner postgres", pg)
	}
	redis, ok := findPort(ports, 6379)
	if !ok || redis.Status != model.StatusOK || ownerOf(redis) != "redis-server" {
		t.Fatalf("6379 = %+v, want ok owner redis-server", redis)
	}
}

// TestParseSSUnprivileged: no owner field. Known ports become denied (owner
// hidden), unknown ports become unbound -- and output is still useful.
func TestParseSSUnprivileged(t *testing.T) {
	out := `LISTEN 0 4096 0.0.0.0:5432 0.0.0.0:*
LISTEN 0 128 127.0.0.1:8080 0.0.0.0:*`
	ports := assemblePorts(parseSS(out))

	pg, ok := findPort(ports, 5432)
	if !ok || pg.Status != model.StatusDenied || pg.Guess == nil || *pg.Guess != "postgres" {
		t.Fatalf("5432 = %+v, want denied guess postgres", pg)
	}
	dev, ok := findPort(ports, 8080)
	if !ok || dev.Status != model.StatusUnbound || dev.Guess != nil {
		t.Fatalf("8080 = %+v, want unbound no guess", dev)
	}
}

func TestParseNetstatMacOS(t *testing.T) {
	out := `tcp4  0  0  127.0.0.1.5432  *.*  LISTEN
tcp6  0  0  ::1.6379          *.*  LISTEN
udp4  0  0  *.5353            *.*`
	ports := assemblePorts(parseNetstat(out))
	if _, ok := findPort(ports, 5432); !ok {
		t.Error("missing 5432 from macos netstat")
	}
	if _, ok := findPort(ports, 6379); !ok {
		t.Error("missing 6379 from macos netstat")
	}
	if _, ok := findPort(ports, 5353); ok {
		t.Error("udp line should not appear in tcp listing")
	}
}

func TestParseNetstatLinux(t *testing.T) {
	out := `tcp  0  0  0.0.0.0:5432  0.0.0.0:*  LISTEN  99/postgres`
	ports := assemblePorts(parseNetstat(out))
	pg, ok := findPort(ports, 5432)
	if !ok || pg.Status != model.StatusOK || ownerOf(pg) != "postgres" {
		t.Fatalf("5432 = %+v, want ok owner postgres", pg)
	}
}

func TestParseLsof(t *testing.T) {
	out := `COMMAND   PID USER   FD   TYPE DEVICE SIZE/OFF NODE NAME
postgres   99 user    7u  IPv4 0x123      0t0  TCP *:5432 (LISTEN)
redis-ser  50 user    6u  IPv6 0x456      0t0  TCP 127.0.0.1:6379 (LISTEN)`
	ports := assemblePorts(parseLsof(out))
	pg, ok := findPort(ports, 5432)
	if !ok || ownerOf(pg) != "postgres" || pg.Status != model.StatusOK {
		t.Fatalf("5432 = %+v, want ok owner postgres", pg)
	}
}

// TestDedupPrefersOwner: the same port seen with and without an owner collapses
// to one entry that keeps the owner.
func TestDedupPrefersOwner(t *testing.T) {
	raw := []rawPort{
		{port: 5432, proto: "tcp", owner: ""},
		{port: 5432, proto: "tcp", owner: "postgres"},
	}
	ports := assemblePorts(raw)
	if len(ports) != 1 {
		t.Fatalf("got %d ports, want 1 after dedup", len(ports))
	}
	if ownerOf(ports[0]) != "postgres" {
		t.Fatalf("dedup dropped the owner: %+v", ports[0])
	}
}

// TestNoBackendNoHang: when every backend errors (absent), the probe returns an
// empty list rather than hanging or panicking.
func TestNoBackendNoHang(t *testing.T) {
	allMissing := func(ctx context.Context, name string, args ...string) (string, error) {
		return "", errors.New("not found")
	}
	got := probePorts(context.Background(), allMissing)
	if len(got) != 0 {
		t.Fatalf("expected empty result, got %+v", got)
	}
}

// TestBackendFallback: ss is absent, netstat answers.
func TestBackendFallback(t *testing.T) {
	exec := func(ctx context.Context, name string, args ...string) (string, error) {
		if name == "netstat" {
			return "tcp4 0 0 127.0.0.1.6379 *.* LISTEN", nil
		}
		return "", errors.New("not found")
	}
	got := probePorts(context.Background(), exec)
	if _, ok := findPort(got, 6379); !ok {
		t.Fatalf("fallback to netstat failed: %+v", got)
	}
}
