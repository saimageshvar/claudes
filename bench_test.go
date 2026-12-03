package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func BenchmarkChat2000(b *testing.B) {
	var ms []Msg
	for i := 0; i < 2000; i++ {
		ms = append(ms, Msg{User: i%2 == 0, Text: strings.Repeat("some words in a long message ", 40)})
	}
	for i := 0; i < b.N; i++ {
		chat(ms, 70, true)
	}
}

func BenchmarkCursorMoveLongChat(b *testing.B) {
	ss := fixtures()
	m := newModel()
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	m.Update(loadedMsg(ss))
	var ms []Msg
	for i := 0; i < 2000; i++ {
		ms = append(ms, Msg{User: i%2 == 0, Text: strings.Repeat("some words in a long message ", 40)})
	}
	m.chats[chatKey(m.selected())] = ms
	m.refreshPreview()
	for i := 0; i < b.N; i++ {
		m.refreshPreview()
	}
}
