package main

import (
	"cmp"

	"errors"
	"fmt"
	"os"

	"strings"
)

type rectangle struct{ x, y, w, h int }

type candidate struct {
	wrap, start, negativeOverlap, near int
	pane                               string
}

func (a candidate) before(b candidate) bool {
	return cmp.Or(
		cmp.Compare(a.wrap, b.wrap),
		cmp.Compare(a.start, b.start),
		cmp.Compare(a.negativeOverlap, b.negativeOverlap),
		cmp.Compare(a.near, b.near),
		cmp.Compare(a.pane, b.pane),
	) < 0
}

func (r rectangle) edges(direction string) (int, int, int, int) {
	if direction == "U" || direction == "D" {
		r = rectangle{r.y, r.x, r.h, r.w}
	}
	if direction == "L" || direction == "U" {
		r.x = -r.x - r.w
	}
	return r.x, r.x + r.w, r.y, r.y + r.h
}

func (w *window) focus(pane, direction string) error {
	live := w.current
	framed := map[string]bool{}
	w.tree.visit(w.bounds, func(n *node, _ rectangle) { framed[n.pane] = true })
	args := []string{"select-pane", "-t", pane}
	origin, exists := live[pane]
	if exists && framed[pane] {
		_, end, low, high := origin.edges(direction)
		var best candidate
		for id, r := range live {
			if id == pane || !framed[id] {
				continue
			}
			start, _, near, far := r.edges(direction)
			overlap := min(high, far) - max(low, near)
			if overlap <= 0 {
				continue
			}
			c := candidate{start: start, negativeOverlap: -overlap, near: near, pane: id}
			if start < end {
				c.wrap = 1
			}
			if best.pane == "" || c.before(best) {
				best = c
			}
		}
		if best.pane == "" {
			return nil
		}
		args[2] = best.pane
	} else {
		args = append(args, "-"+direction)
	}
	_, err := tmux(args...)
	return err
}

func run(args []string) error {
	switch {
	case len(args) == 1 && args[0] == "reap":
		return reap()
	case len(args) == 2 && args[0] == "close":
		return closeWindow(args[1])
	case len(args) == 2 && args[0] == "resize":
		w, err := snapshot(args[1])
		if err != nil {
			return err
		}
		return w.layout(true)
	case len(args) == 4 && args[0] == "split" && (args[3] == "rows" || args[3] == "columns"):
		w, err := snapshot(args[1])
		if err != nil {
			return err
		}
		return w.split(args[2], args[3])
	case len(args) == 4 && args[0] == "focus" && len(args[3]) == 1 && strings.Contains("LRUD", args[3]):
		w, err := snapshot(args[1])
		if err != nil {
			return err
		}
		return w.focus(args[2], args[3])
	}
	return errors.New("usage: tmux-frames {split WINDOW PANE rows|columns | focus WINDOW PANE L|R|U|D | close WINDOW | resize WINDOW | reap}")
}
func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
