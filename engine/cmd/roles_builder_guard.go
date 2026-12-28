package main

// roles subcommand, verb 'builder-guard': the PreToolUse hook on an agent launch, the Agent tool of Claude Code
// or a spawn_agent tool, that denies launching the `builder` agent when its brief does not cite a
// unit of a work spec (<wiki>/works/<work>/spec.md; the builder never designs). It is an internal hook command,
// not one a person runs: the program starts it, hands it the tool call as JSON on stdin, and reads what it
// prints.
//
// The decision is engine/workspec's, a pure function of the brief and the work spec; this file only
// reads stdin (bounded by hookwire.MaxAgentCallBytes), has hookwire read it into a call, hands the brief of
// a builder launch to the use case of engine/workspec/app, and has hookwire write the answer. It is a speed
// bump against building what nobody defined, not a security boundary. The launch is not held to a workflow
// (playbook-v5-convergence-27).
//
// The contract with the program is the approve guard's (skills guard-hook):
//
//   - stdout is empty, or exactly one JSON object: to deny, {"hookSpecificOutput":{"hookEventName":
//     "PreToolUse","permissionDecision":"deny","permissionDecisionReason":"..."}}; to allow a builder launch by
//     spawn_agent whose brief cannot be read, a systemMessage that warns of it (trysm-codex-8); and to allow any
//     other, nothing. It never prints permissionDecision "allow", which would bypass the normal permission flow.
//   - The exit code is 0 always, except 1 for a command line that is not understood. A denial is the JSON
//     above with exit 0; it is never exit 2.
//
// It fails closed for the builder and open for the rest. Once the call is decoded and the role of its
// agent (agentRole, or pluginAgentRole with --plugin, over calledAgent) is exactly "builder", every failure
// denies: a spec that cannot be read, a brief that cites nothing, a panic. The one launch it lets through
// unchecked is the one of the warning above. Input it cannot decode, or a stdin that fails, cannot be told to be
// a builder launch and is allowed, with one line on stderr: denying it would block every launch of the session.
// Input over the bound is denied whatever the agent, because the agent controls the length of its own brief.
// Every other agent is allowed with no output and no file read, and so is a tool of an MCP server, of any size.

import (
	"errors"
	"fmt"
	"io"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/hookwire"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/projection"
	projapp "github.com/labdrian-ai/labdrian-sdd-overlay/engine/projection/app"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/settings"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/workspec"
	specapp "github.com/labdrian-ai/labdrian-sdd-overlay/engine/workspec/app"
)

const (
	rolesBuilderGuardVerb = "builder-guard"
	// builderAgent is the subagent_type of the agent the guard keeps from designing.
	builderAgent = "builder"
)

// runRolesBuilderGuard implements 'roles builder-guard'. Every exit(n) is followed by a return, because tests
// inject a non-terminating exit. From the moment the command line has been understood, nothing it does can
// change the exit code from 0.
func runRolesBuilderGuard(args []string, stdin io.Reader, stdout, stderr io.Writer, exit func(int), docs specapp.Documents) {
	role := agentRole
	if len(args) > 0 && args[0] == settings.PluginHookFlag {
		role, args = pluginAgentRole, args[1:]
	}
	if len(args) > 0 {
		fmt.Fprintf(stderr, "error: roles builder-guard: unexpected argument %q (it takes only %s; the hook input is read from stdin)\n", args[0], settings.PluginHookFlag)
		exit(1)
		return
	}
	// A Go panic ends the process with status 2, which Claude Code reads as "block this tool call". A panic of
	// a builder launch is a failure to check it, and is denied as one; a panic before the call is known to be a
	// builder launch lets the call through, like any input that cannot be told to be one.
	builder := false
	worded := func(message string) string { return message }
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(stderr, "roles builder-guard: internal error: %s\n", projection.PanicText(r))
			if builder {
				denyMessage(stdout, worded(workspec.Message(workspec.ReasonInternal)))
			}
			exit(0)
		}
	}()
	// One byte past the bound is enough to see the input is over it, and no more of an endless input is read.
	raw, err := io.ReadAll(io.LimitReader(stdin, hookwire.MaxAgentCallBytes+1))
	if err != nil {
		fmt.Fprintf(stderr, "roles builder-guard: cannot read the hook input (%v); this Agent call was not checked.\n", err)
		exit(0)
		return
	}
	call, err := hookwire.DecodeAgentCall(raw)
	switch {
	case errors.Is(err, hookwire.ErrTooLarge):
		if hookwire.SpawnToolInput(raw) {
			worded = spawnWording
		}
		denyMessage(stdout, worded(workspec.Message(workspec.TooLargeReason(hookwire.MaxAgentCallBytes))))
		exit(0)
		return
	case err != nil:
		fmt.Fprintf(stderr, "roles builder-guard: cannot decode the hook input (%v); this Agent call was not checked.\n", err)
		exit(0)
		return
	case role(calledAgent(call)) != builderAgent:
		exit(0)
		return
	}
	builder = true
	if call.Spawn != nil {
		worded = spawnWording
	}
	if call.Unreadable() {
		writeReply(stdout, hookwire.PreToolUseReply{Warning: unreadableBriefWarning})
	} else if message := specapp.New(docs).CheckLaunch(call.Prompt, call.Cwd); message != "" {
		denyMessage(stdout, worded(message))
	}
	exit(0)
}

// denyMessage writes the denial that says message.
func denyMessage(stdout io.Writer, message string) {
	writeReply(stdout, hookwire.PreToolUseReply{Deny: true, Reason: message})
}

// writeReply writes what the hook answers. A write that fails changes nothing: the call goes through.
func writeReply(stdout io.Writer, answer hookwire.PreToolUseReply) {
	out, err := answer.Encode()
	if err == nil {
		_, _ = stdout.Write(out)
	}
}

// describeBinding says what the repository that holds cwd is bound to: the one reading of the binding that
// builder guard and the role-chain verbs share. Its error is the binding store's or the repository's, as
// projapp.BindWorkflow.Describe reports it.
func describeBinding(cwd string) (projapp.BindingView, error) {
	bindings, err := newBindingStore()
	if err != nil {
		return projapp.BindingView{}, err
	}
	return projapp.BindWorkflow{
		Repositories: newRepoLocator(), Bindings: bindings, Workflows: workflowReader{}, Clock: wallClock{},
	}.Describe(cwd)
}
