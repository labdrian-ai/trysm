package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type host struct {
	interfaces []string
	bwrap      string
	tryErr     error
	replaced   []string
	env        []string
}

func (h *host) system() system {
	return system{
		interfaces: func() []string { return h.interfaces },
		lookPath: func(string) (string, error) {
			if h.bwrap == "" {
				return "", errors.New("not found")
			}
			return h.bwrap, nil
		},
		self: func() (string, error) { return "/x/codex-sim", nil },
		try:  func([]string) error { return h.tryErr },
		replace: func(path string, argv, env []string) error {
			h.replaced, h.env = append([]string{path}, argv...), env
			return errors.New("not replaced in a test")
		},
	}
}

func invoke(t *testing.T, h *host, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr strings.Builder
	code := command(args, &stdout, &stderr, h.system())
	return code, stdout.String(), stderr.String()
}

func TestCommandExitCodes(t *testing.T) {
	passing := newSandbox(t, scriptOf(done, ""))
	failing := newSandbox(t, scriptOf(done+","+done, ""))
	malformed := newSandbox(t, `{}`)
	h := &host{interfaces: []string{"lo"}}
	args := func(s *sandbox) []string {
		return []string{"run", "-script", s.options.Script, "-out", s.options.Out, "-codex", s.options.Codex}
	}

	if code, out, errOut := invoke(t, h, args(passing)...); code != 0 || !strings.Contains(out, "passed") || !strings.Contains(out, filepath.Join(passing.options.Out, "record.json")) {
		t.Errorf("passing: code %d, stdout %q, stderr %q", code, out, errOut)
	}
	if code, _, errOut := invoke(t, h, args(failing)...); code != 1 || !strings.Contains(errOut, "response 2 of thread main was not used") {
		t.Errorf("failing: code %d, stderr %q", code, errOut)
	}
	if code, _, errOut := invoke(t, h, args(malformed)...); code != 2 || !strings.Contains(errOut, "no turns") {
		t.Errorf("malformed: code %d, stderr %q", code, errOut)
	}
	// The command that shows that a bwrap works.
	if code, out, errOut := invoke(t, h, "version"); code != 0 || out != "codex-sim\n" {
		t.Errorf("version: code %d, stdout %q, stderr %q", code, out, errOut)
	}
	for _, bad := range [][]string{{}, {"walk"}, {"run"}, {"run", "-script", "x"}, {"run", "-nope"}} {
		if code, _, errOut := invoke(t, h, bad...); code != 2 || !strings.Contains(errOut, "usage") {
			t.Errorf("%q: code %d, stderr %q", bad, code, errOut)
		}
	}
	if h.replaced != nil {
		t.Errorf("replaced with %q on a host with only loopback", h.replaced)
	}
}

func TestCommandLeavesTheNetworkFirst(t *testing.T) {
	s := newSandbox(t, scriptOf(done, ""))
	args := []string{"run", "-script", s.options.Script, "-out", s.options.Out, "-codex", s.options.Codex}
	notStarted := func() {
		t.Helper()
		if _, err := os.Stat(s.started); !os.IsNotExist(err) {
			t.Error("codex was started with a network")
		}
	}

	h := &host{interfaces: []string{"lo", "eth0"}, bwrap: "/usr/bin/bwrap"}
	code, _, _ := invoke(t, h, args...)
	want := append([]string{"/usr/bin/bwrap", "bwrap", "--unshare-net", "--die-with-parent", "--unshare-pid",
		"--dev-bind", "/", "/", "--proc", "/proc", "--", "/x/codex-sim"}, args...)
	if code != 2 || !reflect.DeepEqual(h.replaced, want) {
		t.Errorf("code %d, replaced with %q, want %q", code, h.replaced, want)
	}
	notStarted()

	broken := &host{interfaces: []string{"lo", "eth0"}, bwrap: "/usr/bin/bwrap", tryErr: errors.New("loopback: not permitted")}
	code, _, brokenOut := invoke(t, broken, args...)
	if code != 2 || broken.replaced != nil || !strings.Contains(brokenOut, "loopback: not permitted") {
		t.Errorf("bwrap that does not work: code %d, replaced with %q, stderr %q", code, broken.replaced, brokenOut)
	}
	notStarted()

	code, _, errOut := invoke(t, &host{interfaces: []string{"lo", "eth0"}}, args...)
	if code != 2 || !strings.Contains(errOut, "-allow-network") {
		t.Errorf("no bwrap: code %d, stderr %q", code, errOut)
	}
	notStarted()

	if code, _, errOut := invoke(t, &host{interfaces: []string{"lo", "eth0"}}, append(args, "-allow-network")...); code != 0 {
		t.Errorf("allowed: code %d, stderr %q", code, errOut)
	}
}
