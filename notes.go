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

// loadNotes maps a session's first eight id characters to the list description and the text of every todo and note in its tick list, which is
// the one named claude-<id8>.
func loadNotes(dir string) map[string][]string {
	files, _ := filepath.Glob(filepath.Join(dir, "claude-*.json"))
	out := map[string][]string{}
	for _, f := range files {
		id := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(f), "claude-"), ".json")
		if len(id) != 8 {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var l struct {
			Description string `json:"description"`
			Entries     []struct {
				Text string `json:"text"`
			} `json:"entries"`
		}
		if json.Unmarshal(b, &l) != nil {
			continue
		}
		if strings.TrimSpace(l.Description) != "" {
			out[id] = append(out[id], l.Description)
		}
		for _, e := range l.Entries {
			if strings.TrimSpace(e.Text) != "" {
				out[id] = append(out[id], e.Text)
			}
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
