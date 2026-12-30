package plugingen_test

import (
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/plugingen"
)

const assetsURL = "https://github.example/owner/repo/releases/download/v4.0.0"

// checksums is what sha256sum prints for the binaries of a release, in no particular order.
func checksums(targets ...string) []byte {
	var out strings.Builder
	for i, target := range targets {
		out.WriteString(strings.Repeat(string(rune('a'+i)), 64) + "  " + brand.Name + "-" + target + "\n")
	}
	return []byte(out.String())
}

var allTargets = []string{"linux-arm64", "linux-amd64"}

// The manifests a release writes into, and what it writes beside them, under a repository.
const (
	claudeManifest = plugingen.Dir + "/.claude-plugin/plugin.json"
	codexManifest  = plugingen.CodexDir + "/.codex-plugin/plugin.json"
	claudeRelease  = plugingen.Dir + "/" + plugingen.ReleaseFile
	codexRelease   = plugingen.CodexDir + "/.codex-plugin/engine.release"
)

// releaseRepo holds the manifests a release writes, as main has them.
func releaseRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write(t, filepath.Join(root, filepath.FromSlash(plugingen.Dir), ".claude-plugin", "plugin.json"),
		`{"name":"`+brand.Name+`","description":"d","dependencies":["other@other"]}`)
	write(t, filepath.Join(root, filepath.FromSlash(codexManifest)),
		`{"name":"`+brand.Name+`","description":"c","hooks":["./hooks/shell.json","./hooks/engine.json"]}`)
	write(t, filepath.Join(root, ".claude-plugin", "marketplace.json"),
		`{"name":"m","allowCrossMarketplaceDependenciesOn":["other"],"plugins":[{"name":"`+brand.Name+
			`","source":{"source":"git-subdir","url":"o/r","path":"plugins/x","ref":"stable"},"description":"d"}]}`)
	return root
}

func readJSON(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("%s: %v\n%s", path, err, data)
	}
	return out
}

// A release gives the plugin its version, which is how Claude Code sees there is an update, and makes the
// marketplace of that commit take the plugin from the commit itself, which is what a rollback installs.
func TestWriteReleaseGivesTheVersionAndTakesThePluginFromTheCommit(t *testing.T) {
	root := releaseRepo(t)
	if err := plugingen.WriteRelease(root, "4.0.0", assetsURL, checksums(allTargets...)); err != nil {
		t.Fatal(err)
	}
	manifest := readJSON(t, filepath.Join(root, filepath.FromSlash(plugingen.Dir), ".claude-plugin", "plugin.json"))
	if manifest["version"] != "4.0.0" || manifest["name"] != brand.Name || manifest["description"] != "d" || manifest["dependencies"] == nil {
		t.Errorf("manifest = %v", manifest)
	}
	market := readJSON(t, filepath.Join(root, ".claude-plugin", "marketplace.json"))
	entry := market["plugins"].([]any)[0].(map[string]any)
	if entry["source"] != "./"+plugingen.Dir || entry["description"] != "d" || market["allowCrossMarketplaceDependenciesOn"] == nil {
		t.Errorf("marketplace = %v", market)
	}
}

// The download hook reads the file by lines: "url <where the assets are>", then what sha256sum printed.
func TestWriteReleaseWritesWhatTheDownloadHookReads(t *testing.T) {
	root := releaseRepo(t)
	if err := plugingen.WriteRelease(root, "4.0.0", assetsURL, checksums(allTargets...)); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(plugingen.Dir), filepath.FromSlash(plugingen.ReleaseFile)))
	if err != nil {
		t.Fatal(err)
	}
	want := "url " + assetsURL + "\n" +
		strings.Repeat("b", 64) + "  " + brand.Name + "-linux-amd64\n" +
		strings.Repeat("a", 64) + "  " + brand.Name + "-linux-arm64\n"
	if string(data) != want {
		t.Errorf("%s =\n%s\nwant\n%s", plugingen.ReleaseFile, data, want)
	}
}

// snapshot is the content of every file under root, by its path there.
func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		out[filepath.ToSlash(rel)] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// The plugin for Codex gets the version and the same engine as the other one, and keeps every key of its
// manifest.
func TestWriteReleaseWritesTheSameVersionAndEngineInThePluginForCodex(t *testing.T) {
	root := releaseRepo(t)
	if err := plugingen.WriteRelease(root, "4.0.0", assetsURL, checksums(allTargets...)); err != nil {
		t.Fatal(err)
	}
	manifest := readJSON(t, filepath.Join(root, filepath.FromSlash(codexManifest)))
	want := map[string]any{"name": brand.Name, "description": "c", "version": "4.0.0",
		"hooks": []any{"./hooks/shell.json", "./hooks/engine.json"}}
	if !reflect.DeepEqual(manifest, want) {
		t.Errorf("manifest = %v, want %v", manifest, want)
	}
	files := snapshot(t, root)
	if files[codexRelease] == "" || files[codexRelease] != files[claudeRelease] {
		t.Errorf("%s = %q, want that of the other plugin %q", codexRelease, files[codexRelease], files[claudeRelease])
	}
}

// A release writes these files and no other: the marketplace for Codex names the branch stable itself, so
// a release has nothing to write there.
func TestWriteReleaseChangesOnlyTheFilesOfTheRelease(t *testing.T) {
	root := releaseRepo(t)
	before := snapshot(t, root)
	if err := plugingen.WriteRelease(root, "4.0.0", assetsURL, checksums(allTargets...)); err != nil {
		t.Fatal(err)
	}
	var changed []string
	for path, content := range snapshot(t, root) {
		if before[path] != content {
			changed = append(changed, path)
		}
	}
	slices.Sort(changed)
	want := []string{".claude-plugin/marketplace.json", claudeRelease, claudeManifest, codexRelease, codexManifest}
	slices.Sort(want)
	if !slices.Equal(changed, want) {
		t.Errorf("changed %v, want %v", changed, want)
	}
}

// A manifest of either plugin, or a marketplace, that cannot be read stops the release before any file changes.
func TestWriteReleaseWithAFileItCannotReadWritesNothing(t *testing.T) {
	for _, file := range []string{claudeManifest, codexManifest, ".claude-plugin/marketplace.json"} {
		for name, damage := range map[string]func(t *testing.T, path string){
			"missing": func(t *testing.T, path string) {
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			},
			"not JSON": func(t *testing.T, path string) { write(t, path, "{") },
			"null":     func(t *testing.T, path string) { write(t, path, "null") },
		} {
			t.Run(file+" "+name, func(t *testing.T) {
				root := releaseRepo(t)
				damage(t, filepath.Join(root, filepath.FromSlash(file)))
				before := snapshot(t, root)
				if err := plugingen.WriteRelease(root, "4.0.0", assetsURL, checksums(allTargets...)); err == nil {
					t.Fatal("it was published")
				}
				if after := snapshot(t, root); !maps.Equal(after, before) {
					t.Errorf("files changed: %v, want %v", after, before)
				}
			})
		}
	}
}

// A release with a binary missing, or with a value the hook would put in a URL or a path as it is, is not
// published, and nothing of the repository changes.
func TestWriteReleaseRefusesWhatItCannotPublishAndWritesNothing(t *testing.T) {
	good := checksums(allTargets...)
	for name, tc := range map[string]struct {
		version, url string
		checksums    []byte
	}{
		"a version with a v":       {"v4.0.0", assetsURL, good},
		"a version that is a path": {"4.0.0/..", assetsURL, good},
		"a url that is not https":  {"4.0.0", "http://example/x", good},
		"a url with a space":       {"4.0.0", "https://example/x y", good},
		"a binary missing":         {"4.0.0", assetsURL, checksums(allTargets[:1]...)},
		"a binary twice":           {"4.0.0", assetsURL, checksums(append(allTargets, "linux-amd64")...)},
		"a file of no target":      {"4.0.0", assetsURL, checksums(append(allTargets, "windows-amd64")...)},
		"a macOS binary":           {"4.0.0", assetsURL, checksums(append(allTargets, "darwin-arm64")...)},
		"a sum that is not sha256": {"4.0.0", assetsURL, []byte("abc  " + brand.Name + "-linux-amd64\n")},
	} {
		t.Run(name, func(t *testing.T) {
			root := releaseRepo(t)
			before := snapshot(t, root)
			if err := plugingen.WriteRelease(root, tc.version, tc.url, tc.checksums); err == nil {
				t.Fatal("it was published")
			}
			if after := snapshot(t, root); !maps.Equal(after, before) {
				t.Errorf("files changed: %v, want %v", after, before)
			}
		})
	}
}

// The marketplace of main takes the plugin from the branch that follows the releases, not from main itself,
// whose manifest has no version (trysm-launch-37).
func TestTheCommittedMarketplaceTakesThePluginFromTheStableBranch(t *testing.T) {
	market := readJSON(t, filepath.Join(overlaytest.RepoRoot(t), ".claude-plugin", "marketplace.json"))
	entry := market["plugins"].([]any)[0].(map[string]any)
	source, ok := entry["source"].(map[string]any)
	if !ok {
		t.Fatalf("the source is %v, want a git-subdir object", entry["source"])
	}
	if source["source"] != "git-subdir" || source["ref"] != plugingen.StableBranch || source["path"] != plugingen.Dir {
		t.Errorf("source = %v", source)
	}
	// A git-subdir url written owner/name is cloned over SSH, which fails for whoever has no key there.
	if want := "https://github.com/" + brand.Repository + ".git"; source["url"] != want {
		t.Errorf("url = %q, want %q", source["url"], want)
	}
	for _, path := range []string{claudeManifest, codexManifest} {
		manifest := readJSON(t, filepath.Join(overlaytest.RepoRoot(t), filepath.FromSlash(path)))
		if v, ok := manifest["version"]; ok {
			t.Errorf("%s of main has the version %v: only a release writes one", path, v)
		}
	}
}

// A stranger adds the marketplace by the repository's name, which is the one migrate-to-plugin adds.
func TestTheReadmeAddsTheRepositoryOfTheBrand(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(overlaytest.RepoRoot(t), "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if brand.Repository != "labdrian-ai/trysm" {
		t.Errorf("brand.Repository = %q, want labdrian-ai/trysm (trysm-launch-47)", brand.Repository)
	}
	if want := "claude plugin marketplace add " + brand.Repository + "\n"; !strings.Contains(string(data), want) {
		t.Errorf("README.md holds no line %q", want)
	}
}
