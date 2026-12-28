package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func post(t *testing.T, url, thread, agent, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest("POST", url+"/v1/responses", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("x-codex-turn-metadata", fmt.Sprintf(`{"thread_id":%q,"agent_name":%q}`, thread, agent))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	text, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(text)
}

// sentItems reads the output items of an SSE answer.
func sentItems(t *testing.T, sse string) []string {
	t.Helper()
	var items []string
	for _, line := range strings.Split(sse, "\n") {
		var event struct {
			Type string
			Item json.RawMessage
		}
		if data, ok := strings.CutPrefix(line, "data: "); ok {
			if err := json.Unmarshal([]byte(data), &event); err != nil {
				t.Fatalf("%v in %s", err, data)
			}
			if event.Type == "response.output_item.done" {
				items = append(items, string(event.Item))
			}
		}
	}
	return items
}

func items(texts ...string) []json.RawMessage {
	out := []json.RawMessage{}
	for _, text := range texts {
		out = append(out, json.RawMessage(text))
	}
	return out
}

func startModel(t *testing.T, responses map[string][][]json.RawMessage) (*model, string, *[]string, *[]modelRequest) {
	t.Helper()
	var failures []string
	var requests []modelRequest
	m := newModel(responses, func(r modelRequest) { requests = append(requests, r) }, func(f string) { failures = append(failures, f) })
	m.setMain("T0")
	srv := httptest.NewServer(m)
	t.Cleanup(srv.Close)
	return m, srv.URL, &failures, &requests
}

func TestModelAnswersEachThreadFromItsOwnList(t *testing.T) {
	m, url, failures, requests := startModel(t, map[string][][]json.RawMessage{
		"main":            {items(`{"type":"a","n":1}`, `{"type":"b"}`), items(`{"type":"c"}`)},
		"child:1":         {items(`{"type":"first_child"}`)},
		"agent:/root/kid": {items(`{"type":"kid"}`)},
	})
	for _, step := range []struct {
		thread, agent string
		want          []string
	}{
		{"T0", "/root", []string{`{"type":"a","n":1}`, `{"type":"b"}`}},
		// A first-version child names itself /root, as the main thread does.
		{"T1", "/root", []string{`{"type":"first_child"}`}},
		{"T2", "/root/kid", []string{`{"type":"kid"}`}},
		{"T0", "/root", []string{`{"type":"c"}`}},
	} {
		status, text := post(t, url, step.thread, step.agent, `{"input":"`+step.thread+`"}`)
		if got := sentItems(t, text); status != 200 || !reflect.DeepEqual(got, step.want) {
			t.Errorf("thread %s: status %d items %v, want %v", step.thread, status, got, step.want)
		}
		if !strings.Contains(text, "event: response.created") || !strings.Contains(text, "event: response.completed") {
			t.Errorf("answer is not a whole response: %s", text)
		}
	}
	if len(*failures) != 0 || len(m.unused()) != 0 {
		t.Errorf("failures %v unused %v", *failures, m.unused())
	}
	if len(*requests) != 4 {
		t.Fatalf("requests recorded: %d, want 4", len(*requests))
	}
	second := (*requests)[1]
	if second.N != 2 || second.Thread != "child:1" || second.ThreadID != "T1" || second.Body != `{"input":"T1"}` || second.Path != "/v1/responses" {
		t.Errorf("record = %+v", second)
	}
	if second.Headers.Get("x-codex-turn-metadata") == "" {
		t.Error("the headers were not recorded")
	}
}

func TestModelRefusesARequestWithNoStepLeft(t *testing.T) {
	_, url, failures, requests := startModel(t, map[string][][]json.RawMessage{"main": {items(`{"type":"a"}`)}})
	post(t, url, "T0", "/root", `{}`)
	status, text := post(t, url, "T0", "/root", `{}`)
	if status != 400 || len(sentItems(t, text)) != 0 {
		t.Errorf("status %d, body %s: want 400 and no item", status, text)
	}
	post(t, url, "T9", "/root/other", `{}`)
	want := []string{
		"request 2 (thread main, POST /v1/responses): no step left in the script",
		"request 3 (thread child:1, agent /root/other, POST /v1/responses): no step left in the script",
	}
	if !reflect.DeepEqual(*failures, want) {
		t.Errorf("failures = %q, want %q", *failures, want)
	}
	if len(*requests) != 3 {
		t.Errorf("requests recorded: %d, want 3", len(*requests))
	}
}

func TestModelRefusesARequestWithNoThread(t *testing.T) {
	m, url, failures, _ := startModel(t, map[string][][]json.RawMessage{"child:1": {items(`{"type":"a"}`)}})
	status, text := post(t, url, "", "", `{}`)
	want := []string{"request 1 (POST /v1/responses): it names no thread or could not be read"}
	if status != 400 || len(sentItems(t, text)) != 0 || !reflect.DeepEqual(*failures, want) {
		t.Errorf("status %d body %s failures %q", status, text, *failures)
	}
	if len(m.unused()) != 1 {
		t.Errorf("unused = %q: the step of child:1 must not have been taken", m.unused())
	}
}

func TestModelRefusesAnotherPath(t *testing.T) {
	m, url, failures, requests := startModel(t, map[string][][]json.RawMessage{"main": {items(`{"type":"a"}`)}})
	res, err := http.Get(url + "/v1/models")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	want := []string{"request 1 (GET /v1/models): not a request to the model"}
	if res.StatusCode != 404 || !reflect.DeepEqual(*failures, want) || len(*requests) != 1 {
		t.Errorf("status %d failures %q requests %d", res.StatusCode, *failures, len(*requests))
	}
	if got := m.unused(); !reflect.DeepEqual(got, []string{"response 1 of thread main was not used"}) {
		t.Errorf("unused = %q", got)
	}
}
