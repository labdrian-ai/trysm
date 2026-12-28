package hookwire_test

// The files a patch of Codex names (trysm-codex-19).

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/hookwire"
)

func patch(body string) string { return "*** Begin Patch\n" + body + "*** End Patch\n" }

func TestPatchFilesAreThoseTheHeadersName(t *testing.T) {
	add := func(p string) hookwire.PatchFile { return hookwire.PatchFile{Op: hookwire.PatchAdd, Path: p} }
	update := func(p string) hookwire.PatchFile { return hookwire.PatchFile{Op: hookwire.PatchUpdate, Path: p} }
	move := func(p string) hookwire.PatchFile { return hookwire.PatchFile{Op: hookwire.PatchMoveTo, Path: p} }
	remove := func(p string) hookwire.PatchFile { return hookwire.PatchFile{Op: hookwire.PatchDelete, Path: p} }
	for name, c := range map[string]struct {
		patch string
		want  []hookwire.PatchFile
	}{
		"add":    {patch("*** Add File: a.txt\n+x\n"), []hookwire.PatchFile{add("a.txt")}},
		"update": {patch("*** Update File: a.txt\n@@\n-x\n+y\n"), []hookwire.PatchFile{update("a.txt")}},
		"move to": {patch("*** Update File: a.txt\n*** Move to: b.txt\n@@\n-x\n+y\n"),
			[]hookwire.PatchFile{update("a.txt"), move("b.txt")}},
		"delete": {patch("*** Delete File: a.txt\n"), []hookwire.PatchFile{remove("a.txt")}},
		"several files": {patch("*** Add File: a\n+x\n*** Delete File: b\n*** Update File: c\n@@\n+y\n*** Add File: d\n+z\n"),
			[]hookwire.PatchFile{add("a"), remove("b"), update("c"), add("d")}},
		"CRLF": {"*** Begin Patch\r\n*** Update File: a\r\n*** Move to: b\r\n@@\r\n+y\r\n*** End Patch\r\n",
			[]hookwire.PatchFile{update("a"), move("b")}},
		"white space around a header": {patch("  \t*** Add File: a \t\n+x\n \u00a0*** Delete File: b\u00a0\n"),
			[]hookwire.PatchFile{add("a"), remove("b")}},
		"white space after a header inside an update": {patch("*** Update File: a\n@@\n+y\n*** Add File: b  \n+x\n"),
			[]hookwire.PatchFile{update("a"), add("b")}},
		"a context line of an update that spells a header": {
			patch("*** Update File: a\n@@\n *** Add File: b\n  *** Delete File: c\n+*** Update File: d\n-*** Add File: e\n *** Move to: f\n"),
			[]hookwire.PatchFile{update("a")}},
		"an added line that spells a header": {patch("*** Add File: a\n+*** Add File: b\n"), []hookwire.PatchFile{add("a")}},
		"a move to outside an update":        {patch("*** Add File: a\n*** Move to: b\n"), []hookwire.PatchFile{add("a")}},
		"heredoc markers":                    {"<<'EOF'\n" + patch("*** Add File: a\n+x\n") + "EOF\n", []hookwire.PatchFile{add("a")}},
		"paths are cleaned": {patch("*** Add File: a/.approval.json/.\n+x\n*** Delete File: ./b//c/../d\n"),
			[]hookwire.PatchFile{add("a/.approval.json"), remove("b/d")}},
		"a tab or a CR inside a path": {patch("*** Add File: x/.appr\toval\r.json\n+x\n*** Update File: a\n*** Move to: b\t.txt\n@@\n+y\n"),
			[]hookwire.PatchFile{add("x/.approval.json"), update("a"), move("b.txt")}},
		"a tab or a CR that is a folder of its own": {
			patch("*** Add File: x/.approval.json/\t/..\n+x\n*** Add File: /x/.approval.json/\r/..\n+x\n*** Add File: x/.approval.json/.\t/..\n+x\n*** Add File: x/.approval.json/y/..\t/.\n+x\n"),
			[]hookwire.PatchFile{add("x/.approval.json"), add("/x/.approval.json"), add("x/.approval.json"), add("x/.approval.json")}},
		"empty":                     {"", nil},
		"no file":                   {patch(""), nil},
		"cut short after a header":  {"*** Begin Patch\n*** Add File: a", []hookwire.PatchFile{add("a")}},
		"cut short inside a marker": {"*** Begin Patch\n*** Add Fi", nil},
		"cut short at the path":     {"*** Begin Patch\n*** Add File: ", nil},
		"no begin line":             {"*** Update File: a\n", []hookwire.PatchFile{update("a")}},
	} {
		if got := hookwire.PatchFiles(c.patch); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: PatchFiles(%q) = %v, want %v", name, c.patch, got, c.want)
		}
	}
}

// Every cut of a patch is read without a panic.
func TestPatchFilesReadsEveryCutOfAPatch(t *testing.T) {
	whole := "<<'EOF'\r\n" + patch("*** Update File: a\n*** Move to: b\n@@ x\n-y\n+z\n*** End of File\n*** Add File: c\n+\u00a0\n") + "EOF\n"
	for i := 0; i <= len(whole); i++ {
		hookwire.PatchFiles(whole[:i])
		hookwire.PatchFiles(whole[i:])
	}
}

// A guard reads the paths a patch writes, and of no other tool.
func TestWrittenPathsAreThoseAPatchAddsUpdatesOrMovesTo(t *testing.T) {
	text := patch("*** Add File: a\n+x\n*** Delete File: b\n*** Update File: c\n*** Move to: d/.\n@@\n+y\n")
	for tool, want := range map[string][]string{
		"apply_patch": {"a", "c", "d"}, "Bash": nil, "Write": nil, "mcp__x__apply_patch": nil, "Apply_Patch": nil,
	} {
		data, err := json.Marshal(map[string]any{"tool_name": tool, "tool_input": map[string]any{"command": text}})
		if err != nil {
			t.Fatal(err)
		}
		call, err := hookwire.DecodeToolCall(data)
		if err != nil {
			t.Fatal(err)
		}
		if got := call.WrittenPaths(); !slices.Equal(got, want) {
			t.Errorf("%s: WrittenPaths = %q, want %q", tool, got, want)
		}
	}
}
