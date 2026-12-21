package telemetry

import (
	"encoding/json"
	"sort"
	"strings"
	"time"
)

// SkillRunGap is the silence that ends a run of a skill: 30 minutes with no
// call of its session.
const SkillRunGap = 30 * time.Minute

// Run endings.
const (
	endSessionEnd = "session-end"
	endIdle       = "idle"
	endNextSkill  = "next-skill"
)

// SkillRun is one run of a skill: the calls of one session from the one that
// loaded the skill with the Skill tool, main thread and subagents, to the last
// call before the session goes quiet for SkillRunGap, loads another skill, or
// ends. Explorers are the subagent calls of the run by agent type.
type SkillRun struct {
	Skill     string       `json:"skill"`
	Started   string       `json:"started"`
	Minutes   int          `json:"minutes"`
	End       string       `json:"end"`
	Usage     Usage        `json:"usage"`
	Main      Usage        `json:"main"`
	Sub       Usage        `json:"sub"`
	Explorers []AgentUsage `json:"explorers"`
}

// SkillTotals sums the runs of one skill.
type SkillTotals struct {
	Skill string `json:"skill"`
	Runs  int    `json:"runs"`
	Usage Usage  `json:"usage"`
	Sub   Usage  `json:"sub"`
}

// SkillRunReport has the runs of the skills asked for, oldest first, and the
// sums for each skill.
type SkillRunReport struct {
	Since  string        `json:"since"`
	Skills []SkillTotals `json:"skills"`
	Runs   []SkillRun    `json:"runs"`
}

// JSON returns indented JSON terminated by a newline.
func (r SkillRunReport) JSON() ([]byte, error) {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// SkillRunAggregator keeps the calls of the period, a few words each, and cuts
// them into runs when asked for the report.
type SkillRunAggregator struct {
	since  time.Time
	skills []string
	calls  []skillCall
}

type skillCall struct {
	at                    time.Time
	session, agent, skill string
	sub                   bool
	use                   Usage
}

// less orders calls by time and, for the same time, by every other field, so
// that the order of Add never shows in a report.
func (c skillCall) less(o skillCall) bool {
	switch {
	case !c.at.Equal(o.at):
		return c.at.Before(o.at)
	case c.skill != o.skill:
		return c.skill > o.skill // the call that loads a skill first
	case c.sub != o.sub:
		return !c.sub
	case c.agent != o.agent:
		return c.agent < o.agent
	case c.use.Context != o.use.Context:
		return c.use.Context < o.use.Context
	case c.use.Output != o.use.Output:
		return c.use.Output < o.use.Output
	}
	return c.use.Asks < o.use.Asks
}

// NewSkillRunAggregator looks for the skills by their name without the plugin
// that holds them: `close` is `trysm:close` and `playbook:close`.
func NewSkillRunAggregator(skills []string, since time.Time) *SkillRunAggregator {
	return &SkillRunAggregator{since: since, skills: append([]string(nil), skills...)}
}

// Add keeps c when it has a time on or after since.
func (a *SkillRunAggregator) Add(c Call) {
	if c.At.IsZero() || c.At.Before(a.since) {
		return
	}
	k := skillCall{at: c.At, session: c.SessionID, agent: c.AgentType, skill: c.Skill, sub: c.Role == "sub"}
	k.use.add(c)
	a.calls = append(a.calls, k)
}

// baseSkill is the name of a skill without its plugin.
func baseSkill(name string) string {
	if i := strings.LastIndex(name, ":"); i >= 0 {
		return name[i+1:]
	}
	return name
}

func (a *SkillRunAggregator) wants(skill string) (string, bool) {
	base := baseSkill(skill)
	for _, s := range a.skills {
		if s == base {
			return s, true
		}
	}
	return "", false
}

// Report cuts each session into runs. It does not depend on the order of Add.
func (a *SkillRunAggregator) Report() SkillRunReport {
	r := SkillRunReport{Skills: []SkillTotals{}, Runs: []SkillRun{}}
	if !a.since.IsZero() {
		r.Since = a.since.Format("2006-01-02")
	}
	sessions := map[string][]skillCall{}
	for _, c := range a.calls {
		sessions[c.session] = append(sessions[c.session], c)
	}
	ids := make([]string, 0, len(sessions))
	for id := range sessions {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	totals := map[string]*SkillTotals{}
	for _, id := range ids {
		list := sessions[id]
		sort.Slice(list, func(i, j int) bool { return list[i].less(list[j]) })
		for i := 0; i < len(list); i++ {
			skill, ok := a.wants(list[i].skill)
			if !ok {
				continue
			}
			run := SkillRun{Skill: skill, Started: list[i].at.UTC().Format(time.RFC3339), End: endSessionEnd}
			by := map[string]*Usage{}
			end := i
			for j := i; j < len(list); j++ {
				if j > i {
					if list[j].skill != "" {
						run.End = endNextSkill
						break
					}
					if list[j].at.Sub(list[j-1].at) > SkillRunGap {
						run.End = endIdle
						break
					}
				}
				end = j
				c := list[j]
				run.Usage.merge(c.use)
				agent := "main"
				if c.sub {
					run.Sub.merge(c.use)
					if agent = c.agent; agent == "" {
						agent = "(sub)"
					}
				} else {
					run.Main.merge(c.use)
				}
				if by[agent] == nil {
					by[agent] = &Usage{}
				}
				by[agent].merge(c.use)
			}
			run.Minutes = int(list[end].at.Sub(list[i].at) / time.Minute)
			run.Explorers = []AgentUsage{}
			for agent, use := range by {
				if agent != "main" {
					run.Explorers = append(run.Explorers, AgentUsage{Agent: agent, Usage: *use})
				}
			}
			sort.Slice(run.Explorers, func(x, y int) bool {
				e1, e2 := run.Explorers[x], run.Explorers[y]
				if e1.Context != e2.Context {
					return e1.Context > e2.Context
				}
				return e1.Agent < e2.Agent
			})
			r.Runs = append(r.Runs, run)
			t := totals[skill]
			if t == nil {
				t = &SkillTotals{Skill: skill}
				totals[skill] = t
			}
			t.Runs++
			t.Usage.merge(run.Usage)
			t.Sub.merge(run.Sub)
			i = end // the calls of a run are not the start of another
		}
	}
	for _, s := range a.skills {
		if t := totals[s]; t != nil {
			r.Skills = append(r.Skills, *t)
		} else {
			r.Skills = append(r.Skills, SkillTotals{Skill: s})
		}
	}
	sort.SliceStable(r.Runs, func(i, j int) bool {
		if r.Runs[i].Started != r.Runs[j].Started {
			return r.Runs[i].Started < r.Runs[j].Started
		}
		return r.Runs[i].Skill < r.Runs[j].Skill
	})
	return r
}

func (u *Usage) merge(o Usage) {
	u.Calls += o.Calls
	u.Context += o.Context
	u.Output += o.Output
	u.Asks += o.Asks
}
