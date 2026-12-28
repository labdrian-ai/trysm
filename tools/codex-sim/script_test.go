package main

import (
	"strings"
	"testing"
)

const validScript = `{
  "model": "gpt-5.5",
  "turns": [{"input": [{"type": "text", "text": "go"}]}],
  "responses": {
    "main": [[{"type": "custom_tool_call", "call_id": "c1", "namespace": "x", "name": "apply_patch", "input": "p"}], []],
    "child:1": [[{"type": "message"}]],
    "agent:/root/kid": [[{"type": "anything_new", "encrypted_content": "e"}]]
  },
  "approvals": [{"decision": "accept", "contains": "marker"}, {"response": {"action": "cancel"}}]
}`

func TestReadScriptKeepsRawItems(t *testing.T) {
	s, err := readScript(strings.NewReader(validScript))
	if err != nil {
		t.Fatal(err)
	}
	got := string(s.Responses["main"][0][0])
	for _, want := range []string{`"namespace": "x"`, `"input": "p"`} {
		if !strings.Contains(got, want) {
			t.Errorf("item %s lost %s", got, want)
		}
	}
	if len(s.Responses["main"]) != 2 || len(s.Approvals) != 2 || s.Approvals[0].Decision != "accept" {
		t.Errorf("script read wrong: %+v", s)
	}
}

func TestReadScriptRejectsMalformed(t *testing.T) {
	turns := `"turns": [{"input": []}]`
	for name, tc := range map[string]struct{ text, want string }{
		"syntax":            {`{`, "unexpected EOF"},
		"unknown field":     {`{` + turns + `, "modle": "x"}`, `unknown field "modle"`},
		"unknown in nested": {`{` + turns + `, "approvals": [{"decision": "accept", "contain": "x"}]}`, `unknown field "contain"`},
		"trailing data":     {`{` + turns + `} {}`, "after the script"},
		"no turns":          {`{}`, "no turns"},
		"turn not object":   {`{"turns": ["go"]}`, "turn 1"},
		"turn null":         {`{"turns": [null]}`, "turn 1"},
		"thread name":       {`{` + turns + `, "responses": {"child": []}}`, `"child"`},
		"child zero":        {`{` + turns + `, "responses": {"child:0": []}}`, `"child:0"`},
		"item no type":      {`{` + turns + `, "responses": {"main": [[{"name": "x"}]]}}`, `"type"`},
		"item not object":   {`{` + turns + `, "responses": {"main": [["x"]]}}`, "main"},
		"bad decision":      {`{` + turns + `, "approvals": [{"decision": "yes"}]}`, `"yes"`},
		"neither":           {`{` + turns + `, "approvals": [{}]}`, "approval 1"},
		"both":              {`{` + turns + `, "approvals": [{"decision": "accept", "response": {}}]}`, "approval 1"},
		"isolation env":     {`{` + turns + `, "env": {"HOME": "/x"}}`, "HOME"},
		"isolation path":    {`{` + turns + `, "env": {"PATH": "/x"}}`, "PATH"},
		"thread not object": {`{` + turns + `, "thread": []}`, "thread"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := readScript(strings.NewReader(tc.text))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %v, want it to contain %q", err, tc.want)
			}
		})
	}
}
