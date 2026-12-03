package main

import "strings"

// slist is the session list: two-line rows, each followed by a blank spacer row, with a day header only where a day
// starts (and on the first visible row), so the height is variable. The last row's spacer may fall off the bottom.
type slist struct {
	items    []item
	counts   map[string]int
	cur, off int
	w, h     int
}

func (l *slist) setItems(it []item) {
	l.items, l.cur, l.off = it, 0, 0
}

func (l *slist) setSize(w, h int) {
	l.w, l.h = w, h
	l.fix()
}

func (l *slist) Index() int { return l.cur }

func (l *slist) selected() (item, bool) {
	if l.cur < 0 || l.cur >= len(l.items) {
		return item{}, false
	}
	return l.items[l.cur], true
}

func (l *slist) Select(i int) {
	if len(l.items) == 0 {
		return
	}
	l.cur = min(max(i, 0), len(l.items)-1)
	l.fix()
}

func (l *slist) up()   { l.Select(l.cur - 1) }
func (l *slist) down() { l.Select(l.cur + 1) }

func (l *slist) height(i int, first bool) int {
	if it := l.items[i]; it.label != "" && (it.group != "" || first) {
		return 4
	}
	return 3
}

func (l *slist) span(a, b int) int {
	n := 0
	for i := a; i <= b; i++ {
		n += l.height(i, i == a)
	}
	return n
}

// fix scrolls just far enough to keep the cursor on screen.
func (l *slist) fix() {
	if l.cur < l.off {
		l.off = l.cur
	}
	for l.off < l.cur && l.span(l.off, l.cur) > l.h+1 {
		l.off++
	}
}

// visible is how many rows, from the first on screen, fit whole.
func (l *slist) visible() int {
	used, n := 0, 0
	for i := l.off; i < len(l.items); i++ {
		h := l.height(i, i == l.off)
		if used+h > l.h+1 {
			break
		}
		used += h
		n++
	}
	return max(n, 1)
}

func (l *slist) pageDown() {
	if len(l.items) == 0 {
		return
	}
	last := l.off + l.visible() - 1
	if l.cur < last {
		l.Select(last)
		return
	}
	l.off = min(last+1, len(l.items)-1)
	l.Select(l.off)
}

func (l *slist) pageUp() {
	if len(l.items) == 0 {
		return
	}
	if l.cur > l.off {
		l.Select(l.off)
		return
	}
	l.off = max(l.off-l.visible(), 0)
	l.Select(l.off)
}

// rowAt is the item under list row y (0 = top), or -1 for a header or empty space.
func (l *slist) rowAt(y int) int {
	used := 0
	for i := l.off; i < len(l.items); i++ {
		h := l.height(i, i == l.off)
		if used+h > l.h+1 {
			break
		}
		if y >= used+h-3 && y < used+h-1 {
			return i
		}
		used += h
	}
	return -1
}

func (l *slist) view() string {
	var lines []string
	for i := l.off; i < len(l.items); i++ {
		h := l.height(i, i == l.off)
		if len(lines)+h > l.h+1 {
			break
		}
		it := l.items[i]
		if h == 4 {
			lines = append(lines, dayHeader(it.label, l.counts[it.label], l.w))
		}
		lines = append(lines, rowLines(it, l.w, i == l.cur, now())...)
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}
