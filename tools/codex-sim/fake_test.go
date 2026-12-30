package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// The test binary stands in for codex: the simulator starts it through a
// shell script that sets fakeEnv, since the environment is built from nothing.
const (
	fakeEnv    = "CODEX_SIM_FAKE"
	commandEnv = "CODEX_SIM_COMMAND" // makes the test binary the command itself
)

// What the fake does besides what a test scripts, set through the script "env":
// when its stdin closes, and after each turn of the user.
const (
	onEOFEnv     = "FAKE_ON_EOF"     // exit7, stay, ask, turn or turn-ask
	afterTurnEnv = "FAKE_AFTER_TURN" // a file for the answer to a request
)

func TestMain(m *testing.M) {
	if os.Getenv(fakeEnv) != "" {
		fakeCodex(os.Args[1:])
		return
	}
	if os.Getenv(commandEnv) != "" {
		main()
	}
	os.Exit(m.Run())
}

func (f *fake) end(how string) {
	switch how {
	case "exit7":
		os.Exit(7)
	case "stay":
		time.Sleep(time.Minute)
	case "ask":
		for i := 0; i < 3; i++ {
			f.send(message{"id": 100 + i, "method": "item/commandExecution/requestApproval", "params": message{"command": "late"}})
		}
	case "turn": // a turn that starts and never completes
		f.send(message{"method": "turn/started", "params": message{"threadId": "T9"}})
	case "turn-ask": // a late turn that asks and completes
		f.send(message{"method": "turn/started", "params": message{"threadId": "T9"}})
		f.send(message{"id": 100, "method": "item/commandExecution/requestApproval", "params": message{"threadId": "T9", "command": "late"}})
		f.send(message{"method": "turn/completed", "params": message{"threadId": "T9", "turn": message{"status": "completed"}}})
	}
}

type fake struct {
	mu      sync.Mutex
	out     *json.Encoder
	in      *bufio.Scanner
	baseURL string
	cwd     string
	nextID  int
	pending sync.WaitGroup
}

type message = map[string]any

func (f *fake) send(m message) {
	f.mu.Lock()
	defer f.mu.Unlock()
	_ = f.out.Encode(m)
}

func (f *fake) read() (message, bool) {
	if !f.in.Scan() {
		return nil, false
	}
	var m message
	if err := json.Unmarshal(f.in.Bytes(), &m); err != nil {
		os.Exit(9)
	}
	return m, true
}

// ask sends a server request and returns the result the client answered.
func (f *fake) ask(method string, params message) message {
	f.nextID++
	f.send(message{"id": f.nextID - 1, "method": method, "params": params})
	reply, ok := f.read()
	if !ok {
		os.Exit(0)
	}
	result, _ := reply["result"].(map[string]any)
	return result
}

func fakeCodex(args []string) {
	if len(args) == 1 && args[0] == "--version" {
		fmt.Println("codex-cli fake")
		return
	}
	f := &fake{out: json.NewEncoder(os.Stdout), in: bufio.NewScanner(os.Stdin)}
	f.in.Buffer(nil, 1<<24)
	for _, a := range args {
		if url, ok := strings.CutPrefix(a, "model_providers.sim.base_url="); ok {
			f.baseURL = strings.Trim(url, `"`)
		}
	}
	turns := 0
	for {
		m, ok := f.read()
		if !ok {
			f.pending.Wait()
			f.end(os.Getenv(onEOFEnv))
			return
		}
		params, _ := m["params"].(map[string]any)
		switch m["method"] {
		case "initialize":
			f.send(message{"id": m["id"], "result": message{"args": args}})
		case "thread/start":
			f.cwd, _ = params["cwd"].(string)
			f.send(message{"id": m["id"], "result": message{"thread": message{"id": "T0"}}})
		case "turn/start":
			turns++
			turn := message{"id": "turn-" + strconv.Itoa(turns), "status": "inProgress"}
			f.send(message{"id": m["id"], "result": message{"turn": turn}})
			f.send(message{"method": "turn/started", "params": message{"threadId": "T0", "turn": turn}})
			status := f.agent("T0", "/root")
			f.send(message{"method": "turn/completed", "params": message{"threadId": "T0", "turn": message{"id": turn["id"], "status": status}}})
			if file := os.Getenv(afterTurnEnv); file != "" {
				result := f.ask("item/commandExecution/requestApproval", message{"command": "late"})
				_ = os.WriteFile(file, []byte(fmt.Sprint(result["decision"])), 0o600)
			}
		}
	}
}

// realEnv holds, as JSON, what the fake does on a turn when it was given no
// model server, as Codex with the account of its CODEX_HOME.
const realEnv = "FAKE_REAL_ITEMS"

// agent asks the model and does what it says until it asks for nothing more.
func (f *fake) agent(thread, name string) string {
	if f.baseURL == "" {
		var items []map[string]any
		_ = json.Unmarshal([]byte(os.Getenv(realEnv)), &items)
		for _, item := range items {
			f.do(thread, item)
		}
		return "completed"
	}
	for {
		body := fmt.Sprintf(`{"thread":%q}`, thread)
		req, err := http.NewRequest("POST", f.baseURL+"/responses", strings.NewReader(body))
		if err != nil {
			os.Exit(9)
		}
		req.Header.Set("x-codex-turn-metadata", fmt.Sprintf(`{"thread_id":%q,"agent_name":%q}`, thread, name))
		res, err := http.DefaultClient.Do(req)
		if err != nil || res.StatusCode != 200 {
			return "failed"
		}
		var items []map[string]any
		lines := bufio.NewScanner(res.Body)
		lines.Buffer(nil, 1<<24)
		for lines.Scan() {
			var event struct {
				Type string
				Item map[string]any
			}
			if data, ok := strings.CutPrefix(lines.Text(), "data: "); ok {
				_ = json.Unmarshal([]byte(data), &event)
				if event.Type == "response.output_item.done" {
					items = append(items, event.Item)
				}
			}
		}
		res.Body.Close()
		again := false
		for _, item := range items {
			if item["type"] != "message" {
				again = true
				f.do(thread, item)
			}
		}
		if !again {
			return "completed"
		}
	}
}

func (f *fake) do(thread string, item map[string]any) {
	id, _ := item["call_id"].(string)
	text, _ := item["text"].(string)
	switch item["type"] {
	case "run", "patch":
		method := "item/commandExecution/requestApproval"
		started := message{"type": "commandExecution", "id": id, "command": text}
		params := message{"threadId": thread, "itemId": id, "command": text}
		if item["type"] == "patch" {
			// As in Codex, the request of a file change does not say the file.
			method = "item/fileChange/requestApproval"
			started = message{"type": "fileChange", "id": id, "changes": []any{message{"path": text}}}
			params = message{"threadId": thread, "itemId": id}
		}
		f.send(message{"method": "item/started", "params": message{"threadId": thread, "item": started}})
		if f.ask(method, params)["decision"] == "accept" {
			script := text
			if item["type"] == "patch" {
				script = "touch " + text
			}
			cmd := exec.Command("sh", "-c", script)
			cmd.Dir = f.cwd
			_ = cmd.Run()
		}
	case "ask":
		method, _ := item["method"].(string)
		params, _ := item["params"].(map[string]any)
		f.ask(method, params)
	case "spawn":
		child := message{"id": "turn-" + text}
		f.send(message{"method": "turn/started", "params": message{"threadId": text, "turn": child}})
		agent, _ := item["agent"].(string)
		f.pending.Add(1)
		go func() {
			defer f.pending.Done()
			// The child answers after the turn that started it has ended.
			time.Sleep(200 * time.Millisecond)
			status := f.agent(text, agent)
			if forced, ok := item["status"].(string); ok {
				status = forced
			}
			f.send(message{"method": "turn/completed", "params": message{"threadId": text, "turn": message{"id": child["id"], "status": status}}})
		}()
	case "wait": // until the agents started so far are done
		f.pending.Wait()
	case "send":
		m, _ := item["message"].(map[string]any)
		f.send(m)
	case "mute": // closes its output and lingers
		os.Stdout.Close()
		time.Sleep(time.Second)
		os.Exit(0)
	case "sit": // tells its pid and waits to be let go
		_ = os.WriteFile(text, []byte(strconv.Itoa(os.Getpid())), 0o600)
		for _, err := os.Stat(text + ".go"); err != nil; _, err = os.Stat(text + ".go") {
			time.Sleep(10 * time.Millisecond)
		}
	case "escape": // a child that no group, variable or closed pipe leads to
		cmd := exec.Command("sleep", "60")
		cmd.Env, cmd.Stdout = []string{}, os.Stdout
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		if err := cmd.Start(); err != nil {
			os.Exit(9)
		}
		_ = os.WriteFile(text, []byte(strconv.Itoa(cmd.Process.Pid)), 0o600)
	case "flood": // agents that keep asking with large requests
		body := strings.Repeat("x", 4<<20)
		for i := 0; i < 128; i++ {
			go func(i int) {
				for n := 0; ; n++ {
					req, _ := http.NewRequest("POST", f.baseURL+"/responses", strings.NewReader(body))
					req.Header.Set("x-codex-turn-metadata", fmt.Sprintf(`{"thread_id":"F%d-%d"}`, i, n))
					if res, err := http.DefaultClient.Do(req); err == nil {
						res.Body.Close()
					}
				}
			}(i)
		}
		time.Sleep(time.Minute)
	case "orphan": // a process whose parent ends first, then is killed
		out, err := exec.Command("sh", "-c", "sleep 60 >/dev/null 2>&1 & echo $!").Output()
		pid, _ := strconv.Atoi(strings.TrimSpace(string(out)))
		if err != nil || pid <= 0 || syscall.Kill(pid, syscall.SIGKILL) != nil {
			os.Exit(9)
		}
		state := "still there after 500ms"
		for end := time.Now().Add(500 * time.Millisecond); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
			if syscall.Kill(pid, 0) != nil {
				state = "gone"
				break
			}
		}
		_ = os.WriteFile(text, []byte(state), 0o600)
	case "environment":
		_ = os.WriteFile(text, []byte(strings.Join(os.Environ(), "\n")), 0o600)
	case "die":
		fmt.Fprintln(os.Stderr, "boom: the fake gives up")
		os.Exit(3)
	case "lock": // holds a lock for as long as it lives
		lock, err := os.Create(text)
		if err != nil || syscall.Flock(int(lock.Fd()), syscall.LOCK_EX) != nil {
			os.Exit(9)
		}
		_ = os.WriteFile(text+".held", nil, 0o600)
		time.Sleep(time.Minute)
	case "hang":
		// A child in a session of its own, which the group of codex does not hold.
		cmd := exec.Command("sleep", "60")
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		if err := cmd.Start(); err != nil {
			os.Exit(9)
		}
		_ = os.WriteFile(text, []byte(strconv.Itoa(cmd.Process.Pid)), 0o600)
		time.Sleep(time.Minute)
	}
}
