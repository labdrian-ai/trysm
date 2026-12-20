package plugingen_test

// The skills of trysm that read the works of a project, other than the copied ones, name no wiki folder: they say
// <wiki>/works and give the command that reads the folder, as the copied skills do (trysm-standalone-15, -24).

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// worksSkills are the skills that name the folder of the works of a project, each with whether it runs check-wiki.sh.
var worksSkills = map[string]bool{"branch-pr": false, "role-chain": false, "work-unit-commits": false, "procedure-learning": true}

func TestASkillThatReadsTheWorksNamesNoWikiFolderAndReadsItFromTheProject(t *testing.T) {
	pluginRoot, err := filepath.Abs("shell")
	if err != nil {
		t.Fatal(err)
	}
	for name, runsCheck := range worksSkills {
		for _, prefix := range []string{"", "plugins/trysm/"} {
			var body []string
			for _, rel := range skillFiles(t, name) {
				body = append(body, skillText(t, prefix+rel))
			}
			text := strings.Join(body, "\n")
			if wikiFolder.MatchString(text) {
				t.Errorf("%s%s names a wiki folder: it must say <wiki>", prefix, name)
			}
			if !strings.Contains(text, "<wiki>/works") && !strings.Contains(text, "folder that holds those works") {
				t.Errorf("%s%s does not read the works of the project", prefix, name)
			}
			if has := strings.Contains(text, `sh "${CLAUDE_PLUGIN_ROOT}/scripts/check-wiki.sh" <wiki>`); has != runsCheck {
				t.Errorf("%s%s: running check-wiki.sh on <wiki> is %v, want %v", prefix, name, has, runsCheck)
			}
		}
		found := wikiCommand.FindStringSubmatch(skillText(t, "skills/"+name+"/SKILL.md"))
		if found == nil {
			t.Errorf("skill %s states no command that reads the wiki folder", name)
			continue
		}
		for _, l := range layouts {
			t.Run(name+"/"+l.name, func(t *testing.T) {
				cmd := exec.Command("sh", "-c", strings.ReplaceAll(found[1], `${CLAUDE_PLUGIN_ROOT}`, pluginRoot))
				cmd.Dir = l.build(t)
				out, err := cmd.Output()
				if err != nil {
					t.Fatal(err)
				}
				if got := strings.TrimSpace(string(out)); got != l.want {
					t.Errorf("the command printed %q, want %q", got, l.want)
				}
			})
		}
	}
}
