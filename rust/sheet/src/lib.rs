//! The spreadsheet app: a grid of 8 columns and 12 rows on a canvas, and
//! a formula bar. A formula starts with `=`. It has numbers, cell names,
//! `+ - * /`, parentheses, and `SUM(A1:B3)`.
//!
//! The parser is a recursive descent parser that computes the value as it
//! reads. A cell name computes the value of that cell first. A mark for
//! each cell finds a cycle: a cell that is in progress gives `#CYCLE`.
//! Each edit computes each cell again, and the app sends a command only
//! for a cell whose text changed.

pub use tk::app_event;
use std::cell::RefCell;
use std::rc::Rc;

const COLS: usize = 8;
const ROWS: usize = 12;
const CW: i32 = 84; // the width of a column
const RH: i32 = 24; // the height of a row
const HW: i32 = 40; // the width of the header column
const HH: i32 = 24; // the height of the header row

#[derive(Clone, PartialEq)]
enum Value {
    Empty,
    Num(f64),
    Text(String),
    Err(&'static str),
}

struct Sheet {
    raw: Vec<String>,   // the text that the user typed, for each cell
    val: Vec<Value>,    // the value of each cell
    mark: Vec<u8>,      // 0: not computed, 1: in progress, 2: done
    shown: Vec<String>, // the text that the canvas shows
    cur: usize,         // the active cell
}

fn name(i: usize) -> String {
    format!("{}{}", (b'A' + (i % COLS) as u8) as char, i / COLS + 1)
}

/// The text of a number: at most 4 decimals, with no zeros at the end.
fn format_num(v: f64) -> String {
    if !v.is_finite() {
        return "#NUM".into();
    }
    let r = (v * 10000.0).round() / 10000.0;
    if r == r.trunc() {
        return format!("{}", r as i64);
    }
    let s = format!("{r:.4}");
    s.trim_end_matches('0').to_string()
}

struct Parser<'a> {
    s: &'a [u8],
    p: usize,
    sheet: &'a mut Sheet,
}

impl Parser<'_> {
    fn skip(&mut self) {
        while self.p < self.s.len() && self.s[self.p] == b' ' {
            self.p += 1;
        }
    }

    fn peek(&mut self) -> u8 {
        self.skip();
        if self.p < self.s.len() { self.s[self.p] } else { 0 }
    }

    fn expr(&mut self) -> Result<f64, &'static str> {
        let mut v = self.term()?;
        loop {
            match self.peek() {
                b'+' => { self.p += 1; v += self.term()?; }
                b'-' => { self.p += 1; v -= self.term()?; }
                _ => return Ok(v),
            }
        }
    }

    fn term(&mut self) -> Result<f64, &'static str> {
        let mut v = self.factor()?;
        loop {
            match self.peek() {
                b'*' => { self.p += 1; v *= self.factor()?; }
                b'/' => {
                    self.p += 1;
                    let d = self.factor()?;
                    if d == 0.0 { return Err("#DIV/0"); }
                    v /= d;
                }
                _ => return Ok(v),
            }
        }
    }

    fn factor(&mut self) -> Result<f64, &'static str> {
        let c = self.peek();
        if c == b'-' {
            self.p += 1;
            return Ok(-self.factor()?);
        }
        if c == b'(' {
            self.p += 1;
            let v = self.expr()?;
            if self.peek() != b')' { return Err("#ERR"); }
            self.p += 1;
            return Ok(v);
        }
        if c.is_ascii_digit() || c == b'.' {
            let start = self.p;
            while self.p < self.s.len() && (self.s[self.p].is_ascii_digit() || self.s[self.p] == b'.') {
                self.p += 1;
            }
            let text = std::str::from_utf8(&self.s[start..self.p]).unwrap_or("");
            return text.parse::<f64>().map_err(|_| "#ERR");
        }
        if c.is_ascii_alphabetic() {
            let start = self.p;
            while self.p < self.s.len() && self.s[self.p].is_ascii_alphabetic() {
                self.p += 1;
            }
            let word = self.s[start..self.p].to_ascii_uppercase();
            if word == b"SUM" {
                return self.sum();
            }
            self.p = start;
            let i = self.cell()?;
            return match self.sheet.compute(i) {
                Value::Num(n) => Ok(n),
                Value::Empty => Ok(0.0),
                Value::Text(_) => Err("#VALUE"),
                Value::Err(e) => Err(e),
            };
        }
        Err("#ERR")
    }

    /// Reads a cell name. Gives the index of the cell.
    fn cell(&mut self) -> Result<usize, &'static str> {
        let c = self.peek().to_ascii_uppercase();
        if !c.is_ascii_uppercase() { return Err("#ERR"); }
        self.p += 1;
        let start = self.p;
        let mut row = 0usize;
        while self.p < self.s.len() && self.s[self.p].is_ascii_digit() && self.p - start < 4 {
            row = row * 10 + (self.s[self.p] - b'0') as usize;
            self.p += 1;
        }
        if self.p == start { return Err("#ERR"); }
        let col = (c - b'A') as usize;
        if col >= COLS || row < 1 || row > ROWS { return Err("#REF"); }
        Ok((row - 1) * COLS + col)
    }

    /// Reads `(A1:B3)` after the word SUM. Adds the numbers of the block.
    fn sum(&mut self) -> Result<f64, &'static str> {
        if self.peek() != b'(' { return Err("#ERR"); }
        self.p += 1;
        let a = self.cell()?;
        if self.peek() != b':' { return Err("#ERR"); }
        self.p += 1;
        let b = self.cell()?;
        if self.peek() != b')' { return Err("#ERR"); }
        self.p += 1;
        let (r0, r1) = ((a / COLS).min(b / COLS), (a / COLS).max(b / COLS));
        let (c0, c1) = ((a % COLS).min(b % COLS), (a % COLS).max(b % COLS));
        let mut total = 0.0;
        for r in r0..=r1 {
            for c in c0..=c1 {
                match self.sheet.compute(r * COLS + c) {
                    Value::Num(n) => total += n,
                    Value::Err(e) => return Err(e),
                    _ => {}
                }
            }
        }
        Ok(total)
    }
}

impl Sheet {
    fn new() -> Sheet {
        let n = COLS * ROWS;
        Sheet {
            raw: vec![String::new(); n],
            val: vec![Value::Empty; n],
            mark: vec![0; n],
            shown: vec![String::new(); n],
            cur: 0,
        }
    }

    /// The value of a cell. Computes it if the mark is 0.
    fn compute(&mut self, i: usize) -> Value {
        match self.mark[i] {
            2 => return self.val[i].clone(),
            1 => return Value::Err("#CYCLE"),
            _ => {}
        }
        self.mark[i] = 1;
        let raw = self.raw[i].clone();
        let text = raw.trim();
        let v = if text.is_empty() {
            Value::Empty
        } else if let Some(formula) = text.strip_prefix('=') {
            let mut p = Parser { s: formula.as_bytes(), p: 0, sheet: self };
            match p.expr() {
                Ok(_) if p.peek() != 0 => Value::Err("#ERR"),
                Ok(n) => Value::Num(n),
                Err(e) => Value::Err(e),
            }
        } else if let Ok(n) = text.parse::<f64>() {
            Value::Num(n)
        } else {
            Value::Text(text.to_string())
        };
        self.val[i] = v.clone();
        self.mark[i] = 2;
        v
    }

    /// Computes each cell again and updates the text items that changed.
    fn recalc(&mut self) {
        self.mark.iter_mut().for_each(|m| *m = 0);
        let mut script = String::new();
        for i in 0..COLS * ROWS {
            let v = self.compute(i);
            let (text, right) = match &v {
                Value::Empty => (String::new(), false),
                Value::Num(n) => (format_num(*n), true),
                Value::Text(t) => (t.clone(), false),
                Value::Err(e) => (e.to_string(), true),
            };
            if text == self.shown[i] { continue; }
            let (col, row) = ((i % COLS) as i32, (i / COLS) as i32);
            let y = HH + row * RH + RH / 2;
            let (x, anchor) = if right { (HW + (col + 1) * CW - 6, "e") } else { (HW + col * CW + 6, "w") };
            let fill = if matches!(v, Value::Err(_)) { "#dc2626" } else { "#111827" };
            let tag = name(i);
            script += &format!(
                ".grid coords t_{tag} {x} {y}\n.grid itemconfigure t_{tag} -anchor {anchor} -fill {fill} -text {}\n",
                tk::quote(&text)
            );
            self.shown[i] = text;
        }
        if !script.is_empty() {
            tk::eval(&script);
        }
    }

    /// Makes a cell the active cell: moves the frame, and puts the text of
    /// the cell in the formula bar.
    fn select(&mut self, i: usize) {
        self.cur = i;
        let (col, row) = ((i % COLS) as i32, (i / COLS) as i32);
        let (x, y) = (HW + col * CW, HH + row * RH);
        tk::eval(&format!(
            ".grid coords sel {x} {y} {} {}\n.bar.cell configure -text {}\n.bar.formula delete 0 end\n.bar.formula insert 0 {}\n.bar.formula selection range 0 end\n.bar.formula icursor end\nfocus .bar.formula",
            x + CW, y + RH, name(i), tk::quote(&self.raw[i])
        ));
        self.status();
    }

    fn status(&self) {
        let text = match &self.val[self.cur] {
            Value::Empty => format!("{} is empty", name(self.cur)),
            Value::Num(n) => format!("{} = {}", name(self.cur), format_num(*n)),
            Value::Text(t) => format!("{} = {}", name(self.cur), t),
            Value::Err(e) => format!("{} = {}", name(self.cur), e),
        };
        tk::eval(&format!(".status configure -text {}", tk::quote(&text)));
    }

    /// Stores the text of the formula bar in the active cell.
    fn commit(&mut self) {
        self.raw[self.cur] = tk::eval(".bar.formula get");
        self.recalc();
    }

    /// Moves the active cell by a count of columns and rows.
    fn step(&mut self, dc: i32, dr: i32) {
        let col = ((self.cur % COLS) as i32 + dc).clamp(0, COLS as i32 - 1);
        let row = ((self.cur / COLS) as i32 + dr).clamp(0, ROWS as i32 - 1);
        self.select(row as usize * COLS + col as usize);
    }
}

/// Draws the grid, the headers, one text item for each cell, and the frame
/// of the active cell.
fn build() {
    let (w, h) = (HW + COLS as i32 * CW, HH + ROWS as i32 * RH);
    let mut s = String::from("wm title . Spreadsheet\nframe .bar\nlabel .bar.cell -width 4 -text A1\nentry .bar.formula\n");
    s += "pack .bar.cell -side left -padx 4\npack .bar.formula -side left -fill x -expand 1\n";
    s += &format!("canvas .grid -width {w} -height {h} -background white -highlightthickness 0\n");
    s += "label .status -anchor w\npack .bar -fill x -padx 6 -pady 6\npack .grid -padx 6\npack .status -fill x -padx 6 -pady 4\n";
    s += &format!(".grid create rectangle 0 0 {w} {HH} -fill #f4f5f7 -outline {{}}\n");
    s += &format!(".grid create rectangle 0 0 {HW} {h} -fill #f4f5f7 -outline {{}}\n");
    for c in 0..=COLS as i32 {
        let x = HW + c * CW;
        s += &format!(".grid create line {x} 0 {x} {h} -fill #d5d9e0\n");
        if c < COLS as i32 {
            s += &format!(".grid create text {} {} -text {} -fill #5b6472\n", x + CW / 2, HH / 2, (b'A' + c as u8) as char);
        }
    }
    for r in 0..=ROWS as i32 {
        let y = HH + r * RH;
        s += &format!(".grid create line 0 {y} {w} {y} -fill #d5d9e0\n");
        if r < ROWS as i32 {
            s += &format!(".grid create text {} {} -text {} -fill #5b6472\n", HW / 2, y + RH / 2, r + 1);
        }
    }
    for i in 0..COLS * ROWS {
        s += &format!(".grid create text 0 0 -tags t_{}\n", name(i));
    }
    s += ".grid create rectangle 0 0 0 0 -outline #2563eb -width 2 -tags sel\n";
    tk::eval(&s);
}

#[no_mangle]
pub extern "C" fn app_init() {
    build();
    let sheet = Rc::new(RefCell::new(Sheet::new()));
    let start = [
        ("A1", "Item"), ("B1", "Qty"), ("C1", "Price"), ("D1", "Total"),
        ("A2", "Pens"), ("B2", "12"), ("C2", "1.5"), ("D2", "=B2*C2"),
        ("A3", "Paper"), ("B3", "5"), ("C3", "4.25"), ("D3", "=B3*C3"),
        ("A4", "Ink"), ("B4", "2"), ("C4", "19.9"), ("D4", "=B4*C4"),
        ("A5", "Sum"), ("B5", "=SUM(B2:B4)"), ("D5", "=SUM(D2:D4)"),
        ("A6", "Average"), ("D6", "=D5/B5"),
    ];
    {
        let mut sh = sheet.borrow_mut();
        for (cell, text) in start {
            let b = cell.as_bytes();
            let i = (b[1] - b'1') as usize * COLS + (b[0] - b'A') as usize;
            sh.raw[i] = text.to_string();
        }
        sh.recalc();
    }

    // A click selects the cell under the pointer.
    let sh = sheet.clone();
    let click = tk::on(move |a| {
        let x: i32 = a[0].parse().unwrap_or(0);
        let y: i32 = a[1].parse().unwrap_or(0);
        if x < HW || y < HH { return; }
        let (col, row) = (((x - HW) / CW) as usize, ((y - HH) / RH) as usize);
        if col < COLS && row < ROWS {
            sh.borrow_mut().select(row * COLS + col);
        }
    });
    tk::eval(&format!("bind .grid <Button-1> {{{click} %x %y}}"));

    // Return, Down, and Up store the text and move. Escape drops the edit.
    for (key, dc, dr, store) in [("Return", 0, 1, true), ("Down", 0, 1, true), ("Up", 0, -1, true), ("Tab", 1, 0, true), ("Escape", 0, 0, false)] {
        let sh = sheet.clone();
        let cmd = tk::on(move |_| {
            let mut sh = sh.borrow_mut();
            if store { sh.commit(); }
            sh.step(dc, dr);
        });
        tk::eval(&format!("bind .bar.formula <{key}> {{{cmd}; break}}"));
    }
    sheet.borrow_mut().select(0);
}
