package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// notesDir is where tick keeps its lists: $TICK_DIR, else the TICK_DIR Claude Code sets for its sessions (a plain
// terminal does not have it), else the XDG data dir.
func notesDir() string {
	if d := os.Getenv("TICK_DIR"); d != "" {
		return d
	}
	if d := claudeSettingsTickDir(); d != "" {
		return d
	}
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		return filepath.Join(d, "tick")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "tick")
}

// loadNotes maps a session's first eight id characters to the text of every todo and note in the tick lists it wrote;
// a list with no sessions field is that session's own, named claude-<id8>.
func loadNotes(dir string) map[string][]string {
	files, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	out := map[string][]string{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var l struct {
			Sessions []string `json:"sessions"`
			Entries  []struct {
				Text string `json:"text"`
			} `json:"entries"`
		}
		if json.Unmarshal(b, &l) != nil {
			continue
		}
		if len(l.Sessions) == 0 {
			id, ok := strings.CutPrefix(strings.TrimSuffix(filepath.Base(f), ".json"), "claude-")
			if !ok || len(id) != 8 {
				continue
			}
			l.Sessions = []string{id}
		}
		var texts []string
		for _, e := range l.Entries {
			if strings.TrimSpace(e.Text) != "" {
				texts = append(texts, e.Text)
			}
		}
		for _, id := range l.Sessions {
			out[id] = append(out[id], texts...)
		}
	}
	return out
}

// noteSnippets are the matching lines among a session's tick notes, at most max.
func noteSnippets(texts []string, phrase []rune, max int) []Snippet {
	var out []Snippet
	for _, t := range texts {
		if len(out) == max {
			break
		}
		if sn, ok := snippetOf(false, t, phrase); ok {
			sn.Note = true
			out = append(out, sn)
		}
	}
	return out
}

func claudeSettingsTickDir() string {
	home, _ := os.UserHomeDir()
	b, err := os.ReadFile(filepath.Join(home, ".claude", "settings.json"))
	if err != nil {
		return ""
	}
	var cfg struct {
		Env map[string]string `json:"env"`
	}
	if json.Unmarshal(b, &cfg) != nil {
		return ""
	}
	return cfg.Env["TICK_DIR"]
}
