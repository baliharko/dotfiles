package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type node struct {
	pane, axis    string
	first, second *node
}

var paneID = regexp.MustCompile("^%[0-9]+$")

func decode(raw string) (*node, error) {
	if raw == "" {
		return nil, nil
	}
	var n node
	err := json.Unmarshal([]byte(raw), &n)
	return &n, err
}

func (n *node) UnmarshalJSON(data []byte) error {
	if json.Unmarshal(data, &n.pane) == nil && paneID.MatchString(n.pane) {
		return nil
	}
	var parts []json.RawMessage
	if json.Unmarshal(data, &parts) != nil || len(parts) != 3 || json.Unmarshal(parts[0], &n.axis) != nil || (n.axis != "columns" && n.axis != "rows") {
		return fmt.Errorf("invalid frame tree")
	}
	n.first, n.second = new(node), new(node)
	if err := json.Unmarshal(parts[1], n.first); err != nil {
		return err
	}
	return json.Unmarshal(parts[2], n.second)
}
func (n *node) MarshalJSON() ([]byte, error) {
	if n.pane != "" {
		return json.Marshal(n.pane)
	}
	return json.Marshal([3]any{n.axis, n.first, n.second})
}

// Return a pruned tree without changing the original used by the close plan.
func (n *node) keep(alive func(string) bool) *node {
	if n == nil {
		return nil
	}
	if n.pane != "" {
		if alive(n.pane) {
			return n
		}
		return nil
	}
	a, b := n.first.keep(alive), n.second.keep(alive)
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	if a == n.first && b == n.second {
		return n
	}
	return &node{axis: n.axis, first: a, second: b}
}

type frame struct {
	pane string
	rectangle
}

func (n *node) visit(r rectangle, fn func(*node, rectangle)) {
	if n == nil {
		return
	}
	if n.pane != "" {
		fn(n, r)
		return
	}
	a, b := r, r
	if n.axis == "rows" {
		a.h = r.h / 2
		b.y += a.h
		b.h -= a.h
	} else {
		a.w = (r.w - 1) / 2
		b.x += a.w + 1
		b.w -= a.w + 1
	}
	n.first.visit(a, fn)
	n.second.visit(b, fn)
}
func (n *node) frames(r rectangle) []frame {
	var result []frame
	n.visit(r, func(leaf *node, rect rectangle) { result = append(result, frame{leaf.pane, rect}) })
	return result
}

type commands [][]string

func (cs *commands) add(args ...string) { *cs = append(*cs, args) }
func (cs commands) output() (string, error) {
	var args []string
	for i, c := range cs {
		if i > 0 {
			args = append(args, ";")
		}
		args = append(args, c...)
	}
	if len(args) == 0 {
		return "", nil
	}
	return tmux(args...)
}

func (cs commands) run() error {
	_, err := cs.output()
	return err
}
func geometry(frames []frame, previous map[string]rectangle) commands {
	if len(frames) > 1 {
		for _, f := range frames {
			if min(f.w, f.h) < 3 {
				return nil
			}
		}
	}
	var cs commands
	for _, f := range frames {
		old, ok := previous[f.pane]
		if !ok || old.w != f.w || old.h != f.h {
			cs.add("resize-pane", "-t", f.pane, "-x", strconv.Itoa(f.w), "-y", strconv.Itoa(f.h))
		}
		if !ok || old.x != f.x || old.y != f.y {
			cs.add("move-pane", "-t", f.pane, "-X", strconv.Itoa(f.x), "-Y", strconv.Itoa(f.y))
		}
	}
	return cs
}
func closePlan(tree *node, bounds rectangle) string {
	frames := tree.frames(bounds)
	prev := map[string]rectangle{}
	for _, f := range frames {
		prev[f.pane] = f.rectangle
	}
	var branches []string
	for _, f := range frames {
		remaining := tree.keep(func(id string) bool { return id != f.pane })
		// Restoring the last tiled pane also changes its content origin. Let
		// layout do the swap and border removal in the same tmux command batch.
		if remaining == nil || remaining.pane != "" {
			continue
		}
		cs := geometry(remaining.frames(bounds), prev)
		if len(cs) == 0 {
			continue
		}
		var body []string
		for _, c := range cs {
			body = append(body, strings.Join(c, " "))
		}
		branches = append(branches, fmt.Sprintf("if-shell -F '#{!:#{m:* %s *, #{P:#{pane_id} }}}' { %s }", f.pane, strings.Join(body, " ; ")))
	}
	return strings.Join(branches, " ; ")
}
