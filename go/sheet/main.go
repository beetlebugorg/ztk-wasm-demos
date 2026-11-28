// The spreadsheet app: a grid of 8 columns and 12 rows on a canvas, and
// a formula bar. A formula starts with "=". It has numbers, cell names,
// + - * /, parentheses, and SUM(A1:B3).
//
// The parser is a recursive descent parser that computes the value as it
// reads. A cell name computes the value of that cell first. A mark for
// each cell finds a cycle: a cell that is in progress gives #CYCLE. Each
// edit computes each cell again, and the app updates only the items of
// the cells whose text changed.
package main

import (
	"math"
	"strconv"
	"strings"

	"ztkdemo/tk"
)

const (
	cols = 8
	rows = 12
	cw   = 84 // the width of a column
	rh   = 24 // the height of a row
	hw   = 40 // the width of the header column
	hh   = 24 // the height of the header row
)

// The kinds of a value.
const (
	empty = iota
	number
	text
	failure
)

type value struct {
	kind int
	num  float64
	str  string // the text, or the error such as #REF
}

var (
	raw   [cols * rows]string // the text that the user typed, for each cell
	val   [cols * rows]value  // the value of each cell
	mark  [cols * rows]byte   // 0: not computed, 1: in progress, 2: done
	shown [cols * rows]string // the text that the canvas shows
	cur   int                 // the active cell

	grid     tk.Canvas
	cells    [cols * rows]tk.Item // the text item of each cell
	sel      tk.Item              // the frame of the active cell
	cellName tk.Label             // the name of the active cell
	formula  tk.Entry             // the formula bar
	status   tk.Label
)

func name(i int) string {
	return string(rune('A'+i%cols)) + strconv.Itoa(i/cols+1)
}

// formatNum gives the text of a number: at most 4 decimals, with no zeros
// at the end.
func formatNum(v float64) string {
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return "#NUM"
	}
	r := math.Round(v*10000) / 10000
	if r == math.Trunc(r) {
		return strconv.FormatInt(int64(r), 10)
	}
	return strings.TrimRight(strconv.FormatFloat(r, 'f', 4, 64), "0")
}

// A parser reads one formula. An error is a text such as #ERR, and an
// empty text is no error.
type parser struct {
	s string
	p int
}

func (p *parser) peek() byte {
	for p.p < len(p.s) && p.s[p.p] == ' ' {
		p.p++
	}
	if p.p < len(p.s) {
		return p.s[p.p]
	}
	return 0
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }
func isAlpha(c byte) bool { return (c|0x20) >= 'a' && (c|0x20) <= 'z' }

func (p *parser) expr() (float64, string) {
	v, err := p.term()
	for err == "" {
		c := p.peek()
		if c != '+' && c != '-' {
			break
		}
		p.p++
		var t float64
		t, err = p.term()
		if c == '+' {
			v += t
		} else {
			v -= t
		}
	}
	return v, err
}

func (p *parser) term() (float64, string) {
	v, err := p.factor()
	for err == "" {
		c := p.peek()
		if c != '*' && c != '/' {
			break
		}
		p.p++
		var f float64
		f, err = p.factor()
		if err != "" {
			break
		}
		if c == '*' {
			v *= f
		} else if f == 0 {
			return 0, "#DIV/0"
		} else {
			v /= f
		}
	}
	return v, err
}

func (p *parser) factor() (float64, string) {
	c := p.peek()
	switch {
	case c == '-':
		p.p++
		v, err := p.factor()
		return -v, err
	case c == '(':
		p.p++
		v, err := p.expr()
		if err != "" {
			return 0, err
		}
		if p.peek() != ')' {
			return 0, "#ERR"
		}
		p.p++
		return v, ""
	case isDigit(c) || c == '.':
		start := p.p
		for p.p < len(p.s) && (isDigit(p.s[p.p]) || p.s[p.p] == '.') {
			p.p++
		}
		v, err := strconv.ParseFloat(p.s[start:p.p], 64)
		if err != nil {
			return 0, "#ERR"
		}
		return v, ""
	case isAlpha(c):
		start := p.p
		for p.p < len(p.s) && isAlpha(p.s[p.p]) {
			p.p++
		}
		if strings.EqualFold(p.s[start:p.p], "SUM") {
			return p.sum()
		}
		p.p = start
		i, err := p.cell()
		if err != "" {
			return 0, err
		}
		v := compute(i)
		switch v.kind {
		case number:
			return v.num, ""
		case empty:
			return 0, ""
		case text:
			return 0, "#VALUE"
		}
		return 0, v.str
	}
	return 0, "#ERR"
}

// cell reads a cell name. It gives the index of the cell.
func (p *parser) cell() (int, string) {
	c := p.peek()
	if !isAlpha(c) {
		return 0, "#ERR"
	}
	p.p++
	start, row := p.p, 0
	for p.p < len(p.s) && isDigit(p.s[p.p]) && p.p-start < 4 {
		row = row*10 + int(p.s[p.p]-'0')
		p.p++
	}
	if p.p == start {
		return 0, "#ERR"
	}
	col := int(c&^0x20) - 'A'
	if col >= cols || row < 1 || row > rows {
		return 0, "#REF"
	}
	return (row-1)*cols + col, ""
}

// sum reads (A1:B3) after the word SUM. It adds the numbers of the block.
func (p *parser) sum() (float64, string) {
	if p.peek() != '(' {
		return 0, "#ERR"
	}
	p.p++
	a, err := p.cell()
	if err != "" {
		return 0, err
	}
	if p.peek() != ':' {
		return 0, "#ERR"
	}
	p.p++
	b, err := p.cell()
	if err != "" {
		return 0, err
	}
	if p.peek() != ')' {
		return 0, "#ERR"
	}
	p.p++
	r0, r1 := min(a/cols, b/cols), max(a/cols, b/cols)
	c0, c1 := min(a%cols, b%cols), max(a%cols, b%cols)
	total := 0.0
	for r := r0; r <= r1; r++ {
		for c := c0; c <= c1; c++ {
			v := compute(r*cols + c)
			if v.kind == number {
				total += v.num
			} else if v.kind == failure {
				return 0, v.str
			}
		}
	}
	return total, ""
}

// compute gives the value of a cell. It computes it if the mark is 0.
func compute(i int) value {
	switch mark[i] {
	case 2:
		return val[i]
	case 1:
		return value{kind: failure, str: "#CYCLE"}
	}
	mark[i] = 1
	t := strings.TrimSpace(raw[i])
	var v value
	if t == "" {
		v = value{kind: empty}
	} else if t[0] == '=' {
		p := parser{s: t[1:]}
		n, err := p.expr()
		if err == "" && p.peek() != 0 {
			err = "#ERR"
		}
		if err != "" {
			v = value{kind: failure, str: err}
		} else {
			v = value{kind: number, num: n}
		}
	} else if n, err := strconv.ParseFloat(t, 64); err == nil {
		v = value{kind: number, num: n}
	} else {
		v = value{kind: text, str: t}
	}
	val[i] = v
	mark[i] = 2
	return v
}

// recalc computes each cell again and updates the text items that
// changed.
func recalc() {
	mark = [cols * rows]byte{}
	for i := 0; i < cols*rows; i++ {
		v := compute(i)
		str, right := v.str, v.kind == failure
		if v.kind == number {
			str, right = formatNum(v.num), true
		}
		if str == shown[i] {
			continue
		}
		col, row := i%cols, i/cols
		x, y, anchor := hw+col*cw+6, hh+row*rh+rh/2, tk.AnchorW
		if right {
			x, anchor = hw+(col+1)*cw-6, tk.AnchorE
		}
		fill := tk.RGB(0x111827)
		if v.kind == failure {
			fill = tk.RGB(0xdc2626)
		}
		cells[i].SetCoords(float64(x), float64(y))
		cells[i].SetAnchor(anchor)
		cells[i].SetFill(fill)
		cells[i].SetText(str)
		shown[i] = str
	}
}

// selectCell makes a cell the active cell: it moves the frame, and puts
// the text of the cell in the formula bar.
func selectCell(i int) {
	cur = i
	x, y := float64(hw+(i%cols)*cw), float64(hh+(i/cols)*rh)
	sel.SetCoords(x, y, x+cw, y+rh)
	cellName.SetText(name(i))
	formula.Set(raw[i])
	formula.Select(0, -1)
	formula.Cursor(-1)
	formula.Focus()
	line := name(i) + " is empty"
	switch v := val[i]; v.kind {
	case number:
		line = name(i) + " = " + formatNum(v.num)
	case text, failure:
		line = name(i) + " = " + v.str
	}
	status.SetText(line)
}

// step moves the active cell by a count of columns and rows.
func step(dc, dr int) {
	col := min(max(cur%cols+dc, 0), cols-1)
	row := min(max(cur/cols+dr, 0), rows-1)
	selectCell(row*cols + col)
}

// build makes the widgets: the formula bar, the canvas with the grid, the
// headers, one text item for each cell, and the frame of the active cell.
func build() {
	w, h := float64(hw+cols*cw), float64(hh+rows*rh)
	header, line, headerText := tk.RGB(0xf4f5f7), tk.RGB(0xd5d9e0), tk.RGB(0x5b6472)
	root := tk.Root()
	root.SetTitle("Spreadsheet")
	bar := tk.NewFrame(root)
	cellName = tk.NewLabel(bar, tk.Opts{ID: "cell", Width: 4, Text: "A1"})
	formula = tk.NewEntry(bar, tk.Opts{ID: "formula"})
	cellName.Pack(tk.Pack{Side: tk.SideLeft, PadX: 4})
	formula.Pack(tk.Pack{Side: tk.SideLeft, Fill: tk.FillX, Expand: true})
	grid = tk.NewCanvas(root, tk.Opts{ID: "grid", Width: int(w), Height: int(h), Background: tk.RGB(0xffffff)})
	grid.SetInt(tk.OptHighlightthickness, 0)
	status = tk.NewLabel(root, tk.Opts{ID: "status", Anchor: tk.AnchorW})
	bar.Pack(tk.Pack{Fill: tk.FillX, PadX: 6, PadY: 6})
	grid.Pack(tk.Pack{PadX: 6})
	status.Pack(tk.Pack{Fill: tk.FillX, PadX: 6, PadY: 4})

	grid.CreateRect(0, 0, w, hh, tk.ItemOpts{Fill: header, Outline: tk.NoColor})
	grid.CreateRect(0, 0, hw, h, tk.ItemOpts{Fill: header, Outline: tk.NoColor})
	for c := 0; c <= cols; c++ {
		x := float64(hw + c*cw)
		grid.CreateLine([]float64{x, 0, x, h}, tk.ItemOpts{Fill: line})
		if c < cols {
			grid.CreateText(x+cw/2, hh/2, string(rune('A'+c)), tk.ItemOpts{Fill: headerText})
		}
	}
	for r := 0; r <= rows; r++ {
		y := float64(hh + r*rh)
		grid.CreateLine([]float64{0, y, w, y}, tk.ItemOpts{Fill: line})
		if r < rows {
			grid.CreateText(hw/2, y+rh/2, strconv.Itoa(r+1), tk.ItemOpts{Fill: headerText})
		}
	}
	for i := range cells {
		cells[i] = grid.CreateText(0, 0, "", tk.ItemOpts{ID: name(i)})
	}
	sel = grid.CreateRect(0, 0, 0, 0, tk.ItemOpts{ID: "sel", Outline: tk.RGB(0x2563eb), Width: 2})
}

//go:wasmexport app_init
func appInit() {
	build()
	start := []string{
		"A1", "Item", "B1", "Qty", "C1", "Price", "D1", "Total",
		"A2", "Pens", "B2", "12", "C2", "1.5", "D2", "=B2*C2",
		"A3", "Paper", "B3", "5", "C3", "4.25", "D3", "=B3*C3",
		"A4", "Ink", "B4", "2", "C4", "19.9", "D4", "=B4*C4",
		"A5", "Sum", "B5", "=SUM(B2:B4)", "D5", "=SUM(D2:D4)",
		"A6", "Average", "D6", "=D5/B5",
	}
	for i := 0; i < len(start); i += 2 {
		c := start[i]
		raw[int(c[1]-'1')*cols+int(c[0]-'A')] = start[i+1]
	}
	recalc()

	// A click selects the cell under the pointer.
	grid.Bind(tk.EventKindButtonPress, func(e tk.Event) {
		x, y := e.X(), e.Y()
		if x < hw || y < hh {
			return
		}
		col, row := (x-hw)/cw, (y-hh)/rh
		if col < cols && row < rows {
			selectCell(row*cols + col)
		}
	})

	// Return, Down, Up, and Tab store the text and move. Escape drops
	// the edit.
	keys := []struct {
		key    string
		dc, dr int
		store  bool
	}{{"Return", 0, 1, true}, {"Down", 0, 1, true}, {"Up", 0, -1, true}, {"Tab", 1, 0, true}, {"Escape", 0, 0, false}}
	for _, k := range keys {
		formula.BindKeyOnly(k.key, func(tk.Event) {
			if k.store {
				raw[cur] = formula.Get()
				recalc()
			}
			step(k.dc, k.dr)
		})
	}
	selectCell(0)
}

func main() {}
