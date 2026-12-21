package telemetry

import (
	"encoding/json"
	"sort"
	"time"
)

// Window is the stretch of time in which one commit closed one or more units
// of a work: the calls in (Start, End] are those of the unit, or of the units
// when one commit closed several (trysm-productivity-5). Start is the end of
// the previous window of the work, or the first commit of its spec; it is the
// zero time when the history knows no such commit.
type Window struct {
	Work       string
	Units      []string
	Hash       string
	Start, End time.Time
}

// BuildWindows turns the closes of a SpecHistory into windows, one per commit
// that closed units of a work, and keeps those that end at or after since.
func BuildWindows(h SpecHistory, since time.Time) []Window {
	var windows []Window
	prev := map[string]time.Time{}
	for _, c := range h.Closed {
		if n := len(windows); n > 0 && windows[n-1].Work == c.Work && windows[n-1].Hash == c.Hash {
			windows[n-1].Units = append(windows[n-1].Units, c.Unit)
			continue
		}
		start, seen := prev[c.Work]
		if !seen {
			start = h.Started[c.Work].At
		}
		windows = append(windows, Window{Work: c.Work, Units: []string{c.Unit}, Hash: c.Hash, Start: start, End: c.At})
		prev[c.Work] = c.At
	}
	kept := windows[:0:0]
	for _, w := range windows {
		if !w.End.Before(since) {
			kept = append(kept, w)
		}
	}
	sort.SliceStable(kept, func(i, j int) bool {
		if !kept[i].End.Equal(kept[j].End) {
			return kept[i].End.Before(kept[j].End)
		}
		return kept[i].Work < kept[j].Work
	})
	return kept
}

// Usage is what a set of calls read and asked: the calls, the context tokens
// they read (input, cache read and cache write), the tokens they wrote, and
// the AskUserQuestion calls among them.
type Usage struct {
	Calls   int64 `json:"calls"`
	Context int64 `json:"context_tokens"`
	Output  int64 `json:"output_tokens"`
	Asks    int64 `json:"questions"`
}

func (u *Usage) add(c Call) {
	u.Calls++
	u.Context += c.Input + c.CacheRead + c.CacheWrite
	u.Output += c.Output
	u.Asks += c.Asks
}

// AgentUsage is the usage of one kind of agent: "main" for the main thread,
// and the agent type of a subagent ("(sub)" when its meta file names none).
type AgentUsage struct {
	Agent string `json:"agent"`
	Usage
}

// UnitRow is the usage of one window. Subagent usage is part of Usage; Main and
// Sub split it by role.
type UnitRow struct {
	Work        string   `json:"work"`
	Units       []string `json:"units"`
	Commit      string   `json:"commit"`
	Opened      string   `json:"opened"` // empty when the history knows no start
	Closed      string   `json:"closed"`
	Partial     bool     `json:"partial"`
	Sessions    int      `json:"sessions"`
	Usage       `json:"usage"`
	Main        Usage        `json:"main"`
	Sub         Usage        `json:"sub"`
	ByAgentType []AgentUsage `json:"by_agent_type"`
}

// SessionStats counts the sessions of the period and the units that closed
// inside the span of one of them (the span of a session id is from its first
// call to its last, subagents included). ByUnitsClosed holds the number of
// sessions that closed 0, 1, 2 and 3 or more units.
type SessionStats struct {
	Sessions      int    `json:"sessions"`
	UnitsInside   int    `json:"units_closed_inside"`
	UnitsOutside  int    `json:"units_closed_outside"`
	ByUnitsClosed [4]int `json:"sessions_by_units_closed"`
}

// UnitReport is the usage of the windows and of what no window owns.
// Outside holds the calls that no window of the work of their branch contains,
// and Ambiguous the calls on a branch that names no work whose time falls in
// the windows of two or more works. Total is the sum of every row, Outside and
// Ambiguous.
type UnitReport struct {
	Since     string       `json:"since"`
	LogStart  string       `json:"log_start"`
	LogEnd    string       `json:"log_end"` // the last call read: the logs are live, so a later run reads more
	Before    int64        `json:"calls_before_since"`
	Units     int          `json:"units_closed"`
	Rows      []UnitRow    `json:"windows"`
	Outside   Usage        `json:"outside"`
	Ambiguous Usage        `json:"ambiguous"`
	Total     Usage        `json:"total"`
	Sessions  SessionStats `json:"sessions"`
}

// JSON returns indented JSON terminated by a newline.
func (r UnitReport) JSON() ([]byte, error) {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

type windowAcc struct {
	all, main, sub Usage
	byAgent        map[string]*Usage
	sessions       map[string]bool
}

type span struct{ first, last time.Time }

// UnitAggregator assigns each call to at most one window. Its zero value is not
// ready: use NewUnitAggregator.
type UnitAggregator struct {
	since    time.Time
	works    []string
	windows  []Window
	accs     []*windowAcc
	outside  Usage
	ambig    Usage
	total    Usage
	before   int64
	logStart time.Time // the first call, whatever its day: a window that opens before it is partial
	logEnd   time.Time
	spans    map[string]*span
}

// NewUnitAggregator takes the windows of BuildWindows and the work folders
// that a branch name can hold. A call from before since that no window holds is
// counted in Before and left out of everything else; one that a window holds
// is the window's, since the unit was closed in the period.
func NewUnitAggregator(windows []Window, works []string, since time.Time) *UnitAggregator {
	u := &UnitAggregator{since: since, works: works, windows: windows, spans: map[string]*span{}}
	for range windows {
		u.accs = append(u.accs, &windowAcc{byAgent: map[string]*Usage{}, sessions: map[string]bool{}})
	}
	return u
}

// Add assigns c. A call lands in exactly one of a window, Outside and
// Ambiguous (or in Before, which is not in the total). One that names a work by
// its branch can only land in a window of that work; one that names none lands
// in the only window that holds its time, and is ambiguous when two or more do.
// A call with no time is outside.
func (u *UnitAggregator) Add(c Call) {
	if !c.At.IsZero() && (u.logStart.IsZero() || c.At.Before(u.logStart)) {
		u.logStart = c.At
	}
	if c.At.After(u.logEnd) {
		u.logEnd = c.At
	}
	hit, n := -1, 0
	if !c.At.IsZero() {
		work, _ := attribute(c.Branch, u.works)
		for i, w := range u.windows {
			if (work == "" || w.Work == work) && c.At.After(w.Start) && !c.At.After(w.End) {
				hit = i
				n++
			}
		}
	}
	if n == 0 && !c.At.IsZero() && c.At.Before(u.since) {
		u.before++
		return
	}
	u.total.add(c)
	if !c.At.IsZero() {
		s := u.spans[c.SessionID]
		if s == nil {
			s = &span{first: c.At, last: c.At}
			u.spans[c.SessionID] = s
		}
		if c.At.Before(s.first) {
			s.first = c.At
		}
		if c.At.After(s.last) {
			s.last = c.At
		}
	}
	switch {
	case n == 0:
		u.outside.add(c)
	case n > 1:
		u.ambig.add(c)
	default:
		a := u.accs[hit]
		a.all.add(c)
		a.sessions[c.SessionID] = true
		agent := "main"
		if c.Role == "sub" {
			a.sub.add(c)
			agent = c.AgentType
			if agent == "" {
				agent = "(sub)"
			}
		} else {
			a.main.add(c)
		}
		if a.byAgent[agent] == nil {
			a.byAgent[agent] = &Usage{}
		}
		a.byAgent[agent].add(c)
	}
}

// Report returns the usage of each window and the session counts. It does not
// depend on the order of the calls.
func (u *UnitAggregator) Report() UnitReport {
	r := UnitReport{Before: u.before, Outside: u.outside, Ambiguous: u.ambig, Total: u.total, Rows: []UnitRow{}}
	if !u.since.IsZero() {
		r.Since = u.since.Format("2006-01-02")
	}
	if !u.logStart.IsZero() {
		r.LogStart = u.logStart.UTC().Format(time.RFC3339)
		r.LogEnd = u.logEnd.UTC().Format(time.RFC3339)
	}
	for i, w := range u.windows {
		a := u.accs[i]
		row := UnitRow{
			Work: w.Work, Units: append([]string(nil), w.Units...), Commit: w.Hash,
			Closed: w.End.UTC().Format(time.RFC3339), Sessions: len(a.sessions),
			// Calls before the first log are missing from a window that opens before it.
			Partial: w.Start.IsZero() || w.Start.Before(u.logStart),
			Usage:   a.all, Main: a.main, Sub: a.sub, ByAgentType: []AgentUsage{},
		}
		if !w.Start.IsZero() {
			row.Opened = w.Start.UTC().Format(time.RFC3339)
		}
		for agent, use := range a.byAgent {
			row.ByAgentType = append(row.ByAgentType, AgentUsage{Agent: agent, Usage: *use})
		}
		sort.Slice(row.ByAgentType, func(i, j int) bool {
			x, y := row.ByAgentType[i], row.ByAgentType[j]
			if x.Context != y.Context {
				return x.Context > y.Context
			}
			return x.Agent < y.Agent
		})
		r.Units += len(w.Units)
		r.Rows = append(r.Rows, row)
	}
	r.Sessions = u.sessionStats()
	return r
}

// sessionStats puts each closing commit in the session whose span holds it; when
// several do, in the one that started last, which is the one at work.
func (u *UnitAggregator) sessionStats() SessionStats {
	ids := make([]string, 0, len(u.spans))
	for id := range u.spans {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	closed := map[string]int{}
	var s SessionStats
	for _, w := range u.windows {
		best := ""
		for _, id := range ids {
			sp := u.spans[id]
			if w.End.Before(sp.first) || w.End.After(sp.last) {
				continue
			}
			if best == "" || sp.first.After(u.spans[best].first) {
				best = id
			}
		}
		if best == "" {
			s.UnitsOutside += len(w.Units)
			continue
		}
		closed[best] += len(w.Units)
		s.UnitsInside += len(w.Units)
	}
	s.Sessions = len(ids)
	for _, id := range ids {
		s.ByUnitsClosed[min(closed[id], 3)]++
	}
	return s
}
