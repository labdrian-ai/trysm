package plugingen

// CodexWord is a word of the table and, with Path, the only file it is replaced in.
type CodexWord struct{ Old, Path string }

// CodexTable is what the table of texts for Codex names: the files of its passages and its words.
func CodexTable() (passages map[string]bool, words []CodexWord) {
	passages = map[string]bool{}
	for _, p := range codexPassages {
		passages[p.path] = true
	}
	for _, w := range codexWords {
		words = append(words, CodexWord{w.old, w.path})
	}
	return passages, words
}

// NotePluginFolder is notePluginFolder over files.
func NotePluginFolder(files []File) error {
	at := map[string]int{}
	for i, f := range files {
		at[f.Path] = i
	}
	return notePluginFolder(files, at)
}
