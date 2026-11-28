// The vector drawing app: a canvas with rectangles, ellipses, and lines.
// A drag with a shape tool draws a shape. The select tool selects the
// top shape under the pointer, and a drag moves it. Delete removes the
// selected shape, and a color button changes its fill.
//
// The app has the list of the shapes and does the hit test: the box of a
// rectangle, the equation of an ellipse, and the distance to a line. The
// canvas only draws the items.
package main

import (
	"strconv"

	"ztkdemo/tk"
)

var colors = []uint32{0x60a5fa, 0xf87171, 0x34d399, 0xfbbf24, 0xa78bfa}
var tools = []string{"select", "rect", "oval", "line"}

type shape struct {
	id             int
	kind           int // an index of tools: 1 rect, 2 oval, 3 line
	item           tk.Item
	x0, y0, x1, y1 int
}

// The kinds of a drag.
const (
	noDrag = iota
	drawing
	moving
)

var (
	shapes []*shape // from the bottom to the top
	sel    *shape   // the selected shape
	next   = 1
	tool   = 1
	color  = 0
	drag   = noDrag
	lastX  int // the last point of a move
	lastY  int

	canvas tk.Canvas
	frame  tk.Item  // the frame of the selected shape
	now    tk.Frame // shows the color of the next shape
	status tk.Label
)

// hit is true when the point is on the shape.
func (s *shape) hit(px, py int) bool {
	x, y := float64(px), float64(py)
	x0, y0, x1, y1 := float64(s.x0), float64(s.y0), float64(s.x1), float64(s.y1)
	switch s.kind {
	case 1:
		return x >= x0 && x <= x1 && y >= y0 && y <= y1
	case 2:
		rx, ry := (x1-x0)/2, (y1-y0)/2
		if rx <= 0 || ry <= 0 {
			return false
		}
		dx, dy := (x-x0-rx)/rx, (y-y0-ry)/ry
		return dx*dx+dy*dy <= 1
	}
	// The distance from the point to the segment, at most 5.
	vx, vy := x1-x0, y1-y0
	t := 0.0
	if len2 := vx*vx + vy*vy; len2 != 0 {
		t = min(max(((x-x0)*vx+(y-y0)*vy)/len2, 0), 1)
	}
	dx, dy := x-x0-t*vx, y-y0-t*vy
	return dx*dx+dy*dy <= 25
}

// place moves the item to the corners of the shape.
func (s *shape) place() {
	s.item.SetCoords(float64(s.x0), float64(s.y0), float64(s.x1), float64(s.y1))
}

// show shows the frame of the selected shape and writes the status line.
func show() {
	what := "no selection"
	if sel != nil {
		l, r := min(sel.x0, sel.x1), max(sel.x0, sel.x1)
		t, b := min(sel.y0, sel.y1), max(sel.y0, sel.y1)
		frame.SetCoords(float64(l-3), float64(t-3), float64(r+3), float64(b+3))
		frame.SetState(tk.StateNormal)
		frame.Raise()
		what = "selected s" + strconv.Itoa(sel.id) + " " + tools[sel.kind]
	} else {
		frame.SetState(tk.StateHidden)
	}
	status.SetText("tool " + tools[tool] + " | " + strconv.Itoa(len(shapes)) + " shapes | " + what)
}

func press(px, py int) {
	canvas.Focus()
	if tool == 0 {
		sel, drag = nil, noDrag
		for i := len(shapes) - 1; i >= 0; i-- {
			if shapes[i].hit(px, py) {
				sel, drag, lastX, lastY = shapes[i], moving, px, py
				break
			}
		}
	} else {
		x, y := float64(px), float64(py)
		fill, outline := tk.RGB(colors[color]), tk.RGB(0x1e3a8a)
		var item tk.Item
		switch tool {
		case 1:
			item = canvas.CreateRect(x, y, x, y, tk.ItemOpts{Fill: fill, Outline: outline, Width: 2})
		case 2:
			item = canvas.CreateOval(x, y, x, y, tk.ItemOpts{Fill: fill, Outline: outline, Width: 2})
		default:
			item = canvas.CreateLine([]float64{x, y, x, y}, tk.ItemOpts{Fill: fill, Width: 3})
		}
		item.Configure(tk.ItemOpts{ID: "s" + strconv.Itoa(next)})
		sel = &shape{id: next, kind: tool, item: item, x0: px, y0: py, x1: px, y1: py}
		next++
		shapes = append(shapes, sel)
		drag = drawing
	}
	show()
}

func motion(x, y int) {
	if sel == nil || drag == noDrag {
		return
	}
	if drag == drawing {
		sel.x1, sel.y1 = x, y
	} else {
		dx, dy := x-lastX, y-lastY
		sel.x0, sel.x1, sel.y0, sel.y1 = sel.x0+dx, sel.x1+dx, sel.y0+dy, sel.y1+dy
		lastX, lastY = x, y
	}
	sel.place()
	show()
}

func release() {
	if drag == drawing && sel != nil {
		dx, dy := sel.x1-sel.x0, sel.y1-sel.y0
		if dx > -3 && dx < 3 && dy > -3 && dy < 3 {
			// A click with a shape tool draws no shape.
			remove()
		} else if sel.kind != 3 {
			// A rectangle and an ellipse keep the top left corner first.
			sel.x0, sel.x1 = min(sel.x0, sel.x1), max(sel.x0, sel.x1)
			sel.y0, sel.y1 = min(sel.y0, sel.y1), max(sel.y0, sel.y1)
			sel.place()
		}
	}
	drag = noDrag
	show()
}

// remove removes the selected shape.
func remove() {
	if sel != nil {
		for i, s := range shapes {
			if s == sel {
				shapes = append(shapes[:i], shapes[i+1:]...)
				break
			}
		}
		sel.item.Delete()
	}
	sel = nil
	show()
}

// fill sets the color of the next shape and of the selected shape.
func fill(i int) {
	color = i
	if sel != nil {
		sel.item.SetFill(tk.RGB(colors[i]))
	}
	now.SetBackground(tk.RGB(colors[i]))
}

//go:wasmexport app_init
func appInit() {
	root := tk.Root()
	root.SetTitle("Vector")
	bar := tk.NewFrame(root)
	canvas = tk.NewCanvas(root, tk.Opts{ID: "canvas", Width: 600, Height: 380, Background: tk.RGB(0xffffff)})
	canvas.SetInt(tk.OptHighlightthickness, 0)
	canvas.SetInt(tk.OptBorderwidth, 0)
	status = tk.NewLabel(root, tk.Opts{ID: "status", Anchor: tk.AnchorW})
	now = tk.NewFrame(bar, tk.Opts{Width: 44, Height: 22, Background: tk.RGB(colors[0])})
	frame = canvas.CreateRect(0, 0, 0, 0, tk.ItemOpts{ID: "sel", Outline: tk.RGB(0x2563eb), Dash: 4, State: tk.StateHidden})

	for i, t := range tools {
		b := tk.NewButton(bar, tk.Opts{ID: t, Text: t, Command: func() { tool = i; show() }})
		b.Pack(tk.Pack{Side: tk.SideLeft, PadX: 2})
	}
	del := tk.NewButton(bar, tk.Opts{ID: "delete", Text: "delete", Command: remove})
	del.Pack(tk.Pack{Side: tk.SideLeft, PadX: 8})
	for i, c := range colors {
		swatch := tk.NewFrame(bar, tk.Opts{ID: "c" + strconv.Itoa(i), Width: 22, Height: 22, Background: tk.RGB(c)})
		swatch.Pack(tk.Pack{Side: tk.SideLeft, PadX: 2})
		swatch.Bind(tk.EventKindButtonPress, func(tk.Event) { fill(i) })
	}
	now.Pack(tk.Pack{Side: tk.SideRight, PadX: 2})
	bar.Pack(tk.Pack{Fill: tk.FillX, PadX: 6, PadY: 6})
	canvas.Pack(tk.Pack{PadX: 6})
	status.Pack(tk.Pack{Fill: tk.FillX, PadX: 6, PadY: 4})

	canvas.Bind(tk.EventKindButtonPress, func(e tk.Event) { press(e.X(), e.Y()) })
	canvas.Bind(tk.EventKindButtonMotion, func(e tk.Event) { motion(e.X(), e.Y()) })
	canvas.Bind(tk.EventKindButtonRelease, func(tk.Event) { release() })
	canvas.BindKey("Delete", func(tk.Event) { remove() })
	canvas.BindKey("BackSpace", func(tk.Event) { remove() })
	show()
}

func main() {}
