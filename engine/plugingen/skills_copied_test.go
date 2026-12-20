package plugingen_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// copiedSkills are the skills of the playbook layer that the plugin carries so far, copied from
// andresfrei/playbook v5.11.5 (trysm-standalone-2); U3 brings define and close.
var copiedSkills = []string{"define", "close"}

// skillFiles are the files of a copied skill that the agent reads.
func skillFiles(name string) []string {
	return []string{"skills/" + name + "/SKILL.md", "skills/" + name + "/references/steps.md"}
}

func skillText(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// credit is the one line of a copied skill that may spell playbook: it names the origin and its license
// (trysm-standalone-1); NOTICE and LICENSES carry the full credit.
const credit = "<!-- Copied from andresfrei/playbook v5.11.5 (MIT) and changed by labdrian-ai; see NOTICE. -->"

// A copied skill spells no name of playbook but in its credit: the wiki folder is read from the project
// (trysm-standalone-3, -4) and the agents are the plugin's.
func TestACopiedSkillSpellsNoNameOfPlaybookButInItsCredit(t *testing.T) {
	for _, name := range copiedSkills {
		files := append(skillFiles(name), "plugins/trysm/skills/"+name+"/SKILL.md", "plugins/trysm/skills/"+name+"/references/steps.md")
		for _, rel := range files {
			text := skillText(t, rel)
			if strings.HasSuffix(rel, "SKILL.md") {
				if strings.Count(text, credit) != 1 {
					t.Errorf("%s does not hold its credit once", rel)
				}
				text = strings.Replace(text, credit, "", 1)
			}
			if strings.Contains(strings.ToLower(text), "playbook") {
				t.Errorf("%s names playbook outside its credit", rel)
			}
		}
	}
}

// The plugin's copy of a copied skill names the plugin's agents, as every shipped skill that names one.
func TestACopiedSkillLaunchesTheAgentsOfThePlugin(t *testing.T) {
	for _, name := range copiedSkills {
		text := skillText(t, "plugins/trysm/skills/"+name+"/SKILL.md")
		if !strings.Contains(text, "`reviewer`") || !strings.Contains(text, "`trysm:reviewer`") {
			t.Errorf("skill %s: the plugin's copy does not tie `reviewer` to `trysm:reviewer`", name)
		}
		if !strings.Contains(skillText(t, "skills/"+name+"/references/steps.md"), "`reviewer`") {
			t.Errorf("skill %s: its steps no longer launch `reviewer`, so this test names nothing", name)
		}
	}
}

// wikiCommand is the command a skill gives to read the wiki folder.
var wikiCommand = regexp.MustCompile("run `(sh -c '[^`]+)`")

// A copied skill finds the wiki folder with the command it states, and checks that folder: the command,
// run from a project with the layouts of trysm-standalone-3, -4 and -9, prints the folder the layer reads.
func TestACopiedSkillReadsTheWikiFolderOfTheProject(t *testing.T) {
	pluginRoot, err := filepath.Abs("shell")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range copiedSkills {
		text := skillText(t, "skills/"+name+"/SKILL.md")
		steps := skillText(t, "skills/"+name+"/references/steps.md")
		found := wikiCommand.FindStringSubmatch(text)
		if found == nil {
			t.Errorf("skill %s states no command that reads the wiki folder", name)
			continue
		}
		if !strings.Contains(steps, `sh "${CLAUDE_PLUGIN_ROOT}/scripts/check-wiki.sh" <wiki>`) {
			t.Errorf("skill %s does not run check-wiki.sh on <wiki>", name)
		}
		if strings.Contains(text+steps, "docs/") {
			t.Errorf("skill %s names a folder under docs/: it must say <wiki>", name)
		}
		for _, l := range layouts {
			t.Run(name+"/"+l.name, func(t *testing.T) {
				root := l.build(t)
				cmd := exec.Command("sh", "-c", strings.ReplaceAll(found[1], `${CLAUDE_PLUGIN_ROOT}`, pluginRoot))
				cmd.Dir = root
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
