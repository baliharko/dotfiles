package main

import "testing"

func TestClosePlanDefersLastBorderRemoval(t *testing.T) {
	for _, axis := range []string{"rows", "columns"} {
		tree := &node{axis: axis, first: &node{pane: "%1"}, second: &node{pane: "%2"}}
		if plan := closePlan(tree, rectangle{w: 100, h: 40}); plan != "" {
			t.Errorf("%s split cached a separate last-pane redraw: %s", axis, plan)
		}
	}
}
