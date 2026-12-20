package main

// The builder guard's hook of the plugin, run as Claude Code runs it: the command of hooks.json, with `sh -c`,
// against a real engine and against engines that fail. A launch of the plugin's builder is denied when the engine
// is installed and fails to answer for it, and every other agent launches (builder-guard-fail-closed-2).

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/settings"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/workspec"
)

func pluginBuilderGuardHookCommand(t *testing.T) string {
	t.Helper()
	data, err := settings.PluginHooks()
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Hooks map[string][]struct {
			Hooks []struct{ Command string }
		}
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	var found []string
	for _, entry := range file.Hooks["PreToolUse"] {
		for _, h := range entry.Hooks {
			if strings.Contains(h.Command, settings.BuilderGuardIdentity) {
				found = append(found, h.Command)
			}
		}
	}
	if len(found) != 1 {
		t.Fatalf("%d commands of the plugin run the builder guard, want 1", len(found))
	}
	return found[0]
}

func TestThePluginsBuilderGuardHookDeniesTheBuilderWhenTheEngineFails(t *testing.T) {
	command := pluginBuilderGuardHookCommand(t)
	healthy := engineBinary(t)
	if _, err := exec.LookPath("timeout"); err != nil {
		t.Skipf("timeout unavailable: %v", err)
	}

	const (
		limit   = 5 * time.Second
		missing = ""
		exits1  = "#!/bin/sh\nexit 1\n"
		killed  = "#!/bin/sh\nkill -KILL $$\n"
		// Longer than the limit of the hook, and short enough that a hook with no limit leaves nothing behind.
		hangs     = "#!/bin/sh\nexec sleep 20\n"
		ignores   = "#!/bin/sh\ntrap '' TERM\nexec sleep 20\n"
		real      = "real"
		builder   = "trysm:builder"
		noUnit    = "Build it."
		validUnit = "Spec: docs/playbook/works/f/spec.md, U1"
	)
	ours := brand.Name + ":builder"
	if ours != builder {
		t.Fatalf("the plugin's builder is %q", ours)
	}

	cases := []struct {
		name, agent, prompt, engine string
		// denied is a part of the reason of the denial; empty means the launch is allowed.
		denied string
		// noTimeout runs the hook with a PATH that holds what it uses but no `timeout`.
		noTimeout bool
	}{
		{"builder, no unit, healthy", builder, noUnit, real, workspec.Message(workspec.ReasonNoCitation), false},
		{"builder, no unit, missing", builder, noUnit, missing, "", false},
		{"builder, no unit, exits 1", builder, noUnit, exits1, "failed with exit status 1", false},
		{"builder, no unit, killed", builder, noUnit, killed, "failed with exit status 137", false},
		{"builder, no unit, hangs", builder, noUnit, hangs, "did not answer in 5 seconds", false},
		{"builder, no unit, hangs and ignores TERM", builder, noUnit, ignores, "failed with exit status 137", false},
		{"builder, valid unit, healthy", builder, validUnit, real, "", false},
		{"builder, valid unit, exits 1", builder, validUnit, exits1, "This is not a problem with the spec", false},
		{"Explore, healthy", "Explore", noUnit, real, "", false},
		{"Explore, missing", "Explore", noUnit, missing, "", false},
		{"Explore, exits 1", "Explore", noUnit, exits1, "", false},
		{"Explore, hangs", "Explore", noUnit, hangs, "", false},
		{"the user's builder, exits 1", "builder", noUnit, exits1, "", false},
		{"another plugin's builder, exits 1", "other:builder", noUnit, exits1, "", false},
		{"another agent of the plugin, exits 1", brand.Name + ":reviewer", noUnit, exits1, "", false},
		{"a prompt that names the builder, exits 1", "Explore", `the call holds "subagent_type":"trysm:builder"`, exits1, "", false},
		{"builder, no unit, healthy, no timeout command", builder, noUnit, real, workspec.Message(workspec.ReasonNoCitation), true},
		{"builder, valid unit, healthy, no timeout command", builder, validUnit, real, "", true},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			root := fixtureRepo(t, "repo")
			spec := filepath.Join(root, "docs", "playbook", "works", "f", "spec.md")
			if err := os.MkdirAll(filepath.Dir(spec), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(spec, []byte(bgSpec), 0o644); err != nil {
				t.Fatal(err)
			}
			data := t.TempDir()
			if err := os.MkdirAll(filepath.Join(data, "bin"), 0o755); err != nil {
				t.Fatal(err)
			}
			engine := filepath.Join(data, "bin", brand.EngineBinaryName)
			switch c.engine {
			case missing:
			case real:
				if err := os.Symlink(healthy, engine); err != nil {
					t.Fatal(err)
				}
			default:
				if err := os.WriteFile(engine, []byte(c.engine), 0o755); err != nil {
					t.Fatal(err)
				}
			}

			path := os.Getenv("PATH")
			if c.noTimeout {
				path = t.TempDir()
				for _, tool := range []string{"cat", "grep"} {
					found, err := exec.LookPath(tool)
					if err != nil {
						t.Fatal(err)
					}
					if err := os.Symlink(found, filepath.Join(path, tool)); err != nil {
						t.Fatal(err)
					}
				}
			}

			ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, "sh", "-c", command)
			cmd.WaitDelay = time.Second
			cmd.Env = []string{
				"PATH=" + path,
				"HOME=" + t.TempDir(),
				"GIT_SSH_COMMAND=false",
				"CLAUDE_PLUGIN_DATA=" + data,
				"CLAUDE_PLUGIN_ROOT=" + t.TempDir(),
			}
			cmd.Stdin = strings.NewReader(bgCall(t, root, c.agent, c.prompt))
			var stdout, stderr strings.Builder
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			start := time.Now()
			if err := cmd.Run(); err != nil {
				t.Fatalf("the hook ended with %v, want exit 0\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
			}
			if took := time.Since(start); took > limit+2*time.Second {
				t.Errorf("the hook took %s, want at most %s", took, limit+2*time.Second)
			}
			if c.denied == "" {
				if stdout.String() != "" {
					t.Fatalf("the hook printed %q, want nothing", stdout.String())
				}
				return
			}
			var reply struct {
				HookSpecificOutput struct {
					HookEventName, PermissionDecision, PermissionDecisionReason string
				}
			}
			if err := json.Unmarshal([]byte(stdout.String()), &reply); err != nil {
				t.Fatalf("the hook printed %q, want one JSON object: %v", stdout.String(), err)
			}
			got := reply.HookSpecificOutput
			if got.HookEventName != "PreToolUse" || got.PermissionDecision != "deny" || !strings.Contains(got.PermissionDecisionReason, c.denied) {
				t.Fatalf("the hook answered %+v, want a PreToolUse deny whose reason holds %q", got, c.denied)
			}
			saysCouldNotRun := strings.Contains(got.PermissionDecisionReason, "the guard could not run")
			if saysCouldNotRun != (c.engine != real) {
				t.Errorf("reason = %q: says the guard could not run = %v, want %v", got.PermissionDecisionReason, saysCouldNotRun, c.engine != real)
			}
		})
	}
}
