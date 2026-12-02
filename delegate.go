package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
)

const (
	timeW = 7
	metaW = 19 // "1877 msgs · 191.4MB", fixed so the numbers line up down the list
)

type item struct {
	match
	group    string // day label when this row starts a day group
	label    string // day label of this row; "" when the list is not grouped by day
	hideRepo bool   // the folder chip is dropped when every row would carry the same one
}

func dayLabel(t, at time.Time) string {
	y, mo, d := at.Date()
	today := time.Date(y, mo, d, 0, 0, 0, 0, at.Location())
	switch {
	case !t.Before(today):
		return "Today"
	case !t.Before(today.AddDate(0, 0, -1)):
		return "Yesterday"
	case !t.Before(today.AddDate(0, 0, -6)):
		return "This week"
	}
	return "Older"
}

func dayHeader(label string, count, w int) string {
	st := map[string]lipgloss.Style{"Today": sCyan, "Yesterday": sAccent, "This week": sAccent}[label]
	if label == "Older" {
		st = sDim
	}
	text := fmt.Sprintf(" %s · %d ", label, count)
	fill := max(w-runewidth.StringWidth(text)-1, 0)
	return line(w, nil, []span{sp(text, st.Bold(true)), sp(strings.Repeat("─", fill), sRule)}, nil)
}

func ago(t, at time.Time) string {
	d := at.Sub(t)
	days := int(d.Hours() / 24)
	switch {
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", max(int(d.Minutes()), 1))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case days < 14:
		return fmt.Sprintf("%dd ago", days)
	case days < 60:
		return fmt.Sprintf("%dw ago", days/7)
	case days < 365:
		return fmt.Sprintf("%dmo ago", days/30)
	}
	return fmt.Sprintf("%dy ago", days/365)
}

// freshness is the dot of a row: glyph and colour agree with the legend in the footer.
func freshness(t, at time.Time) (string, lipgloss.Style) {
	switch {
	case at.Sub(t) < time.Hour:
		return "●", sGreen
	case dayLabel(t, at) == "Today":
		return "◐", sCyan
	}
	return "○", sDim
}

func msgs(n int) string {
	if n == 1 {
		return "1 msg"
	}
	return fmt.Sprintf("%d msgs", n)
}

func meta(s *Session) string {
	return fmt.Sprintf("%9s · %7s", msgs(s.Msgs), humanSize(s.Size))
}

func trunc(s string, n int) string { return runewidth.Truncate(s, max(n, 1), "…") }

// tagOpts tunes tags: the list drops the folder chip when it is the common one and the [primary] mark, and keeps
// every tag inside budget cells so the chips never run into the numbers beside them.
type tagOpts struct {
	hideRepo bool
	full     bool // the preview card: [primary] shown, branch in full colour
	budget   int
}

func tags(s *Session, o tagOpts) []span {
	branch, wt := s.Branch, s.Linked
	repoW := 0
	if !o.hideRepo {
		repoW = runewidth.StringWidth(s.Repo) + 2
	}
	rest := func() int { // cells the other tags take
		n := repoW
		if branch != "" {
			n += 1 + runewidth.StringWidth(branch)
		}
		if wt != "" {
			n += 1 + 4 + runewidth.StringWidth(wt)
		}
		return n
	}
	if o.budget > 0 {
		if over := rest() - o.budget; over > 0 && branch != "" {
			branch = trunc(branch, max(runewidth.StringWidth(branch)-over, 8))
		}
		if over := rest() - o.budget; over > 0 && wt != "" {
			wt = trunc(wt, max(runewidth.StringWidth(wt)-over, 6))
		}
	}
	var out []span
	if !o.hideRepo {
		out = append(out, sp(" "+s.Repo+" ", sRepo))
	}
	sep := func() {
		if len(out) > 0 {
			out = append(out, sp(" ", sFg))
		}
	}
	if branch != "" {
		sep()
		bst := sDim
		if o.full {
			bst = sFg
		}
		out = append(out, sp(branch, bst))
	}
	switch {
	case wt != "":
		sep()
		out = append(out, sp(" wt "+wt+" ", sWt))
	case s.Primary && o.full:
		sep()
		out = append(out, sp("[primary]", sDim))
	}
	return out
}

func titleSpans(title string, hl map[int]bool, base lipgloss.Style) []span {
	var out []span
	var run strings.Builder
	cur := false
	flush := func() {
		if run.Len() == 0 {
			return
		}
		st := base
		if cur {
			st = sHit
		}
		out = append(out, sp(run.String(), st))
		run.Reset()
	}
	for b, r := range title {
		if hl[b] != cur {
			flush()
			cur = hl[b]
		}
		run.WriteRune(r)
	}
	flush()
	return out
}

func rowLines(it item, w int, sel bool, at time.Time) []string {
	s := it.s
	var bg lipgloss.TerminalColor
	bar := sp(" ", sFg)
	if sel {
		bg = cSelBg
		bar = sp("▌", sAccent)
	}
	dot, fresh := freshness(s.Updated, at)
	when := ago(s.Updated, at)
	when = strings.Repeat(" ", max(timeW-len(when), 0)) + when

	title := titleSpans(oneLine(s.Title, 300), it.hl, sBold)
	if s.Title == "" {
		title = []span{sp("(untitled)", sDim)}
	}
	l1 := append([]span{bar, sp(" ", sFg), sp(dot, fresh), sp(" ", sFg)}, title...)
	r1 := []span{sp(when, fresh.Bold(at.Sub(s.Updated) < time.Hour)), sp(" ", sFg)}

	budget := w - 4 - (metaW + 1) - 2
	if s.InTx {
		budget -= len("  in transcript")
	}
	l2 := append([]span{bar, sp("   ", sFg)}, tags(s, tagOpts{hideRepo: it.hideRepo, budget: budget})...)
	if s.InTx {
		l2 = append(l2, sp("  ", sFg), sp("in transcript", sCyan))
	}
	r2 := []span{sp(meta(s), sDim), sp(" ", sFg)}
	return []string{line(w, bg, l1, r1), line(w, bg, l2, r2)}
}
