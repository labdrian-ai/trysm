package telemetry

import (
	"math/rand"
	"reflect"
	"testing"
	"time"
)

func runCall(minute int, session, role, agent, skill string, context, asks int64) Call {
	return Call{At: at("2026-12-10T10:00:00Z").Add(time.Duration(minute) * time.Minute), SessionID: session, Role: role, AgentType: agent, Skill: skill, Input: context, Output: 1, Asks: asks}
}

func runFixture() []Call {
	return []Call{
		runCall(0, "s1", "main", "", "", 1, 0),             // before the run: not in it
		runCall(5, "s1", "main", "", "trysm:close", 10, 0), // run 1 starts
		runCall(6, "s1", "sub", "trysm:auditor", "", 100, 0),
		runCall(7, "s1", "sub", "", "", 1000, 0),
		runCall(20, "s1", "main", "", "", 10000, 2),
		runCall(21, "s1", "main", "", "playbook:audit", 20000, 0), // another skill ends run 1 and starts run 2
		runCall(22, "s1", "sub", "trysm:auditor", "", 100000, 0),
		runCall(80, "s1", "main", "", "", 7, 0),               // 58 minutes of silence ends run 2
		runCall(81, "s1", "main", "", "audit-learning", 3, 0), // not a skill asked for, and it is not the start of anything
		runCall(10, "s2", "main", "", "audit", 5, 1),          // a run that ends with its session
		runCall(11, "s2", "main", "", "dataviz", 5, 0),        // a skill that is not asked for, but it ends the run
	}
}

func runReport(calls []Call) SkillRunReport {
	a := NewSkillRunAggregator([]string{"audit", "close"}, at("2026-12-10T00:00:00Z"))
	for _, c := range calls {
		a.Add(c)
	}
	return a.Report()
}

func TestSkillRuns(t *testing.T) {
	r := runReport(runFixture())
	if len(r.Runs) != 3 || r.Since != "2026-12-10" {
		t.Fatalf("%+v", r)
	}
	// Runs are oldest first: s1's close at minute 5, s2's audit at 10, s1's audit at 21.
	first, second, third := r.Runs[0], r.Runs[2], r.Runs[1] // the run of s2 started between the two of s1
	if first.Skill != "close" || first.End != "next-skill" || first.Minutes != 15 ||
		first.Usage != (Usage{Calls: 4, Context: 11110, Output: 4, Asks: 2}) ||
		first.Sub != (Usage{Calls: 2, Context: 1100, Output: 2}) || first.Main.Calls != 2 {
		t.Errorf("close run = %+v", first)
	}
	wantExplorers := []AgentUsage{{"(sub)", Usage{Calls: 1, Context: 1000, Output: 1}}, {"trysm:auditor", Usage{Calls: 1, Context: 100, Output: 1}}}
	if !reflect.DeepEqual(first.Explorers, wantExplorers) {
		t.Errorf("explorers = %+v", first.Explorers)
	}
	if third.Skill != "audit" || third.End != "next-skill" || third.Usage.Calls != 1 {
		t.Errorf("s2 run = %+v", third)
	}
	if second.Skill != "audit" || second.End != "idle" || second.Minutes != 1 || second.Usage.Context != 120000 || second.Usage.Calls != 2 {
		t.Errorf("audit run = %+v", second)
	}
	wantTotals := []SkillTotals{
		{Skill: "audit", Runs: 2, Usage: Usage{Calls: 3, Context: 120005, Output: 3, Asks: 1}, Sub: Usage{Calls: 1, Context: 100000, Output: 1}},
		{Skill: "close", Runs: 1, Usage: first.Usage, Sub: first.Sub},
	}
	if !reflect.DeepEqual(r.Skills, wantTotals) {
		t.Errorf("skills = %+v", r.Skills)
	}
}

func TestSkillRunEndsWithItsSession(t *testing.T) {
	r := runReport([]Call{runCall(1, "s", "main", "", "trysm:audit", 1, 0), runCall(2, "s", "main", "", "", 1, 0)})
	if len(r.Runs) != 1 || r.Runs[0].End != "session-end" || r.Runs[0].Usage.Calls != 2 {
		t.Fatalf("%+v", r.Runs)
	}
}

func TestSkillRunsDoNotDependOnTheOrderOfTheCalls(t *testing.T) {
	want := runReport(runFixture())
	rng := rand.New(rand.NewSource(3))
	for i := 0; i < 20; i++ {
		calls := runFixture()
		rng.Shuffle(len(calls), func(a, b int) { calls[a], calls[b] = calls[b], calls[a] })
		if got := runReport(calls); !reflect.DeepEqual(got, want) {
			t.Fatalf("shuffle %d changed the report", i)
		}
	}
	// Two calls at the same time: the one that loads the skill starts the run.
	tie := runReport([]Call{runCall(1, "s", "main", "", "", 1, 0), runCall(1, "s", "main", "", "close", 2, 0)})
	if len(tie.Runs) != 1 || tie.Runs[0].Usage.Calls != 2 {
		t.Fatalf("%+v", tie.Runs)
	}
}

func TestSkillRunsLeaveOutCallsBeforeSinceAndCallsWithNoTime(t *testing.T) {
	a := NewSkillRunAggregator([]string{"close"}, at("2026-12-11T00:00:00Z"))
	a.Add(runCall(5, "s", "main", "", "close", 1, 0)) // 2026-12-10: before since
	a.Add(Call{SessionID: "s", Skill: "close"})
	if r := a.Report(); len(r.Runs) != 0 || len(r.Skills) != 1 || r.Skills[0].Runs != 0 {
		t.Fatalf("%+v", r)
	}
}

func TestBaseSkill(t *testing.T) {
	for in, want := range map[string]string{"trysm:close": "close", "close": "close", "a:b:c": "c", "": ""} {
		if got := baseSkill(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}
