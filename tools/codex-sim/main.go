// Command codex-sim drives a session of the installed Codex with a scripted
// model, or with that of an account, and records it. See README.md.
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"syscall"
	"time"
)

const usage = "usage: codex-sim run -script <file.json> -out <dir> [flags]"

// boundEnv tells a command with -real that it already runs under the bwrap
// that ends Codex with it.
const boundEnv = "CODEX_SIM_BOUND"

// system is what the command asks of the machine before it runs a session.
type system struct {
	interfaces func() []string
	lookPath   func(string) (string, error)
	self       func() (string, error)
	try        func(argv []string) error // runs a command to see whether it works
	replace    func(path string, argv, env []string) error
}

func main() {
	os.Exit(command(os.Args[1:], os.Stdout, os.Stderr, system{
		interfaces: interfaceNames, lookPath: exec.LookPath, self: os.Executable, try: try, replace: syscall.Exec,
	}))
}

// underBwrap replaces this process with the same command in a namespace of
// processes that ends with the process that was started, and with the flags of
// bwrap given. It only returns when it cannot.
func underBwrap(args []string, sys system, env []string, flags ...string) error {
	bwrap, err := sys.lookPath("bwrap")
	if err != nil {
		return err
	}
	self, err := sys.self()
	if err != nil {
		return err
	}
	// Whoever ends the process it started ends bwrap, and with it the namespace
	// of processes that holds the simulator and its session.
	namespace := append(append([]string{bwrap}, flags...), "--die-with-parent", "--unshare-pid", "--dev-bind", "/", "/", "--proc", "/proc", "--")
	// Once replaced, a bwrap that fails would exit as a failed run does.
	if err := sys.try(append(slices.Clone(namespace), self, "version")); err != nil {
		return err
	}
	argv := append(append([]string{"bwrap"}, namespace[1:]...), self)
	return sys.replace(bwrap, append(argv, args...), env)
}

// try runs a command and gives its own words when it fails.
func try(argv []string) error {
	out, err := exec.Command(argv[0], argv[1:]...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, bytes.TrimSpace(out))
	}
	return nil
}

// command returns 0 for a session that went as the script says, 1 for one that
// did not and 2 when no session started.
func command(args []string, stdout, stderr io.Writer, sys system) int {
	var o options
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.StringVar(&o.Script, "script", "", "the script to run")
	flags.StringVar(&o.Out, "out", "", "the folder of the record")
	flags.StringVar(&o.Codex, "codex", "", "the codex command (default: the one on PATH)")
	flags.StringVar(&o.Home, "home", "", "a HOME you prepared (default: an empty temporary one)")
	flags.StringVar(&o.CodexHome, "codex-home", "", "a CODEX_HOME you prepared (default: an empty temporary one)")
	flags.StringVar(&o.Work, "work", "", "the working folder of the session (default: a new git repository)")
	flags.BoolVar(&o.Keep, "keep", false, "keep the temporary folders of the session")
	flags.BoolVar(&o.Real, "real", false, "leave the model to the account of -codex-home, over the network")
	flags.DurationVar(&o.Timeout, "timeout", 2*time.Minute, "limit of the whole session")
	flags.DurationVar(&o.Settle, "settle", time.Second, "quiet time that ends a turn once no thread is working")
	allowNetwork := flags.Bool("allow-network", false, "run where there is a network besides loopback")
	if len(args) == 1 && args[0] == "version" {
		fmt.Fprintln(stdout, "codex-sim")
		return 0
	}
	if len(args) == 0 || args[0] != "run" || flags.Parse(args[1:]) != nil || flags.NArg() > 0 || o.Script == "" || o.Out == "" {
		fmt.Fprintln(stderr, usage)
		return 2
	}

	// A real account needs the network. Its Codex must not outlive a command
	// that was killed, so it runs under bwrap too.
	if o.Real && os.Getenv(boundEnv) == "" {
		err := underBwrap(args, sys, append(os.Environ(), boundEnv+"=1"))
		fmt.Fprintf(stderr, "codex-sim: -real needs a bwrap that ends Codex with this command (bwrap: %v)\n", err)
		return 2
	}

	// Codex looks up hosts of its own at startup, so the whole command moves to
	// a network namespace that only has loopback.
	outside := func(name string) bool { return name != "lo" }
	if !o.Real && !*allowNetwork && slices.ContainsFunc(sys.interfaces(), outside) {
		err := underBwrap(args, sys, os.Environ(), "--unshare-net")
		fmt.Fprintf(stderr, "codex-sim: this machine has a network and it could not be left (bwrap: %v); -allow-network runs with it\n", err)
		return 2
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	rec, err := run(ctx, o)
	if err != nil {
		fmt.Fprintln(stderr, "codex-sim:", err)
		return 2
	}
	where := filepath.Join(o.Out, recordFile)
	if !rec.OK {
		for _, failure := range rec.Failures {
			fmt.Fprintln(stderr, "codex-sim:", failure)
		}
		fmt.Fprintln(stderr, "codex-sim: the run failed; record in", where)
		return 1
	}
	fmt.Fprintf(stdout, "codex-sim: the run passed (%d requests, %d approvals); record in %s\n", rec.Requests, len(rec.Approvals), where)
	return 0
}
