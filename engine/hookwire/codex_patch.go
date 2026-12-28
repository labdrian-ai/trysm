package hookwire

// An edit in Codex CLI is the tool apply_patch, whose tool_input.command is a patch that names its files in
// header lines, read here by the rules Codex finds them at rust-v0.167.0 (trysm-codex-19). Codex refuses a
// patch that is malformed or cut short, so no such rule is checked: what its headers name is read all the same.

import (
	"path"
	"strings"
	"unicode"
)

// PatchTool is the name of the tool that edits files in Codex, matched exactly.
const PatchTool = "apply_patch"

// PatchOp is what a patch does to a file it names.
type PatchOp string

const (
	PatchAdd    PatchOp = "add"
	PatchUpdate PatchOp = "update"
	PatchMoveTo PatchOp = "move to"
	PatchDelete PatchOp = "delete"
)

// pathDropped are the characters Codex drops from anywhere in a path, seen in a session of 0.167.0: a name with
// one of them is written without it. It drops them after it resolves "..", for which a folder of one tab is a
// folder like any other, so the path is cleaned before the drop and again after it.
var pathDropped = strings.NewReplacer("\t", "", "\r", "")

// PatchFile is a file a patch names, its path cleaned and without what Codex drops from it.
type PatchFile struct {
	Op   PatchOp
	Path string
}

// patchHeaders are the header lines that name a file of their own, by how they start.
var patchHeaders = []struct {
	marker string
	op     PatchOp
}{
	{"*** Add File: ", PatchAdd},
	{"*** Update File: ", PatchUpdate},
	{"*** Delete File: ", PatchDelete},
}

// PatchFiles are the files patch names, in the order of their headers. A header is read without the white space
// around it, but inside an update only without that at its end: there a line that starts with white space is a
// line of context, so it names no file.
func PatchFiles(patch string) []PatchFile {
	var files []PatchFile
	inUpdate := false
	name := func(op PatchOp, p string) {
		files = append(files, PatchFile{op, path.Clean(pathDropped.Replace(path.Clean(p)))})
	}
	for _, line := range strings.Split(patch, "\n") {
		line = strings.TrimRightFunc(line, unicode.IsSpace)
		if !inUpdate {
			line = strings.TrimLeftFunc(line, unicode.IsSpace)
		}
		if line == "*** End Patch" {
			inUpdate = false
			continue
		}
		if p, ok := strings.CutPrefix(line, "*** Move to: "); ok && inUpdate {
			name(PatchMoveTo, p)
			continue
		}
		for _, header := range patchHeaders {
			if p, ok := strings.CutPrefix(line, header.marker); ok {
				name(header.op, p)
				inUpdate = header.op == PatchUpdate
				break
			}
		}
	}
	return files
}

// WrittenPaths are the files the call adds, updates or moves to when it is an edit of Codex, and none for any
// other tool.
func (c ToolCall) WrittenPaths() []string {
	if c.Name != PatchTool {
		return nil
	}
	var paths []string
	for _, f := range PatchFiles(c.Command) {
		if f.Op != PatchDelete {
			paths = append(paths, f.Path)
		}
	}
	return paths
}
