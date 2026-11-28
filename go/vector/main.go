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

var colors = []string{"#60a5fa", "#f87171", "#34d399", "#fbbf24", "#a78bfa"}
var tools = []string{"select", "rect", "oval", "line"}

type shape struct {
	id             int
	kind           int // an index of tools: 1 rect, 2 oval, 3 line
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
	itoa   = strconv.Itoa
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

func (s *shape) coords() string {
	return itoa(s.x0) + " " + itoa(s.y0) + " " + itoa(s.x1) + " " + itoa(s.y1)
}

// show shows the frame of the selected shape and writes the status line.
func show() {
	script, what := "", "no selection"
	if sel != nil {
		l, r := min(sel.x0, sel.x1), max(sel.x0, sel.x1)
		t, b := min(sel.y0, sel.y1), max(sel.y0, sel.y1)
		script = ".c coords sel " + itoa(l-3) + " " + itoa(t-3) + " " + itoa(r+3) + " " + itoa(b+3) +
			"\n.c itemconfigure sel -state normal\n.c raise sel\n"
		what = "selected s" + itoa(sel.id) + " " + tools[sel.kind]
	} else {
		script = ".c itemconfigure sel -state hidden\n"
	}
	tk.Eval(script + ".status configure -text {tool " + tools[tool] + " | " + itoa(len(shapes)) + " shapes | " + what + "}")
}

func press(x, y int) {
	tk.Eval("focus .c")
	if tool == 0 {
		sel, drag = nil, noDrag
		for i := len(shapes) - 1; i >= 0; i-- {
			if shapes[i].hit(x, y) {
				sel, drag, lastX, lastY = shapes[i], moving, x, y
				break
			}
		}
	} else {
		sel = &shape{id: next, kind: tool, x0: x, y0: y, x1: x, y1: y}
		next++
		item, style := "line", "-width 3"
		if tool == 1 {
			item, style = "rectangle", "-outline #1e3a8a -width 2"
		} else if tool == 2 {
			item, style = "oval", "-outline #1e3a8a -width 2"
		}
		tk.Eval(".c create " + item + " " + sel.coords() + " -fill " + colors[color] + " " + style + " -tags {shape s" + itoa(sel.id) + "}")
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
	tk.Eval(".c coords s" + itoa(sel.id) + " " + sel.coords())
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
			tk.Eval(".c coords s" + itoa(sel.id) + " " + sel.coords())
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
		tk.Eval(".c delete s" + itoa(sel.id))
	}
	sel = nil
	show()
}

// fill sets the color of the next shape and of the selected shape.
func fill(i int) {
	color = i
	if sel != nil {
		tk.Eval(".c itemconfigure s" + itoa(sel.id) + " -fill " + colors[i])
	}
	tk.Eval(".tools.now configure -background " + colors[i])
}

// point gives the two numbers of the arguments %x %y.
func point(a []string) (int, int) {
	x, _ := strconv.Atoi(a[0])
	y, _ := strconv.Atoi(a[1])
	return x, y
}

//go:wasmexport app_init
func appInit() {
	s := "wm title . Vector\nframe .tools\n"
	for i, t := range tools {
		cmd := tk.On(func([]string) { tool = i; show() })
		s += "button .tools." + t + " -text " + t + " -command {" + cmd + "}\npack .tools." + t + " -side left -padx 2\n"
	}
	del := tk.On(func([]string) { remove() })
	s += "button .tools.delete -text delete -command {" + del + "}\npack .tools.delete -side left -padx 8\n"
	for i, c := range colors {
		cmd := tk.On(func([]string) { fill(i) })
		w := ".tools.c" + itoa(i)
		s += "frame " + w + " -width 22 -height 22 -background " + c + "\nbind " + w + " <Button-1> {" + cmd + "}\npack " + w + " -side left -padx 2\n"
	}
	s += "frame .tools.now -width 44 -height 22 -background " + colors[0] + "\npack .tools.now -side right -padx 2\n"
	s += "canvas .c -width 600 -height 380 -background white -highlightthickness 0 -borderwidth 0\n"
	s += "label .status -anchor w\npack .tools -fill x -padx 6 -pady 6\npack .c -padx 6\npack .status -fill x -padx 6 -pady 4\n"
	s += ".c create rectangle 0 0 0 0 -outline #2563eb -dash {4 3} -state hidden -tags sel\n"
	s += "bind .c <ButtonPress-1> {" + tk.On(func(a []string) { press(point(a)) }) + " %x %y}\n"
	s += "bind .c <B1-Motion> {" + tk.On(func(a []string) { motion(point(a)) }) + " %x %y}\n"
	s += "bind .c <ButtonRelease-1> {" + tk.On(func([]string) { release() }) + "}\n"
	s += "bind .c <Delete> {" + del + "}\nbind .c <BackSpace> {" + del + "}\n"
	tk.Eval(s)
	show()
}

func main() {}
