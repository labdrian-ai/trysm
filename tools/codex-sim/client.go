package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

// approvalRecord is one request Codex made to its client and what it got.
type approvalRecord struct {
	Method   string          `json:"method"`
	Params   json.RawMessage `json:"params"`
	Item     json.RawMessage `json:"item,omitempty"`
	Expected bool            `json:"expected"`
	Decision string          `json:"decision"`
	Response json.RawMessage `json:"response,omitempty"`
}

type rpcMessage struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
	Result json.RawMessage `json:"result"`
	Error  json.RawMessage `json:"error"`
}

// client drives one session of "codex app-server" over its stdio.
type client struct {
	stdin    io.Writer
	script   *Script
	cwd      string
	settle   time.Duration
	setMain  func(threadID string)
	nameOf   func(threadID string) string
	record   *record
	fail     func(string)
	logWrite func(dir string, line []byte)

	items    map[[2]string]json.RawMessage // thread and item id -> the item as it started
	active   map[string]bool               // threads with a turn in progress
	together [][2]string                   // threads whose turns overlapped
	used     []bool                        // approvals of the script
	turn     int                           // turns sent
	turnDone bool
	closed   bool // the stdin of codex is closed
}

// The ids of our requests: initialize, thread/start, then one for each turn.
const idInitialize, idThread, idTurn = 1, 2, 3

func (c *client) send(m map[string]any) {
	if c.closed {
		return
	}
	line, err := json.Marshal(m)
	if err != nil {
		c.fail(fmt.Sprintf("message not sent: %v", err))
		return
	}
	c.logWrite("send", line)
	// A write that fails means codex is gone, which the reader reports.
	_, _ = c.stdin.Write(append(line, '\n'))
}

// read records each line of codex and hands it on until codex closes.
func (c *client) read(stdout io.Reader, out chan<- []byte) {
	defer close(out)
	r := bufio.NewReader(stdout)
	for {
		line, err := r.ReadBytes('\n')
		if line = bytes.TrimSpace(line); len(line) > 0 {
			c.logWrite("recv", line)
			out <- line
		}
		if err != nil {
			return
		}
	}
}

// over says that the last turn of the script is over, with no agent at work.
func (c *client) over() bool {
	return c.turnDone && len(c.active) == 0 && c.turn == len(c.script.Turns)
}

// drive runs the session. finished says that the last turn got over; gone that
// codex closed its output before that.
func (c *client) drive(ctx context.Context, lines <-chan []byte, abort, activity <-chan struct{}) (finished, gone bool) {
	c.items, c.active, c.used = map[[2]string]json.RawMessage{}, map[string]bool{}, make([]bool, len(c.script.Approvals))
	c.send(map[string]any{"id": idInitialize, "method": "initialize", "params": map[string]any{
		"clientInfo":   map[string]any{"name": "codex-sim", "version": "0"},
		"capabilities": map[string]any{"experimentalApi": true},
	}})
	for {
		var quiet <-chan time.Time
		// The threads of agents may still run after the turn of the user ends.
		if c.turnDone && len(c.active) == 0 {
			quiet = time.After(c.settle)
		}
		select {
		case <-ctx.Done():
			return false, false
		case <-abort:
			return false, false
		case <-activity:
		case <-quiet:
			if c.over() {
				return true, false
			}
			c.startTurn()
		case line, open := <-lines:
			if !open {
				return false, true
			}
			if !c.handle(line) {
				return false, false
			}
		}
	}
}

func (c *client) startTurn() {
	params := map[string]any{}
	// readScript has checked that each turn is an object.
	_ = json.Unmarshal(c.script.Turns[c.turn], &params)
	params["threadId"] = c.record.ThreadID
	c.turn++
	c.turnDone = false
	c.send(map[string]any{"id": idTurn + c.turn - 1, "method": "turn/start", "params": params})
}

// handle acts on one message of codex; false ends the session.
func (c *client) handle(line []byte) bool {
	var m rpcMessage
	if err := json.Unmarshal(line, &m); err != nil {
		c.fail(fmt.Sprintf("codex wrote a line that is not JSON: %s", line))
		return false
	}
	switch {
	case m.Method != "" && m.ID != nil:
		c.answer(m)
	case m.Method != "":
		return c.notice(m)
	case m.Error != nil:
		c.fail(fmt.Sprintf("codex refused request %s: %s", m.ID, m.Error))
		return false
	case string(m.ID) == fmt.Sprint(idInitialize):
		c.send(map[string]any{"method": "initialized"})
		params := map[string]any{"cwd": c.cwd, "approvalPolicy": "untrusted", "approvalsReviewer": "user", "sandbox": "danger-full-access"}
		for k, v := range c.script.Thread {
			params[k] = v
		}
		c.send(map[string]any{"id": idThread, "method": "thread/start", "params": params})
	case string(m.ID) == fmt.Sprint(idThread):
		var result struct {
			Thread struct {
				ID string `json:"id"`
			} `json:"thread"`
		}
		if err := json.Unmarshal(m.Result, &result); err != nil || result.Thread.ID == "" {
			c.fail(fmt.Sprintf("thread/start gave no thread id: %s", m.Result))
			return false
		}
		c.record.ThreadID = result.Thread.ID
		c.setMain(result.Thread.ID)
		c.startTurn()
	}
	return true
}

func (c *client) notice(m rpcMessage) bool {
	var p struct {
		ThreadID string          `json:"threadId"`
		Item     json.RawMessage `json:"item"`
		Turn     struct {
			Status string          `json:"status"`
			Error  json.RawMessage `json:"error"`
		} `json:"turn"`
	}
	// Notifications of other shapes leave the fields empty and are only recorded.
	_ = json.Unmarshal(m.Params, &p)
	switch m.Method {
	case "item/started":
		var item struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(p.Item, &item)
		c.items[[2]string{p.ThreadID, item.ID}] = p.Item
	case "turn/started":
		for other := range c.active {
			c.together = append(c.together, [2]string{other, p.ThreadID})
		}
		c.active[p.ThreadID] = true
	case "turn/completed":
		delete(c.active, p.ThreadID)
		name, main := c.nameOf(p.ThreadID), p.ThreadID == c.record.ThreadID
		c.record.Turns[name] = append(c.record.Turns[name], p.Turn.Status)
		if p.Turn.Status != "completed" {
			c.fail(fmt.Sprintf("a turn of thread %s ended with status %s: %s", name, p.Turn.Status, p.Turn.Error))
			return !main
		}
		c.turnDone = c.turnDone || main
	}
	return true
}

// answer replies to a request of codex as the script says, and refuses the ones
// it does not foresee.
func (c *client) answer(m rpcMessage) {
	var p struct {
		ThreadID    string          `json:"threadId"`
		ItemID      string          `json:"itemId"`
		Permissions json.RawMessage `json:"permissions"`
	}
	_ = json.Unmarshal(m.Params, &p)
	r := approvalRecord{Method: m.Method, Params: m.Params, Item: c.items[[2]string{p.ThreadID, p.ItemID}], Decision: "refuse"}
	about := string(m.Params) + string(r.Item)
	approvals := c.script.Approvals
	// The script foresees nothing after its last turn, and no answer gets through
	// a closed stdin.
	if c.over() || c.closed {
		approvals = nil
	}
	for i, a := range approvals {
		if c.used[i] || (a.Method != "" && a.Method != m.Method) || !strings.Contains(about, a.Contains) {
			continue
		}
		c.used[i], r.Expected, r.Decision, r.Response = true, true, a.Decision, a.Response
		if a.Response != nil {
			r.Decision = "response"
		}
		break
	}
	if !r.Expected {
		c.fail(fmt.Sprintf("unexpected request %s: %s", m.Method, about))
	}
	if r.Response == nil {
		if result := resultFor(m.Method, r.Decision == "accept", p.Permissions); result != nil {
			r.Response, _ = json.Marshal(result)
		} else if r.Expected {
			c.fail(fmt.Sprintf("request %s has no accept or refuse: give its \"response\" in the script", m.Method))
		}
	}
	c.record.Approvals = append(c.record.Approvals, r)
	if r.Response == nil {
		c.send(map[string]any{"id": m.ID, "error": map[string]any{"code": -32601, "message": "refused by codex-sim"}})
		return
	}
	c.send(map[string]any{"id": m.ID, "result": r.Response})
}

// resultFor writes accept or refuse in the shape each method expects, nil for
// a method that has no such answer.
func resultFor(method string, accept bool, permissions json.RawMessage) any {
	pick := func(yes, no any) any {
		if accept {
			return yes
		}
		return no
	}
	switch method {
	case "item/commandExecution/requestApproval", "item/fileChange/requestApproval":
		return map[string]any{"decision": pick("accept", "decline")}
	case "execCommandApproval", "applyPatchApproval":
		return map[string]any{"decision": pick("approved", map[string]any{"denied": map[string]any{"rejection": "refused by codex-sim"}})}
	case "item/permissions/requestApproval":
		return pick(map[string]any{"permissions": permissions, "scope": "turn"}, map[string]any{"permissions": map[string]any{}})
	case "mcpServer/elicitation/request":
		return map[string]any{"action": pick("accept", "decline"), "content": nil}
	}
	return nil
}

// racedChildren says that two child:<n> threads were at work at the same time:
// their numbers come from which of them asked the model first.
func (c *client) racedChildren() []string {
	for _, pair := range c.together {
		a, b := c.nameOf(pair[0]), c.nameOf(pair[1])
		if a != b && strings.HasPrefix(a, "child:") && strings.HasPrefix(b, "child:") {
			return []string{fmt.Sprintf("threads %s and %s were at work at the same time, so which agent is which is a race: "+
				"launch agents of the first version one after the other", a, b)}
		}
	}
	return nil
}

// unfinished names the threads with a turn still in progress.
func (c *client) unfinished() []string {
	var out []string
	for id := range c.active {
		out = append(out, fmt.Sprintf("a turn of thread %s had not completed when codex ended", c.nameOf(id)))
	}
	return out
}

// unasked names the approvals of the script that codex never asked for.
func (c *client) unasked() []string {
	var out []string
	for i, a := range c.script.Approvals {
		if i < len(c.used) && c.used[i] {
			continue
		}
		what := a.Decision
		if what == "" {
			what = "response"
		}
		if a.Method != "" {
			what += ", method " + a.Method
		}
		if a.Contains != "" {
			what += fmt.Sprintf(", contains %q", a.Contains)
		}
		out = append(out, fmt.Sprintf("approval %d (%s) was not asked for", i+1, what))
	}
	return out
}
