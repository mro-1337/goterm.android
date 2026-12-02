package main

import "testing"

// A click on a command in the dialing directory legend acts like its key.
func TestLegendClick(t *testing.T) {
	a := NewApp(newDefaultConfig())
	theApp = a
	a.Frame() // draws the directory, which records the legend rows
	d := a.dir
	if len(d.hits) < 10 {
		t.Fatalf("legend has %d clickable rows", len(d.hits))
	}
	for _, key := range []string{"F1", "F2", "F4", "F9", "F10"} {
		a.modals = []Modal{d}
		a.Frame()
		var h legendHit
		for _, x := range d.hits {
			if x.key == key {
				h = x
			}
		}
		if h.key == "" {
			t.Fatalf("no legend row for %s", key)
		}
		before := len(a.modals)
		d.Mouse(a, MouseEvent{X: h.x + 1, Y: h.y, Down: true})
		if len(a.modals) <= before && key != "F9" {
			t.Errorf("clicking %s opened nothing", key)
		}
	}
}
