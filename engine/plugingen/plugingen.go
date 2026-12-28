// Package plugingen writes plugins/trysm/, the root of the Claude Code plugin, and plugins/trysm-codex/ (CodexFiles),
// from the sources of the repository (trysm-launch-33). Claude Code copies only what is under a plugin's root and the plugin
// ships a part of the skills and agents, so the folder is generated and committed, and Check says where
// the committed copy differs.
//
// The generator owns every file of the two folders but their manifests, which are written by hand;
// release.yml writes the version into the one under .claude-plugin/.
package plugingen

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/settings"
)

// Dir is the plugin's root, relative to the repository.
const Dir = "plugins/" + brand.Name

// manifestDir is the folder of the plugin that is written by hand.
const manifestDir = ".claude-plugin"

// What the plugin ships and what it leaves out, as accepted in the inventory of the work trysm-launch
// (trysm-launch-17). A skill or agent in neither list fails the package's tests.
var (
	Skills = []string{
		"_shared", "anti-generic-design", "audit", "audit-learning", "branch-pr", "chained-pr", "close", "cognitive-doc-design", "comment-writer",
		"define", "go-testing", "issue-creation", "judgment-day", "permissions", "presets", "procedure-learning", "release", "role-chain",
		"security-audit", "skill-creator", "skill-improver", "skill-registry", "suggest", "sweeper", "systemic-issue-triage", "test-first",
		"update", "work-unit-commits",
	}
	LeftOutSkills = []string{
		"adhd-output", "chat-thread-analyzer", "memory-plan", brand.Name + "-plugin",
	}
	Agents        = []string{"auditor", "builder", "reviewer", "sweeper", "verifier"}
	LeftOutAgents = []string{"Explore"}
)

// leftOut are files of the shipped folders that stay out: the approval record of a skill is the
// repository's own.
func leftOut(rel string) bool {
	return path.Base(rel) == ".approval.json"
}

// Carries reports whether the plugin provides the file the repository holds at repoRel: a deploy leaves it
// out where the plugin is enabled, so that no skill, agent or style is there twice (trysm-launch-39).
func Carries(repoRel string) bool {
	top, rest, _ := strings.Cut(repoRel, "/")
	switch top {
	case "skills":
		skill, _, _ := strings.Cut(rest, "/")
		return slices.Contains(Skills, skill) && !leftOut(repoRel)
	case "agents":
		return slices.Contains(Agents, strings.TrimSuffix(rest, ".md"))
	case "output-styles":
		return rest == brand.OutputStyleName+".md"
	}
	return false
}

//go:embed command.sh
var command []byte

// fetchEngine is the download of the engine, which the plugin's first SessionStart hook runs.
//
//go:embed fetch-engine.sh
var fetchEngine []byte

// shellLayer is the playbook layer's shell, copied from andresfrei/playbook v5.11.5 (MIT; trysm-standalone-1,
// -2): its scripts, its rules and the helper of the hooks. Each file is written at the same path under the
// plugin's root, as a text that a hook runs with sh, so none is a program.
//
//go:embed shell
var shellLayer embed.FS

// shellRoot is the folder of shellLayer whose tree the plugin takes whole.
const shellRoot = "shell"

// namesAnAgent finds a skill that names one of the agents. "sweeper" is also the name of a skill, so it
// is not what is looked for.
var namesAnAgent = regexp.MustCompile("`(auditor|builder|reviewer|verifier)`")

// agentNames is appended to a skill that names an agent: a plugin's agents are namespaced, and another
// plugin may have a builder and a reviewer of its own.
func agentNames() string {
	names := make([]string, len(Agents))
	for i, a := range Agents {
		names[i] = "`" + brand.Name + ":" + a + "`"
	}
	return "\n## Agent names in the plugin\n\nThe agents this skill names are " + strings.Join(names, ", ") +
		" here. Launch those, not an agent of the same name from another plugin.\n"
}

// ownerRules is the source of the one rule the plugin adds to a session, and askFirstStart how the line
// that holds it begins there (peer-benchmark-32, trysm-ask-first-3).
const (
	ownerRules    = "instructions/owner-rules.md"
	askFirstStart = "- Before writing code, "
)

// askFirstRule is the ask-first line of the owner rules of the repository at repoRoot, without its list
// marker. None or more than one is an error: a reworded source must not ship a plugin with no rule.
func askFirstRule(repoRoot string) ([]byte, error) {
	text, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(ownerRules)))
	if err != nil {
		return nil, fmt.Errorf("plugin: read %s: %w", ownerRules, err)
	}
	var found []string
	for _, line := range strings.Split(string(text), "\n") {
		if strings.HasPrefix(line, askFirstStart) {
			found = append(found, strings.TrimSpace(strings.TrimPrefix(line, "- ")))
		}
	}
	if len(found) != 1 {
		return nil, fmt.Errorf("plugin: %s has %d lines that start with %q, want 1", ownerRules, len(found), askFirstStart)
	}
	return []byte(found[0] + "\n"), nil
}

// builderModeRule is the line the plugin adds to a session whose build mode is `builder` (trysm-first-use-1).
const builderModeRule = "When the build mode is `builder`, launch the agent `" + brand.Name + ":builder`, not the `builder` of another plugin: only the first is judged by the plugin's guard, which denies a launch whose prompt lacks one line `Spec: <wiki>/works/<work>/spec.md, <unit>` (`<wiki>` is `" + brand.OldWikiDir + "` or `" + brand.WikiDir + "`, the folder of the project's wiki) that cites a row of the `## Units` table of that spec.\n"

// File is a file of the plugin: its path under the plugin's root, with forward slashes, what it holds,
// and whether it is a program.
type File struct {
	Path       string
	Content    []byte
	Executable bool
}

// claudeHooksFile is the hooks file of the Claude Code plugin, under its root.
const claudeHooksFile = "hooks/hooks.json"

func byPath(a, b File) int { return strings.Compare(a.Path, b.Path) }

// Files are the files the generator writes for the repository at repoRoot, in the order of their paths.
func Files(repoRoot string) ([]File, error) {
	var files []File
	// from adds the file or the tree at rel of the repository, at the same path of the plugin.
	from := func(rel string) error {
		return filepath.WalkDir(filepath.Join(repoRoot, filepath.FromSlash(rel)), func(p string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				return nil
			}
			inRepo, err := filepath.Rel(repoRoot, p)
			if err != nil {
				return err
			}
			inRepo = filepath.ToSlash(inRepo)
			if leftOut(inRepo) {
				return nil
			}
			if !entry.Type().IsRegular() {
				return fmt.Errorf("%s is not a regular file: a plugin cannot hold a link that leads outside it", inRepo)
			}
			content, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			info, err := entry.Info()
			if err != nil {
				return err
			}
			if path.Base(inRepo) == "SKILL.md" && namesAnAgent.Match(content) {
				content = append(content, agentNames()...)
			}
			files = append(files, File{Path: inRepo, Content: content, Executable: info.Mode()&0o111 != 0})
			return nil
		})
	}
	sources := []string{"LICENSE", "NOTICE", "LICENSES", "output-styles/" + brand.OutputStyleName + ".md"}
	for _, skill := range Skills {
		sources = append(sources, "skills/"+skill)
	}
	for _, agent := range Agents {
		sources = append(sources, "agents/"+agent+".md")
	}
	for _, source := range sources {
		if err := from(source); err != nil {
			return nil, fmt.Errorf("plugin: read %s: %w", source, err)
		}
	}
	err := fs.WalkDir(shellLayer, shellRoot, func(p string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := shellLayer.ReadFile(p)
		if err != nil {
			return err
		}
		files = append(files, File{Path: strings.TrimPrefix(p, shellRoot+"/"), Content: content})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("plugin: read the shell layer: %w", err)
	}
	hooks, err := settings.PluginHooks()
	if err != nil {
		return nil, err
	}
	rule, err := askFirstRule(repoRoot)
	if err != nil {
		return nil, err
	}
	files = append(files,
		File{Path: settings.PluginAskFirstFile, Content: rule},
		File{Path: settings.PluginBuilderModeFile, Content: []byte(builderModeRule)},
		File{Path: claudeHooksFile, Content: hooks},
		File{Path: settings.PluginDownloadScript, Content: fetchEngine, Executable: true},
		File{Path: "bin/" + brand.Name, Content: command, Executable: true})
	slices.SortFunc(files, byPath)
	return files, nil
}

// committed are the files of the plugin folder at plugin that the generator owns, by their path under it.
func committed(plugin, manual string) (map[string]fs.FileMode, error) {
	out := map[string]fs.FileMode{}
	err := filepath.WalkDir(plugin, func(p string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(plugin, p)
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if rel == manual {
				return filepath.SkipDir
			}
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		out[filepath.ToSlash(rel)] = info.Mode()
		return nil
	})
	return out, err
}

// folderWithManifest is the plugin folder dir of the repository at repoRoot. It must hold its manifest in manual:
// Generate removes what it does not plan, so it does that only in a folder that is a plugin.
func folderWithManifest(repoRoot, dir, manual string) (string, error) {
	plugin := filepath.Join(repoRoot, filepath.FromSlash(dir))
	if _, err := os.Stat(filepath.Join(plugin, manual, "plugin.json")); err != nil {
		return "", fmt.Errorf("plugin: %s has no manifest: %w", dir, err)
	}
	return plugin, nil
}

// pluginFolder is the folder of the Claude Code plugin, which a release writes into.
func pluginFolder(repoRoot string) (string, error) {
	return folderWithManifest(repoRoot, Dir, manifestDir)
}

// generated is a plugin folder as it is to be and as it is: its path under the repository and on disk, the
// files planned for it and those it holds beside its manifest.
type generated struct {
	dir, path string
	files     []File
	have      map[string]fs.FileMode
}

// plan reads the two plugin folders of the repository at repoRoot and every source of their files.
func plan(repoRoot string) ([]generated, error) {
	var out []generated
	for _, p := range []struct {
		dir, manual string
		files       func(string) ([]File, error)
	}{{Dir, manifestDir, Files}, {CodexDir, codexManifestDir, CodexFiles}} {
		plugin, err := folderWithManifest(repoRoot, p.dir, p.manual)
		if err != nil {
			return nil, err
		}
		files, err := p.files(repoRoot)
		if err != nil {
			return nil, err
		}
		have, err := committed(plugin, p.manual)
		if err != nil {
			return nil, fmt.Errorf("plugin: %w", err)
		}
		out = append(out, generated{dir: p.dir, path: plugin, files: files, have: have})
	}
	return out, nil
}

// Generate writes the two plugin folders of the repository at repoRoot: every planned file, and nothing else
// beside the manifests. It reads every source before it changes the first file.
func Generate(repoRoot string) error {
	plugins, err := plan(repoRoot)
	if err != nil {
		return err
	}
	for _, p := range plugins {
		if err := p.write(); err != nil {
			return err
		}
	}
	return nil
}

func (p generated) write() error {
	plugin, files, have := p.path, p.files, p.have
	for _, f := range files {
		delete(have, f.Path)
	}
	for rel := range have {
		if err := os.Remove(filepath.Join(plugin, filepath.FromSlash(rel))); err != nil {
			return fmt.Errorf("plugin: %w", err)
		}
		// The directories this leaves empty go too; os.Remove refuses one that is not.
		for dir := path.Dir(rel); dir != "."; dir = path.Dir(dir) {
			if os.Remove(filepath.Join(plugin, filepath.FromSlash(dir))) != nil {
				break
			}
		}
	}
	for _, f := range files {
		target := filepath.Join(plugin, filepath.FromSlash(f.Path))
		mode := fs.FileMode(0o644)
		if f.Executable {
			mode = 0o755
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return fmt.Errorf("plugin: %w", err)
		}
		// What stands there goes first, so that a link is replaced and never written through.
		if err := os.Remove(target); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("plugin: %w", err)
		}
		if err := os.WriteFile(target, f.Content, mode); err != nil {
			return fmt.Errorf("plugin: %w", err)
		}
		// WriteFile creates with the mode less the umask.
		if err := os.Chmod(target, mode); err != nil {
			return fmt.Errorf("plugin: %w", err)
		}
	}
	return nil
}

// Check names every file of the committed plugins that differs from what Generate writes: missing, with
// other content or another execute bit, or not planned at all. It writes nothing.
func Check(repoRoot string) error {
	plugins, err := plan(repoRoot)
	if err != nil {
		return err
	}
	var problems []string
	for _, p := range plugins {
		problems = append(problems, p.differences()...)
	}
	if len(problems) == 0 {
		return nil
	}
	slices.Sort(problems)
	return errors.New("the plugin folders are stale (run: OVERLAY_DIR=<repo-root> " + brand.Name + " plugin-generate):\n  " +
		strings.Join(problems, "\n  "))
}

// differences says what of the folder is not what is planned.
func (p generated) differences() []string {
	plugin, files, have := p.path, p.files, p.have
	var problems []string
	say := func(rel, what string) { problems = append(problems, p.dir+"/"+rel+": "+what) }
	for _, f := range files {
		mode, ok := have[f.Path]
		delete(have, f.Path)
		if !ok {
			say(f.Path, "missing")
			continue
		}
		content, err := os.ReadFile(filepath.Join(plugin, filepath.FromSlash(f.Path)))
		switch {
		case err != nil:
			say(f.Path, "cannot be read: "+err.Error())
		case !mode.IsRegular() || !bytes.Equal(content, f.Content):
			say(f.Path, "differs from its source")
		case (mode&0o111 != 0) != f.Executable:
			say(f.Path, "has the wrong execute permission")
		}
	}
	for rel := range have {
		say(rel, "is not part of the plugin")
	}
	return problems
}
