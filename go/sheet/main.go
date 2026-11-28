// The spreadsheet app: a grid of 8 columns and 12 rows on a canvas, and
// a formula bar. A formula starts with "=". It has numbers, cell names,
// + - * /, parentheses, and SUM(A1:B3).
//
// The parser is a recursive descent parser that computes the value as it
// reads. A cell name computes the value of that cell first. A mark for
// each cell finds a cycle: a cell that is in progress gives #CYCLE. Each
// edit computes each cell again, and the app sends a command only for a
// cell whose text changed.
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
	var s strings.Builder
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
		x, y, anchor := hw+col*cw+6, hh+row*rh+rh/2, "w"
		if right {
			x, anchor = hw+(col+1)*cw-6, "e"
		}
		fill := "#111827"
		if v.kind == failure {
			fill = "#dc2626"
		}
		tag := "t_" + name(i)
		s.WriteString(".grid coords " + tag + " " + strconv.Itoa(x) + " " + strconv.Itoa(y) + "\n")
		s.WriteString(".grid itemconfigure " + tag + " -anchor " + anchor + " -fill " + fill + " -text " + tk.Quote(str) + "\n")
		shown[i] = str
	}
	tk.Eval(s.String())
}

// selectCell makes a cell the active cell: it moves the frame, and puts
// the text of the cell in the formula bar.
func selectCell(i int) {
	cur = i
	x, y := hw+(i%cols)*cw, hh+(i/cols)*rh
	tk.Eval(".grid coords sel " + strconv.Itoa(x) + " " + strconv.Itoa(y) + " " + strconv.Itoa(x+cw) + " " + strconv.Itoa(y+rh) + "\n" +
		".bar.cell configure -text " + name(i) + "\n" +
		".bar.formula delete 0 end\n.bar.formula insert 0 " + tk.Quote(raw[i]) + "\n" +
		".bar.formula selection range 0 end\n.bar.formula icursor end\nfocus .bar.formula")
	status := name(i) + " is empty"
	switch v := val[i]; v.kind {
	case number:
		status = name(i) + " = " + formatNum(v.num)
	case text, failure:
		status = name(i) + " = " + v.str
	}
	tk.Eval(".status configure -text " + tk.Quote(status))
}

// step moves the active cell by a count of columns and rows.
func step(dc, dr int) {
	col := min(max(cur%cols+dc, 0), cols-1)
	row := min(max(cur/cols+dr, 0), rows-1)
	selectCell(row*cols + col)
}

// build draws the grid, the headers, one text item for each cell, and the
// frame of the active cell.
func build() {
	w, h := strconv.Itoa(hw+cols*cw), strconv.Itoa(hh+rows*rh)
	var s strings.Builder
	s.WriteString("wm title . Spreadsheet\nframe .bar\nlabel .bar.cell -width 4 -text A1\nentry .bar.formula\n")
	s.WriteString("pack .bar.cell -side left -padx 4\npack .bar.formula -side left -fill x -expand 1\n")
	s.WriteString("canvas .grid -width " + w + " -height " + h + " -background white -highlightthickness 0\n")
	s.WriteString("label .status -anchor w\npack .bar -fill x -padx 6 -pady 6\npack .grid -padx 6\npack .status -fill x -padx 6 -pady 4\n")
	s.WriteString(".grid create rectangle 0 0 " + w + " " + strconv.Itoa(hh) + " -fill #f4f5f7 -outline {}\n")
	s.WriteString(".grid create rectangle 0 0 " + strconv.Itoa(hw) + " " + h + " -fill #f4f5f7 -outline {}\n")
	for c := 0; c <= cols; c++ {
		x := strconv.Itoa(hw + c*cw)
		s.WriteString(".grid create line " + x + " 0 " + x + " " + h + " -fill #d5d9e0\n")
		if c < cols {
			s.WriteString(".grid create text " + strconv.Itoa(hw+c*cw+cw/2) + " " + strconv.Itoa(hh/2) + " -text " + string(rune('A'+c)) + " -fill #5b6472\n")
		}
	}
	for r := 0; r <= rows; r++ {
		y := strconv.Itoa(hh + r*rh)
		s.WriteString(".grid create line 0 " + y + " " + w + " " + y + " -fill #d5d9e0\n")
		if r < rows {
			s.WriteString(".grid create text " + strconv.Itoa(hw/2) + " " + strconv.Itoa(hh+r*rh+rh/2) + " -text " + strconv.Itoa(r+1) + " -fill #5b6472\n")
		}
	}
	for i := 0; i < cols*rows; i++ {
		s.WriteString(".grid create text 0 0 -tags t_" + name(i) + "\n")
	}
	s.WriteString(".grid create rectangle 0 0 0 0 -outline #2563eb -width 2 -tags sel\n")
	tk.Eval(s.String())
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
	click := tk.On(func(a []string) {
		x, _ := strconv.Atoi(a[0])
		y, _ := strconv.Atoi(a[1])
		if x < hw || y < hh {
			return
		}
		col, row := (x-hw)/cw, (y-hh)/rh
		if col < cols && row < rows {
			selectCell(row*cols + col)
		}
	})
	tk.Eval("bind .grid <Button-1> {" + click + " %x %y}")

	// Return, Down, Up, and Tab store the text and move. Escape drops
	// the edit.
	keys := []struct {
		key    string
		dc, dr int
		store  bool
	}{{"Return", 0, 1, true}, {"Down", 0, 1, true}, {"Up", 0, -1, true}, {"Tab", 1, 0, true}, {"Escape", 0, 0, false}}
	for _, k := range keys {
		cmd := tk.On(func(a []string) {
			if k.store {
				raw[cur] = tk.Eval(".bar.formula get")
				recalc()
			}
			step(k.dc, k.dr)
		})
		tk.Eval("bind .bar.formula <" + k.key + "> {" + cmd + "; break}")
	}
	selectCell(0)
}

func main() {}
