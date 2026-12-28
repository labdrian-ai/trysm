package plugingen

// CodexTable is what the table of texts for Codex names: the files of its passages and the texts of its words.
func CodexTable() (passages map[string]bool, words []string) {
	passages = map[string]bool{}
	for _, p := range codexPassages {
		passages[p.path] = true
	}
	for _, w := range codexWords {
		words = append(words, w.old)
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
