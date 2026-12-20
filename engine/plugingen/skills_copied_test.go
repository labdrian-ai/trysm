package plugingen_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// copiedSkills are the skills of the playbook layer that the plugin carries, copied from
// andresfrei/playbook v5.11.5 (trysm-standalone-2): U3 brings define and close, U4 audit and audit-learning, U5
// the five last. Each maps to the agents its steps launch, which the plugin's copy ties to their plugin names.
var copiedSkills = map[string][]string{
	"define":         {"reviewer"},
	"close":          {"reviewer"},
	"audit":          {"auditor"},
	"audit-learning": nil,
	"permissions":    nil,
	"presets":        nil,
	"release":        nil,
	"suggest":        nil,
	"update":         nil,
}

// wikiSkills are the copied skills that read the wiki folder of the project, each with whether its steps also run
// check-wiki.sh on it. The others touch no wiki and name no folder of it.
var wikiSkills = map[string]bool{"define": true, "close": true, "audit": true, "audit-learning": true, "release": false}

// copiedAgents are the agents of the playbook layer that the plugin carries, copied from the same release.
var copiedAgents = []string{"auditor"}

// skillFiles are the files of a copied skill that the agent reads: its SKILL.md and each file of its references/.
func skillFiles(t *testing.T, name string) []string {
	t.Helper()
	files := []string{"skills/" + name + "/SKILL.md"}
	entries, err := os.ReadDir(filepath.Join("..", "..", "skills", name, "references"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	for _, e := range entries {
		files = append(files, "skills/"+name+"/references/"+e.Name())
	}
	sort.Strings(files)
	return files
}

// skillBody is the text the agent reads of a copied skill: its SKILL.md and its references, joined.
func skillBody(t *testing.T, name string) string {
	t.Helper()
	var parts []string
	for _, rel := range skillFiles(t, name) {
		parts = append(parts, skillText(t, rel))
	}
	return strings.Join(parts, "\n")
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
	for name := range copiedSkills {
		var files []string
		for _, rel := range skillFiles(t, name) {
			files = append(files, rel, "plugins/trysm/"+rel)
		}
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

// The plugin's copy of a copied skill names the plugin's agents, as every shipped skill that names one: the
// steps launch the agent by its short name, and the note the plugin appends gives the name to launch.
func TestACopiedSkillLaunchesTheAgentsOfThePlugin(t *testing.T) {
	for name, agents := range copiedSkills {
		text := skillText(t, "plugins/trysm/skills/"+name+"/SKILL.md")
		steps := skillBody(t, name)
		for _, agent := range agents {
			if !strings.Contains(text, "`trysm:"+agent+"`") {
				t.Errorf("skill %s: the plugin's copy does not tie `%s` to `trysm:%s`", name, agent, agent)
			}
			if !strings.Contains(text+steps, "`"+agent+"`") {
				t.Errorf("skill %s: its text no longer names `%s`, so this test names nothing", name, agent)
			}
		}
		if len(agents) == 0 && strings.Contains(text, "## Agent names in the plugin") {
			t.Errorf("skill %s names no agent, and its plugin copy carries the note of agent names", name)
		}
	}
}

// A copied agent spells no name of playbook but in its credit, and the plugin carries the same file.
func TestACopiedAgentSpellsNoNameOfPlaybookButInItsCredit(t *testing.T) {
	for _, name := range copiedAgents {
		own := skillText(t, "agents/"+name+".md")
		if got := skillText(t, "plugins/trysm/agents/"+name+".md"); got != own {
			t.Errorf("agent %s: the plugin's copy differs from agents/%s.md", name, name)
		}
		if strings.Count(own, credit) != 1 {
			t.Errorf("agent %s does not hold its credit once", name)
		}
		if strings.Contains(strings.ToLower(strings.Replace(own, credit, "", 1)), "playbook") {
			t.Errorf("agent %s names playbook outside its credit", name)
		}
	}
}

// wikiCommand is the command a skill gives to read the wiki folder.
var wikiCommand = regexp.MustCompile("run `(sh -c '[^`]+)`")

// wikiFolder is a name of the wiki folder, which no copied skill spells: it says <wiki> (trysm-standalone-15).
var wikiFolder = regexp.MustCompile(`docs/(playbook|trysm)`)

// A copied skill finds the wiki folder with the command it states, and checks that folder: the command,
// run from a project with the layouts of trysm-standalone-3, -4 and -9, prints the folder the layer reads.
func TestACopiedSkillReadsTheWikiFolderOfTheProject(t *testing.T) {
	pluginRoot, err := filepath.Abs("shell")
	if err != nil {
		t.Fatal(err)
	}
	for name := range copiedSkills {
		text := skillText(t, "skills/"+name+"/SKILL.md")
		body := skillBody(t, name)
		runsCheck, readsWiki := wikiSkills[name]
		if !readsWiki {
			if wikiFolder.MatchString(body) || strings.Contains(body, "<wiki>") || wikiCommand.MatchString(body) {
				t.Errorf("skill %s reads no wiki, and its text names the wiki folder", name)
			}
			continue
		}
		found := wikiCommand.FindStringSubmatch(text)
		if found == nil {
			t.Errorf("skill %s states no command that reads the wiki folder", name)
			continue
		}
		if has := strings.Contains(body, `sh "${CLAUDE_PLUGIN_ROOT}/scripts/check-wiki.sh" <wiki>`); has != runsCheck {
			t.Errorf("skill %s: running check-wiki.sh on <wiki> is %v, want %v", name, has, runsCheck)
		}
		if wikiFolder.MatchString(body) {
			t.Errorf("skill %s names its wiki folder: it must say <wiki>", name)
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
