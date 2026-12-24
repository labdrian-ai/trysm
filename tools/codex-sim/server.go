package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
)

// modelRequest is one request Codex sent to the server.
type modelRequest struct {
	N         int               `json:"n"`
	Thread    string            `json:"thread,omitempty"`
	ThreadID  string            `json:"thread_id,omitempty"`
	AgentName string            `json:"agent_name,omitempty"`
	Method    string            `json:"method"`
	Path      string            `json:"path"`
	Headers   http.Header       `json:"headers"`
	Body      string            `json:"body"`
	Sent      []json.RawMessage `json:"sent,omitempty"`
}

// model plays the model behind the Responses API with the lists of a script.
type model struct {
	mu        sync.Mutex
	responses map[string][][]json.RawMessage
	onRequest func(modelRequest)
	fail      func(string)

	names    map[string]string // thread id -> name in the script
	children int
	used     map[string]int
	count    int
	closed   bool
}

func newModel(responses map[string][][]json.RawMessage, onRequest func(modelRequest), fail func(string)) *model {
	return &model{responses: responses, onRequest: onRequest, fail: fail, names: map[string]string{}, used: map[string]int{}}
}

// setMain names the thread the client started. A thread of an agent cannot
// ask before the client knows this id, since it only exists after a turn.
func (m *model) setMain(threadID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.names[threadID] = mainThread
}

// nameOf gives the name of a thread, or its id when it never asked.
func (m *model) nameOf(threadID string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if name, ok := m.names[threadID]; ok {
		return name
	}
	return threadID
}

// close makes a handler that is still to run do nothing, so that what the
// handlers write can be read without the lock.
func (m *model) close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
}

// threadName gives a thread its name at its first request: agent:<path> when
// the script lists that path, child:<n> otherwise, in order of appearance.
func (m *model) threadName(id, agent string) string {
	if name, ok := m.names[id]; ok {
		return name
	}
	m.children++
	name := fmt.Sprintf("child:%d", m.children)
	if _, listed := m.responses["agent:"+agent]; listed && !m.taken("agent:"+agent) {
		name = "agent:" + agent
	}
	m.names[id] = name
	return name
}

func (m *model) taken(name string) bool {
	for _, n := range m.names {
		if n == name {
			return true
		}
	}
	return false
}

func (m *model) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, readErr := io.ReadAll(r.Body)
	var meta struct {
		ThreadID  string `json:"thread_id"`
		AgentName string `json:"agent_name"`
	}
	// A missing or unreadable header leaves ThreadID empty, which is refused below.
	_ = json.Unmarshal([]byte(r.Header.Get("x-codex-turn-metadata")), &meta)

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return
	}
	m.count++
	record := modelRequest{
		N: m.count, ThreadID: meta.ThreadID, AgentName: meta.AgentName,
		Method: r.Method, Path: r.URL.Path, Headers: r.Header, Body: string(body),
	}
	refuse := func(status int, format string, args ...any) {
		m.onRequest(record)
		m.fail(fmt.Sprintf(format, args...))
		http.Error(w, `{"error":{"message":"refused by codex-sim"}}`, status)
	}
	if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/responses") {
		refuse(http.StatusNotFound, "request %d (%s %s): not a request to the model", record.N, r.Method, r.URL.Path)
		return
	}
	if readErr != nil || meta.ThreadID == "" {
		refuse(http.StatusBadRequest, "request %d (%s %s): it names no thread or could not be read", record.N, r.Method, r.URL.Path)
		return
	}
	record.Thread = m.threadName(meta.ThreadID, meta.AgentName)
	next := m.used[record.Thread]
	if next >= len(m.responses[record.Thread]) {
		who := record.Thread
		if who != mainThread {
			who += ", agent " + meta.AgentName
		}
		refuse(http.StatusBadRequest, "request %d (thread %s, %s %s): no step left in the script", record.N, who, r.Method, r.URL.Path)
		return
	}
	m.used[record.Thread] = next + 1
	record.Sent = m.responses[record.Thread][next]
	m.onRequest(record)

	id := fmt.Sprintf("resp-%d", record.N)
	w.Header().Set("Content-Type", "text/event-stream")
	event := func(kind string, fields map[string]any) {
		fields["type"] = kind
		data, err := json.Marshal(fields)
		if err != nil {
			m.fail(fmt.Sprintf("request %d: answer not written: %v", record.N, err))
			return
		}
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, data)
	}
	event("response.created", map[string]any{"response": map[string]any{"id": id}})
	for _, item := range record.Sent {
		event("response.output_item.done", map[string]any{"item": item})
	}
	event("response.completed", map[string]any{"response": map[string]any{"id": id, "usage": map[string]any{
		"input_tokens": 0, "input_tokens_details": nil, "output_tokens": 0, "output_tokens_details": nil, "total_tokens": 0,
	}}})
}

// unused names the responses the script holds and no request took.
func (m *model) unused() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	names := make([]string, 0, len(m.responses))
	for name := range m.responses {
		names = append(names, name)
	}
	sort.Strings(names)
	var out []string
	for _, name := range names {
		for i := m.used[name]; i < len(m.responses[name]); i++ {
			out = append(out, fmt.Sprintf("response %d of thread %s was not used", i+1, name))
		}
	}
	return out
}
