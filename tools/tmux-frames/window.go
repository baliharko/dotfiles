package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func tmux(args ...string) (string, error) {
	cmd := exec.Command("tmux", args...)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	return strings.TrimRight(string(out), "\n"), err
}

type window struct {
	id, backing string
	bounds      rectangle
	current     map[string]rectangle
	floating    map[string]bool
	borders     map[string]string
	saved, tree *node
}

func snapshot(id string) (*window, error) {
	format := "#{pane_id}\t#{pane_left}\t#{pane_top}\t#{pane_width}\t#{pane_height}\t#{window_width}\t#{window_height}\t#{pane-border-lines}\t#{pane_floating_flag}\t#{?@frame_backing,1,0}\t#{@frame_tree}"
	listing, err := tmux("list-panes", "-t", id, "-F", format)
	if err != nil {
		return nil, err
	}
	w := &window{id: id, current: map[string]rectangle{}, floating: map[string]bool{}, borders: map[string]string{}}
	for i, row := range strings.Split(listing, "\n") {
		fields := strings.SplitN(row, "\t", 11)
		if len(fields) != 11 {
			return nil, fmt.Errorf("invalid list-panes result")
		}
		pane := fields[0]
		var v [6]int
		for j := range v {
			v[j], err = strconv.Atoi(fields[j+1])
			if err != nil {
				return nil, err
			}
		}
		w.borders[pane] = fields[7]
		w.floating[pane] = fields[8] == "1"
		if fields[9] == "1" {
			w.backing = pane
		}
		border := 0
		if fields[7] != "none" {
			border = 1
		}
		w.current[pane] = rectangle{v[0] - border, v[1] - border, v[2] + 2*border, v[3] + 2*border}
		if i == 0 {
			w.bounds = rectangle{w: v[4], h: v[5]}
			w.saved, err = decode(fields[10])
			if err != nil {
				return nil, err
			}
		}
	}
	w.tree = w.saved.keep(func(id string) bool { _, ok := w.current[id]; return ok })
	return w, nil
}
func (w *window) addBacking(pane, flag string) error {
	if w.floating[pane] {
		if _, err := tmux("join-pane", "-s", pane, "-t", pane); err != nil {
			return err
		}
	}
	backing, err := tmux("split-window", "-d", "-P", "-F", "#{pane_id}", "-t", pane, "-l", "1", flag, "")
	if err != nil {
		return err
	}
	_, err = tmux("set-option", "-p", "-t", backing, "@frame_backing", "1", ";", "break-pane", "-W", "-s", pane)
	w.backing = backing
	delete(w.current, pane)
	return err
}
func (w *window) split(pane, axis string) error {
	flag := "-v"
	if axis == "columns" {
		flag = "-h"
	}
	if _, ok := w.current[pane]; ok && w.tree == nil && len(w.current) == 1 {
		w.tree = &node{pane: pane}
	}
	var target *node
	var rect rectangle
	w.tree.visit(w.bounds, func(n *node, r rectangle) {
		if n.pane == pane {
			target = n
			rect = r
		}
	})
	if target == nil {
		_, err := tmux("split-window", flag, "-t", pane, "-c", "#{pane_current_path}")
		return err
	}
	split := node{axis: axis, first: &node{pane: pane}, second: &node{pane: "new"}}
	pair := split.frames(rect)
	if min(pair[0].w, pair[0].h, pair[1].w, pair[1].h) < 3 {
		_, err := tmux("display-message", "Pane is too small to split")
		return err
	}
	// Queue every visible change together. The original pane reaches its final
	// rectangle before the child receives focus, including on the first split.
	var cs commands
	firstSplit := w.backing == ""
	if firstSplit {
		if w.floating[pane] {
			cs.add("join-pane", "-s", pane, "-t", pane)
		}
		cs.add("split-window", "-P", "-F", "#{pane_id}", "-t", pane, "-l", "1", flag, "")
		// The newly selected tiled pane is the backing, even in a background window.
		cs.add("set-option", "-p", "-t", w.id, "@frame_backing", "1")
		// break-pane defaults to a centered float one quarter of the window
		// height. Even within a command batch that resizes the running PTY.
		original := pair[0]
		cs.add("set-option", "-p", "-t", pane, "pane-border-lines", "single")
		cs.add("break-pane", "-W", "-s", pane,
			"-X", strconv.Itoa(original.x), "-Y", strconv.Itoa(original.y),
			"-x", strconv.Itoa(original.w), "-y", strconv.Itoa(original.h))
	}
	cs.add("set-option", "-w", "-t", w.id, "pane-border-status", "off")
	cs.add("set-option", "-wu", "-t", w.id, "pane-border-lines")
	cs.add("set-option", "-p", "-t", pane, "pane-border-lines", "single")
	cs.add("set-option", "-p", "-t", pane, "pane-border-format", "")
	cs = append(cs, geometry(pair[:1], nil)...)
	r := pair[1]
	cs.add("new-pane", "-P", "-F", "#{pane_id}", "-t", pane, "-c", "#{pane_current_path}", "-B", "single", "-X", strconv.Itoa(r.x), "-Y", strconv.Itoa(r.y), "-x", strconv.Itoa(r.w), "-y", strconv.Itoa(r.h))
	output, err := cs.output()
	if err != nil {
		return err
	}
	child := output
	if firstSplit {
		var ok bool
		w.backing, child, ok = strings.Cut(output, "\n")
		if !ok {
			return fmt.Errorf("missing new pane ID in split result %q", output)
		}
	}
	w.current[pane] = pair[0].rectangle
	w.borders[pane] = "single"
	split.second.pane = child
	*target = split
	w.current[child] = r.rectangle
	w.borders[child] = "single"
	return w.layout(false)
}
func (w *window) layout(resize bool) error {
	var cs commands
	tree := w.tree
	switch {
	case tree == nil:
		if w.backing != "" && len(w.current) == 1 {
			_, err := tmux("kill-pane", "-t", w.backing)
			return err
		}
	case tree.pane != "":
		pane := tree.pane
		cs.add("set-option", "-wu", "-t", w.id, "pane-border-lines")
		cs.add("set-option", "-w", "-t", w.id, "pane-border-status", "off")
		cs.add("set-option", "-w", "-t", w.id, "pane-border-format", "")
		if w.backing != "" {
			cs.add("swap-pane", "-d", "-s", pane, "-t", w.backing)
			cs.add("kill-pane", "-t", w.backing)
		} else if w.floating[pane] {
			cs.add("join-pane", "-s", pane, "-t", pane)
		}
		cs.add("set-option", "-p", "-t", pane, "pane-border-lines", "none")
	default:
		frames := tree.frames(w.bounds)
		if w.backing == "" {
			flag := "-v"
			if w.bounds.w >= w.bounds.h {
				flag = "-h"
			}
			if err := w.addBacking(frames[0].pane, flag); err != nil {
				return err
			}
		}
		cs.add("set-option", "-w", "-t", w.id, "pane-border-status", "off")
		for _, f := range frames {
			if w.borders[f.pane] != "single" {
				delete(w.current, f.pane)
				cs.add("set-option", "-p", "-t", f.pane, "pane-border-lines", "single")
			}
			cs.add("set-option", "-p", "-t", f.pane, "pane-border-format", "")
		}
		previous := w.current
		// tmux may clip a float on shrink while retaining its requested position.
		if resize {
			previous = nil
		}
		cs = append(cs, geometry(frames, previous)...)
	}
	encoded := ""
	if tree != nil {
		data, err := json.Marshal(tree)
		if err != nil {
			return err
		}
		encoded = string(data)
	}
	cs.add("set-option", "-w", "-t", w.id, "@frame_tree", encoded)
	cs.add("set-option", "-w", "-t", w.id, "@frame_close", closePlan(tree, w.bounds))
	return cs.run()
}

func closeWindow(id string) error {
	w, err := snapshot(id)
	if err != nil {
		return err
	}
	if w.tree == w.saved && !(w.backing != "" && len(w.current) == 1) {
		return nil
	}
	return w.layout(false)
}
func reap() error {
	rows, err := tmux("list-windows", "-a", "-f", "#{@frame_tree}", "-F", "#{window_id}\t#{@frame_tree}\t#{P:#{pane_id} }")
	if err != nil || rows == "" {
		return err
	}
	seen := map[string]bool{}
	for _, row := range strings.Split(rows, "\n") {
		f := strings.SplitN(row, "\t", 3)
		if len(f) != 3 {
			return fmt.Errorf("invalid list-windows result")
		}
		if seen[f[0]] {
			continue
		}
		seen[f[0]] = true
		tree, err := decode(f[1])
		if err != nil {
			return err
		}
		live := map[string]bool{}
		for _, pane := range strings.Fields(f[2]) {
			live[pane] = true
		}
		if tree.keep(func(id string) bool { return live[id] }) != tree {
			if err := closeWindow(f[0]); err != nil {
				return err
			}
		}
	}
	return nil
}
