//go:build darwin

package metal

import (
	"testing"

	"github.com/egoist/mygo/internal/scene"
)

// TestSpinnersHideUnderWhatPaintsOver checks that a spinner's layer shows
// only where nothing painted after it covers its box, as the stop button
// over a loader, and that what painted before, or a shadow, hides none.
func TestSpinnersHideUnderWhatPaintsOver(t *testing.T) {
	box := scene.Rect{X: 10, Y: 10, W: 20, H: 20}
	spin := scene.Op{Kind: scene.OpSpinner, Rect: box, Gradient: [4]float32{0, 90, 1}}
	spin.Border[0] = 2
	fill := func(rc scene.Rect) scene.Op {
		return scene.Op{Kind: scene.OpFill, Rect: rc, Color: scene.Color{A: 255}}
	}
	area := func(rects []scene.Rect) (a float32) {
		for _, rc := range rects {
			a += rc.W * rc.H
		}
		return a
	}
	for _, c := range []struct {
		name  string
		ops   []scene.Op
		shown float32
	}{
		{"alone", []scene.Op{spin}, 400},
		{"over a fill", []scene.Op{fill(box), spin}, 400},
		{"under a square", []scene.Op{spin, fill(scene.Rect{X: 16, Y: 16, W: 8, H: 8})}, 400 - 64},
		{"under a shadow", []scene.Op{spin, {Kind: scene.OpShadow, Rect: box, Color: scene.Color{A: 255}, Blur: 8}}, 400},
		{"under a pane", []scene.Op{spin, fill(scene.Rect{W: 100, H: 100})}, 0},
		{"a pulse under a square", []scene.Op{{Kind: scene.OpPulse, Rect: box, Gradient: [4]float32{0, 0.4, 1.6}}, fill(scene.Rect{X: 16, Y: 16, W: 8, H: 8})}, 400 - 64},
		{"clipped", []scene.Op{{Kind: scene.OpPushClip, Rect: scene.Rect{W: 20, H: 100}}, spin, {Kind: scene.OpPopClip}}, 200},
	} {
		var r Renderer
		s := &scene.Scene{Width: 100, Height: 100, Ops: c.ops}
		got := r.findSpinners(s)
		if len(got) != 1 {
			t.Fatalf("%s: %d spinners", c.name, len(got))
		}
		if a := area(got[0].shown); a != c.shown {
			t.Errorf("%s: %v pixels show, not %v: %v", c.name, a, c.shown, got[0].shown)
		}
		for i, a := range got[0].shown {
			for _, b := range got[0].shown[i+1:] {
				if !a.Intersect(b).Empty() {
					t.Errorf("%s: %v and %v overlap", c.name, a, b)
				}
			}
		}
	}
}

// TestSpinnersInCanvases checks that a spinner in a canvas, as the layer
// of an element faded as a group, shows where the canvas is drawn, as
// faded and as large as it, but for what the canvas or the frame paints
// over it; and that one in a canvas drawn blurred, tinted or away shows not.
func TestSpinnersInCanvases(t *testing.T) {
	spin := scene.Op{Kind: scene.OpSpinner, Rect: scene.Rect{X: 10, Y: 10, W: 20, H: 20}, Opacity: 0.5, Gradient: [4]float32{0, 90, 1}}
	spin.Border[0] = 2
	fill := func(rc scene.Rect) scene.Op {
		return scene.Op{Kind: scene.OpFill, Rect: rc, Color: scene.Color{A: 255}}
	}
	// canvas draws the top left 50×50 pixels of a canvas of ops in to.
	canvas := func(to scene.Rect, ops ...scene.Op) scene.Op {
		return scene.Op{Kind: scene.OpImage, Rect: to, Src: scene.Rect{W: 50, H: 50}, Opacity: 0.5,
			Image: &scene.Image{W: 64, H: 64, Scene: &scene.Scene{Width: 64, Height: 64, Ops: ops}}}
	}
	at := scene.Rect{X: 40, Y: 20, W: 50, H: 50}
	blurred := canvas(at, spin)
	blurred.Blur = 4
	moved := canvas(at, spin)
	moved.Transform = scene.Translation(5, 0)
	tinted := canvas(at, spin)
	tinted.Color = scene.Color{R: 255, A: 50}
	self := canvas(at, spin)
	again := self
	again.Rect = scene.Rect{W: 50, H: 50}
	self.Image.Scene.Ops = append(self.Image.Scene.Ops, again, again, again)
	for _, c := range []struct {
		name    string
		ops     []scene.Op
		box     scene.Rect
		opacity float32
		scale   float32
		shown   float32
	}{
		{"drawn", []scene.Op{canvas(at, spin)}, scene.Rect{X: 50, Y: 30, W: 20, H: 20}, 0.25, 1, 400},
		{"moved", []scene.Op{moved}, scene.Rect{X: 55, Y: 30, W: 20, H: 20}, 0.25, 1, 400},
		{"twice as large", []scene.Op{canvas(scene.Rect{W: 100, H: 100}, spin)}, scene.Rect{X: 20, Y: 20, W: 40, H: 40}, 0.25, 2, 1600},
		{"in a canvas in a canvas", []scene.Op{canvas(at, canvas(scene.Rect{W: 50, H: 50}, spin))}, scene.Rect{X: 50, Y: 30, W: 20, H: 20}, 0.125, 1, 400},
		{"over the frame", []scene.Op{fill(at), canvas(at, fill(scene.Rect{W: 50, H: 50}), spin)}, scene.Rect{X: 50, Y: 30, W: 20, H: 20}, 0.25, 1, 400},
		{"under a square in the canvas", []scene.Op{canvas(at, spin, fill(scene.Rect{X: 16, Y: 16, W: 8, H: 8}))}, scene.Rect{X: 50, Y: 30, W: 20, H: 20}, 0.25, 1, 400 - 64},
		{"under a pane", []scene.Op{canvas(at, spin), fill(scene.Rect{W: 60, H: 100})}, scene.Rect{X: 50, Y: 30, W: 20, H: 20}, 0.25, 1, 200},
		// A canvas's clip left open, as one of its own size, ends with it.
		{"clipped", []scene.Op{canvas(at, scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{W: 20, H: 50}}, spin), fill(scene.Rect{X: 50, Y: 30, W: 5, H: 5})}, scene.Rect{X: 50, Y: 30, W: 20, H: 20}, 0.25, 1, 200 - 25},
		{"blurred", []scene.Op{blurred}, scene.Rect{}, 0, 0, 0},
		{"out of the frame", []scene.Op{canvas(scene.Rect{X: 200, W: 50, H: 50}, spin)}, scene.Rect{}, 0, 0, 0},
		{"tinted", []scene.Op{tinted}, scene.Rect{}, 0, 0, 0},
		// Under itself, as it shows.
		{"drawing itself", []scene.Op{self}, scene.Rect{X: 50, Y: 30, W: 20, H: 20}, 0.25, 1, 0},
	} {
		var r Renderer
		got := r.findSpinners(&scene.Scene{Width: 100, Height: 100, Ops: c.ops})
		if c.opacity == 0 {
			if len(got) != 0 {
				t.Errorf("%s: shows %+v", c.name, got)
			}
			continue
		}
		if len(got) != 1 {
			t.Errorf("%s: %d spinners", c.name, len(got))
			continue
		}
		var area float32
		for _, rc := range got[0].shown {
			area += rc.W * rc.H
		}
		if g := got[0]; g.box != c.box || g.opacity != c.opacity || g.scale != c.scale || area != c.shown {
			t.Errorf("%s: at %v, opacity %v, %v times, %v pixels showing", c.name, g.box, g.opacity, g.scale, area)
		}
	}
}
