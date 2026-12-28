package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

// The example script against the installed codex, with no account. Run it with
// no network but loopback:
//
//	CODEX_SIM_LIVE=1 bwrap --unshare-net --dev-bind / / -- go test -run Live -v .
func TestLiveExampleScript(t *testing.T) {
	if os.Getenv("CODEX_SIM_LIVE") == "" {
		t.Skip("not run: set CODEX_SIM_LIVE=1 to drive the installed codex")
	}
	if _, err := exec.LookPath("codex"); err != nil {
		t.Skip("not run: codex is not installed")
	}
	outside := func(name string) bool { return name != "lo" }
	if interfaces := interfaceNames(); slices.ContainsFunc(interfaces, outside) {
		t.Fatalf("this machine has a network (%v): run the test under bwrap --unshare-net", interfaces)
	}
	r, err := run(context.Background(), options{
		Script: "testdata/approvals.json", Out: filepath.Join(t.TempDir(), "out"),
		Timeout: time.Minute, Settle: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !r.OK {
		t.Fatalf("failures: %q", r.Failures)
	}
	var decisions []string
	for _, a := range r.Approvals {
		decisions = append(decisions, a.Decision+" "+string(a.Response))
	}
	if want := []string{`accept {"decision":"accept"}`, `refuse {"decision":"decline"}`}; !reflect.DeepEqual(decisions, want) {
		t.Errorf("approvals = %q, want %q", decisions, want)
	}
	// The effect: the accepted command wrote its file, the refused one did not.
	if !reflect.DeepEqual(r.WorkFiles, []string{"marker-accepted"}) {
		t.Errorf("work files = %q, want only marker-accepted", r.WorkFiles)
	}
}
