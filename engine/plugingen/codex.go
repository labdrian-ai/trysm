package plugingen

// The plugin for Codex CLI, plugins/trysm-codex/ (trysm-codex-10): the files of the Claude Code plugin less
// those Codex has no use for, with hooks files and a manifest of its own. The texts are those of the Claude
// Code plugin with the table of codex_texts.go applied.
//
// What a plugin of Codex cannot carry is written under setup/, for the skill codex-setup to install: an agent
// file for each agent and the command rules (trysm-codex-21). Codex refuses an agent file with a key it does
// not know, ignores a sandbox or a list of tools there, and takes the model of the session when the file names
// none, so a file holds only what Codex applies.

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/settings"
)

// CodexDir is the root of the plugin for Codex, relative to the repository.
const CodexDir = Dir + "-codex"

// codexManifestDir is the folder of that plugin that is written by hand.
const codexManifestDir = ".codex-plugin"

// codexLeftOut are the files and, with a trailing slash, the folders of the Claude Code plugin that the one
// for Codex does not hold: a plugin of Codex has no output style; permissions, presets and update only handle
// what is Claude Code's (trysm-codex-11); Codex lists _shared/SKILL.md as a skill; capture.sh runs on a tool
// Codex has not; and the scripts served only what is cut. The hooks files are its own. Nor can a plugin of
// Codex carry agents: their sources go through the texts and become files under setup/ (codexSetup).
var codexLeftOut = []string{
	"output-styles/", "skills/permissions/", "skills/presets/", "skills/update/",
	"skills/_shared/SKILL.md", "hooks/capture.sh", claudeHooksFile,
	"scripts/dialog-table.sh", "scripts/import-dialogs.sh", "scripts/presets.sh", "scripts/redact.sed",
	"scripts/settings-write.sh", "scripts/startup-context.sh",
}

// CodexRuleForms are the words a command rule of the plugin for Codex starts with: the hook that denies a
// delivery lets a plain command through only when each delivery in it starts with one of them
// (trysm-codex-15), and the setup writes its rules from this list.
var CodexRuleForms = [][]string{
	{"git", "push"}, {"gh", "pr", "create"}, {"gh", "pr", "merge"}, {"gh", "release", "create"},
	{"gh", "release", "edit"}, {"gh", "release", "delete"}, {"gh", "release", "delete-asset"},
	{"gh", "release", "upload"},
}

// codexSessionStartPath is the script of the session start, which the plugin for Codex has of its own
// (trysm-codex-14): Codex has no options of a plugin and no driven session.
const codexSessionStartPath = "hooks/session-start.sh"

//go:embed codex-session-start.sh
var codexSessionStart []byte

// codexSetupScriptPath is the script that installs what is under setup/, which only the plugin for Codex has
// (trysm-codex-22).
const codexSetupScriptPath = "scripts/codex-setup.sh"

//go:embed codex-setup.sh
var codexSetupScript []byte

// codexSetupSkill is the skill that runs it. Its source is not in skills/, which the plugin of Claude Code
// ships.
//
//go:embed codex-setup-skill.md
var codexSetupSkill []byte

const codexSetupSkillPath = "skills/codex-setup/SKILL.md"

// CodexFiles are the files the generator writes for the plugin for Codex, in the order of their paths.
func CodexFiles(repoRoot string) ([]File, error) {
	claude, err := Files(repoRoot)
	if err != nil {
		return nil, err
	}
	shell, engine, err := settings.CodexPluginHooks()
	if err != nil {
		return nil, err
	}
	files := []File{{Path: "hooks/shell.json", Content: shell}, {Path: "hooks/engine.json", Content: engine},
		{Path: codexSetupScriptPath, Content: codexSetupScript}, {Path: codexSetupSkillPath, Content: codexSetupSkill}}
	for _, f := range claude {
		if slices.ContainsFunc(codexLeftOut, func(out string) bool {
			return f.Path == out || strings.HasSuffix(out, "/") && strings.HasPrefix(f.Path, out)
		}) {
			continue
		}
		if f.Path == codexSessionStartPath {
			f.Content = codexSessionStart
		}
		if f.Path == settings.PluginDownloadScript {
			// The release file is beside the manifest of the plugin that is installed.
			f.Content = bytes.ReplaceAll(f.Content, []byte(manifestDir+"/"), []byte(codexManifestDir+"/"))
		}
		files = append(files, f)
	}
	slices.SortFunc(files, byPath)
	if err := codexTexts(files); err != nil {
		return nil, err
	}
	files, err = codexSetup(files)
	if err != nil {
		return nil, err
	}
	policies, err := codexFrontMatter(files)
	if err != nil {
		return nil, err
	}
	files = append(files, policies...)
	slices.SortFunc(files, byPath)
	return files, nil
}

const (
	codexSetupDir  = "setup/"
	codexRulesFile = codexSetupDir + "rules/" + brand.Name + ".rules"
)

// agentKeysCut are the front matter keys of an agent that its file for Codex does not hold: the models are
// Claude's, and Codex has no list of tools and nothing that keeps AGENTS.md from an agent.
var agentKeysCut = []string{"model", "tools", "omitClaudeMd"}

// agentEfforts are the efforts of a source that Codex takes by the same name. Codex takes any other word
// as a model's own, with no warning.
var agentEfforts = []string{"low", "medium", "high", "xhigh", "max"}

// agentCommandNote goes into an agent that runs the command: Codex does not put it on the PATH, and a
// subagent does not get the text of the session start, which says where the plugin is.
const agentCommandNote = "`" + brand.Name + "` in a command is `<plugin>/bin/" + brand.Name + "`, where `<plugin>` is the folder of the " +
	brand.Name + " plugin, two folders above the folder of any SKILL.md of a " + brand.Name + " skill, whose paths Codex lists to you; " +
	"write that absolute path in its place: Codex does not put it on the PATH."

// tomlEscape writes what a TOML basic string cannot hold as it is: a backslash, a quote and a control
// character. Every quote is escaped, so that no three of them end a string of several lines. A new line and a
// tab stay, as such a string holds them.
func tomlEscape(text string) string {
	var out strings.Builder
	for _, r := range text {
		switch {
		case r == '\\' || r == '"':
			out.WriteByte('\\')
			out.WriteRune(r)
		case r == '\r':
			out.WriteString(`\r`)
		case r != '\n' && r != '\t' && (r < 0x20 || r == 0x7f):
			fmt.Fprintf(&out, `\u%04X`, r)
		default:
			out.WriteRune(r)
		}
	}
	return out.String()
}

// tomlLine is text as a TOML basic string of one line.
func tomlLine(text string) string {
	return `"` + strings.NewReplacer("\n", `\n`, "\t", `\t`).Replace(tomlEscape(text)) + `"`
}

// codexAgent writes the agent name of the source content as a file of Codex. What it cannot read or write is
// an error, so that nothing of a source is dropped or changed unseen.
func codexAgent(name string, content []byte) ([]byte, error) {
	if !utf8.Valid(content) {
		return nil, errors.New("it is not UTF-8")
	}
	rest, fenced := strings.CutPrefix(string(content), "---\n")
	front, body, closed := strings.Cut(rest, "\n---\n")
	if !fenced || !closed {
		return nil, errors.New("it has no front matter between two --- lines")
	}
	var problems []error
	say := func(format string, args ...any) { problems = append(problems, fmt.Errorf(format, args...)) }

	keys := map[string]string{}
	for _, line := range strings.Split(front, "\n") {
		m := frontMatterKey.FindStringSubmatch(line)
		if m == nil {
			say("the front matter line %q is no key", line)
			continue
		}
		key, value := m[1], strings.Trim(m[2], " ")
		if _, twice := keys[key]; twice {
			say("the front matter key %q is written twice", key)
		}
		keys[key] = value
		switch {
		case key == "name" || key == "description" || key == "effort" || key == "skills" || slices.Contains(agentKeysCut, key):
		default:
			say("the front matter key %q is neither written for Codex nor cut on purpose", key)
		}
	}
	// A plain value of YAML, which is all that is read here.
	plain := func(key string) string {
		value := keys[key]
		if value == "" || strings.ContainsAny(value[:1], "\"'|>[{&*!%@`#") || strings.Contains(value, " #") {
			say("the front matter key %q needs a value in one line, with no quotes and no comment: %q", key, value)
		}
		return value
	}
	if keys["name"] != name {
		say("the front matter name is %q, not %q", keys["name"], name)
	}
	description := plain("description")

	body = strings.TrimLeft(body, "\n")
	out := ""
	// A comment of the source, the attribution of a copied agent, is a comment of the file.
	if first, after, ok := strings.Cut(body, "\n"); ok {
		if comment, opened := strings.CutPrefix(first, "<!-- "); opened {
			if comment, ended := strings.CutSuffix(comment, " -->"); ended && tomlEscape(comment) == comment {
				out, body = "# "+comment+"\n", strings.TrimLeft(after, "\n")
			}
		}
	}
	out += "name = " + tomlLine(brand.Name+"-"+name) + "\ndescription = " + tomlLine(description) + "\n"
	if effort, ok := keys["effort"]; ok {
		if !slices.Contains(agentEfforts, effort) {
			say("the effort %q is none of %s", effort, strings.Join(agentEfforts, ", "))
		}
		out += "model_reasoning_effort = " + tomlLine(effort) + "\n"
	}
	// Claude Code loads the skills of the key before the agent starts; in Codex its text has to send it to them.
	if skills, ok := keys["skills"]; ok {
		list, opened := strings.CutPrefix(skills, "[")
		list, ended := strings.CutSuffix(list, "]")
		if !opened || !ended {
			say("the front matter key \"skills\" is no list in one line: %q", skills)
		}
		for _, skill := range strings.Split(list, ",") {
			if skill = strings.TrimSpace(skill); skill != "" && !strings.Contains(body, "`"+dollar+skill+"`") {
				say("the front matter loads the skill %q, and no text sends the agent of Codex to read it", skill)
			}
		}
	}
	if runsCommand.MatchString(body) {
		body = strings.TrimRight(body, "\n") + "\n\n" + agentCommandNote + "\n"
	}
	if strings.TrimSpace(body) == "" {
		say("it has no instructions")
	}
	if err := errors.Join(problems...); err != nil {
		return nil, err
	}
	// A new line right after the opening quotes is not part of the string.
	return []byte(out + "developer_instructions = \"\"\"\n" + tomlEscape(body) + "\"\"\"\n"), nil
}

// codexRules are the command rules: Codex asks before each delivery that starts with one of CodexRuleForms,
// and hooks/ask.sh lets through no other (trysm-codex-15). Codex checks each example as it loads the file.
func codexRules() []byte {
	// Reads of each program, which no rule may match.
	reads := map[string]string{
		"git": `"git status", "git fetch"`,
		"gh":  `"gh pr view 1", "gh release view v1"`,
	}
	var out strings.Builder
	out.WriteString("# The command rules of " + brand.Name + ", written by its generator: Codex asks before a delivery.\n")
	for _, form := range CodexRuleForms {
		words := make([]string, len(form))
		for i, word := range form {
			words[i] = fmt.Sprintf("%q", word)
		}
		fmt.Fprintf(&out, "\nprefix_rule(\n    pattern = [%s],\n    decision = \"prompt\",\n"+
			"    justification = \"%s: a push, a pull request, a merge and a release are the person's decisions\",\n"+
			"    match = [%q],\n    not_match = [%s],\n)\n",
			strings.Join(words, ", "), brand.Name, strings.Join(form, " "), reads[form[0]])
	}
	return []byte(out.String())
}

// codexSetup turns each agent of files, whose texts the table already changed, into its file of Codex, and
// adds the command rules.
func codexSetup(files []File) ([]File, error) {
	var problems []error
	for i, f := range files {
		source, ok := strings.CutPrefix(f.Path, "agents/")
		if !ok {
			continue
		}
		name := strings.TrimSuffix(source, ".md")
		content, err := codexAgent(name, f.Content)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", f.Path, err))
			continue
		}
		files[i] = File{Path: codexSetupDir + "agents/" + brand.Name + "-" + name + ".toml", Content: content}
	}
	if err := errors.Join(problems...); err != nil {
		return nil, fmt.Errorf("plugin: an agent cannot be written for Codex: %w", err)
	}
	return append(files, File{Path: codexRulesFile, Content: codexRules()}), nil
}
