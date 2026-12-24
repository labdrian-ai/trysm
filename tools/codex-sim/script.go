package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
)

// Script is one session: what the user says, what the model answers and how
// each request of Codex to the user is answered.
type Script struct {
	// Model is the model name Codex is started with; empty leaves it to the
	// configuration in CODEX_HOME.
	Model string `json:"model"`
	// Config are lines of config.toml, written when CODEX_HOME has none.
	Config []string `json:"config"`
	// CodexArgs go on the codex command line before "app-server".
	CodexArgs []string `json:"codex_args"`
	// Env is added to the environment of Codex.
	Env map[string]string `json:"env"`
	// Path are folders put first on the PATH of Codex, relative to the script.
	Path []string `json:"path"`
	// Thread is merged into the params of thread/start.
	Thread map[string]any `json:"thread"`
	// Turns are the params of each turn/start, without the thread id.
	Turns []json.RawMessage `json:"turns"`
	// Responses holds, for each thread, the model responses in order; each one
	// is a list of output items sent as they are written.
	Responses map[string][][]json.RawMessage `json:"responses"`
	Approvals []Approval                     `json:"approvals"`
}

// Approval is one request of Codex the script foresees.
type Approval struct {
	// Decision is "accept" or "refuse"; Response replaces it with a raw result.
	Decision string          `json:"decision,omitempty"`
	Response json.RawMessage `json:"response,omitempty"`
	// Method and Contains narrow which request this answers.
	Method   string `json:"method,omitempty"`
	Contains string `json:"contains,omitempty"`
}

const mainThread = "main"

var threadName = regexp.MustCompile(`^(main|child:[1-9][0-9]*|agent:/.+)$`)

// The variables that keep a session away from the files and keys of the user.
var isolationEnv = []string{"PATH", "HOME", "CODEX_HOME", "CLAUDE_CONFIG_DIR", "GIT_SSH_COMMAND", sessionEnv}

const sessionEnv = "CODEX_SIM_SESSION"

func readScript(r io.Reader) (*Script, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var s Script
	if err := dec.Decode(&s); err != nil {
		return nil, fmt.Errorf("script: %w", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("script: there is text after the script")
	}
	if len(s.Turns) == 0 {
		return nil, errors.New("script: no turns")
	}
	for i, turn := range s.Turns {
		var o map[string]any
		if err := json.Unmarshal(turn, &o); err != nil {
			return nil, fmt.Errorf("script: turn %d is not an object: %w", i+1, err)
		}
	}
	for name, responses := range s.Responses {
		if !threadName.MatchString(name) {
			return nil, fmt.Errorf("script: thread %q is not main, child:<n> or agent:/<path>", name)
		}
		for i, items := range responses {
			for _, item := range items {
				var o struct {
					Type string `json:"type"`
				}
				if err := json.Unmarshal(item, &o); err != nil || o.Type == "" {
					return nil, fmt.Errorf("script: response %d of %s holds an item that is not an object with a \"type\"", i+1, name)
				}
			}
		}
	}
	for i, a := range s.Approvals {
		if (a.Decision == "") == (a.Response == nil) {
			return nil, fmt.Errorf("script: approval %d needs exactly one of \"decision\" and \"response\"", i+1)
		}
		if a.Decision != "" && a.Decision != "accept" && a.Decision != "refuse" {
			return nil, fmt.Errorf("script: approval %d: decision %q is not accept or refuse", i+1, a.Decision)
		}
	}
	for _, name := range isolationEnv {
		if _, ok := s.Env[name]; ok {
			return nil, fmt.Errorf("script: env cannot set %s, the simulator owns it", name)
		}
	}
	return &s, nil
}
