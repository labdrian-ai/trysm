package plugingen_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// U5 of trysm-standalone: the skills permissions, presets, release, suggest and update. What each does is
// upstream's; these tests pin what changed with the name (trysm-standalone-18, -19).

// update updates trysm, the plugin this one is, and no other: it takes the installs whose id starts with
// `trysm@` and updates `trysm@<marketplace>`.
func TestUpdateUpdatesTheTrysmPlugin(t *testing.T) {
	for _, rel := range []string{"skills/update/SKILL.md", "plugins/trysm/skills/update/SKILL.md"} {
		text := skillText(t, rel)
		for _, want := range []string{
			"whose `id` starts with `trysm@`",
			"`claude plugin marketplace update <marketplace>`",
			"`claude plugin update trysm@<marketplace>`",
			"`/trysm:update`",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("%s does not hold %q", rel, want)
			}
		}
		if strings.Contains(strings.ToLower(strings.Replace(text, credit, "", 1)), "playbook@") {
			t.Errorf("%s names an install of playbook", rel)
		}
	}
}

// suggest sends its issue to the repository that plugin.json names, and the plugin's own plugin.json names
// this one's: nothing of the skill spells it.
func TestSuggestTakesItsRepositoryFromPluginJSON(t *testing.T) {
	for _, rel := range []string{"skills/suggest", "plugins/trysm/skills/suggest"} {
		body := skillText(t, rel+"/SKILL.md") + skillText(t, rel+"/references/steps.md")
		if !strings.Contains(body, "Read the field `repository` of `${CLAUDE_PLUGIN_ROOT}/.claude-plugin/plugin.json`") {
			t.Errorf("%s does not read the field repository of the plugin's plugin.json", rel)
		}
		if strings.Contains(body, "labdrian-ai/trysm") {
			t.Errorf("%s spells the repository it sends to", rel)
		}
	}
	manifest := skillText(t, "plugins/trysm/.claude-plugin/plugin.json")
	if !regexp.MustCompile(`"repository": *"https://github.com/labdrian-ai/trysm"`).MatchString(manifest) {
		t.Errorf("plugin.json does not name https://github.com/labdrian-ai/trysm as the repository")
	}
}

// The fallback link of suggest names templates that exist, and every input and textarea of them is a heading
// the skill writes, so the text the user pastes lands in the field of the same name (user-suggestions-4, -6, -9).
func TestTheTemplatesOfSuggestMatchItsHeadings(t *testing.T) {
	body := skillText(t, "skills/suggest/SKILL.md") + skillText(t, "skills/suggest/references/steps.md")
	if !strings.Contains(body, "template=<suggest-bug.yml|suggest-idea.yml>") {
		t.Fatalf("suggest does not link to the templates suggest-bug.yml and suggest-idea.yml")
	}
	label := regexp.MustCompile(`(?m)^\s+label: (.+)$`)
	for _, name := range []string{"suggest-bug.yml", "suggest-idea.yml"} {
		raw, err := os.ReadFile(filepath.Join("..", "..", ".github", "ISSUE_TEMPLATE", name))
		if err != nil {
			t.Fatal(err)
		}
		text := string(raw)
		if strings.Contains(text, "labels") {
			t.Errorf("%s sets labels", name)
		}
		if strings.Contains(strings.ToLower(text), "playbook") {
			t.Errorf("%s names playbook", name)
		}
		// Only the fields that take text: a checkbox list is not a heading of the issue.
		for _, block := range strings.Split(text, "  - type: ")[1:] {
			if !strings.HasPrefix(block, "input") && !strings.HasPrefix(block, "textarea") {
				continue
			}
			m := label.FindStringSubmatch(block)
			if m == nil {
				t.Errorf("%s: a field has no label", name)
				continue
			}
			if !strings.Contains(body, "`### "+m[1]+"`") {
				t.Errorf("%s: suggest has no heading `### %s`", name, m[1])
			}
		}
	}
	for _, flag := range []string{"labels=", "--label"} {
		if strings.Contains(body, flag) {
			t.Errorf("suggest carries %q", flag)
		}
	}
	if regexp.MustCompile(`--title ["']<`).MatchString(body) {
		t.Errorf("suggest types the title into the command")
	}
}

// The suite of presets.sh of andresfrei/playbook v5.11.5, unchanged but for the script path, passes on the
// plugin's copy: the base folder and the verb that prints it are all the copy added (trysm-standalone-18).
func TestPresetsPassesTheSuiteItWasCopiedWith(t *testing.T) {
	repo, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", filepath.Join("testdata", "presets_test.sh"))
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + t.TempDir(), "PLUGIN_ROOT=" + filepath.Join(repo, "plugins", "trysm")}
	out, err := cmd.CombinedOutput()
	var failed []string
	ran := 0
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(line, "FAIL") {
			failed = append(failed, line)
		}
		if strings.HasPrefix(line, "ok") {
			ran++
		}
	}
	if err != nil || len(failed) > 0 {
		t.Errorf("the suite failed (%v):\n%s", err, strings.Join(failed, "\n"))
	}
	if ran == 0 {
		t.Errorf("the suite ran no case:\n%s", out)
	}
}

// The base folder of the presets is the first that applies: $PLAYBOOK_HOME, the folder playbook's presets live
// in where it exists, and $HOME/.claude/trysm where neither does (trysm-standalone-18). The verb base prints it.
func TestThePresetsBaseFolderIsTheOneThatExists(t *testing.T) {
	script := filepath.Join("shell", "scripts", "presets.sh")
	base := func(t *testing.T, home string, env ...string) string {
		t.Helper()
		cmd := exec.Command("sh", script, "base")
		cmd.Env = append([]string{"PATH=" + os.Getenv("PATH"), "HOME=" + home}, env...)
		out, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(out))
	}
	t.Run("neither folder exists", func(t *testing.T) {
		home := t.TempDir()
		if got, want := base(t, home), filepath.Join(home, ".claude", "trysm"); got != want {
			t.Errorf("base %q, want %q", got, want)
		}
	})
	t.Run("the old folder exists", func(t *testing.T) {
		home := t.TempDir()
		if err := os.MkdirAll(filepath.Join(home, ".claude", "playbook", "presets"), 0o755); err != nil {
			t.Fatal(err)
		}
		if got, want := base(t, home), filepath.Join(home, ".claude", "playbook"); got != want {
			t.Errorf("base %q, want %q", got, want)
		}
	})
	t.Run("both exist: the old one stays where a project holds it", func(t *testing.T) {
		home := t.TempDir()
		for _, d := range []string{"playbook", "trysm"} {
			if err := os.MkdirAll(filepath.Join(home, ".claude", d), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		if got, want := base(t, home), filepath.Join(home, ".claude", "playbook"); got != want {
			t.Errorf("base %q, want %q", got, want)
		}
	})
	t.Run("PLAYBOOK_HOME wins", func(t *testing.T) {
		home := t.TempDir()
		if err := os.MkdirAll(filepath.Join(home, ".claude", "playbook"), 0o755); err != nil {
			t.Fatal(err)
		}
		other := filepath.Join(t.TempDir(), "presets-home")
		if got := base(t, home, "PLAYBOOK_HOME="+other); got != other {
			t.Errorf("base %q, want %q", got, other)
		}
	})
}

// permissions and presets say where a preset lives by asking the script, so neither names a folder that the
// base resolution may change.
func TestPermissionsAndPresetsAskTheScriptForThePresetsFolder(t *testing.T) {
	for _, name := range []string{"permissions", "presets"} {
		body := skillBody(t, name)
		if !strings.Contains(body, `presets.sh" base`) {
			t.Errorf("skill %s does not ask presets.sh for the base folder", name)
		}
		if regexp.MustCompile(`~/\.claude/(playbook|trysm)`).MatchString(body) {
			t.Errorf("skill %s names the folder of the presets", name)
		}
	}
}
