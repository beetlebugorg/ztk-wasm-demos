//! The vector drawing app: a canvas with rectangles, ellipses, and lines.
//! A drag with a shape tool draws a shape. The select tool selects the
//! top shape under the pointer, and a drag moves it. Delete removes the
//! selected shape, and a color button changes its fill.
//!
//! The app has the list of the shapes and does the hit test: the box of a
//! rectangle, the equation of an ellipse, and the distance to a line. The
//! canvas only draws the items.

pub use tk::app_event;
use std::cell::RefCell;
use std::rc::Rc;

const COLORS: [&str; 5] = ["#60a5fa", "#f87171", "#34d399", "#fbbf24", "#a78bfa"];
const TOOLS: [&str; 4] = ["select", "rect", "oval", "line"];

struct Shape {
    id: u32,
    kind: usize, // an index of TOOLS: 1 rect, 2 oval, 3 line
    x0: i32,
    y0: i32,
    x1: i32,
    y1: i32,
}

enum Drag {
    None,
    Draw,
    Move(i32, i32), // the last point of the pointer
}

struct App {
    shapes: Vec<Shape>, // from the bottom to the top
    sel: Option<u32>,
    next: u32,
    tool: usize,
    color: usize,
    drag: Drag,
}

impl Shape {
    /// True when the point is on the shape.
    fn hit(&self, x: i32, y: i32) -> bool {
        let (x, y) = (x as f64, y as f64);
        let (x0, y0, x1, y1) = (self.x0 as f64, self.y0 as f64, self.x1 as f64, self.y1 as f64);
        match self.kind {
            1 => x >= x0 && x <= x1 && y >= y0 && y <= y1,
            2 => {
                let (rx, ry) = ((x1 - x0) / 2.0, (y1 - y0) / 2.0);
                if rx <= 0.0 || ry <= 0.0 { return false; }
                let (dx, dy) = ((x - x0 - rx) / rx, (y - y0 - ry) / ry);
                dx * dx + dy * dy <= 1.0
            }
            _ => {
                // The distance from the point to the segment, at most 5.
                let (vx, vy) = (x1 - x0, y1 - y0);
                let len2 = vx * vx + vy * vy;
                let t = if len2 == 0.0 { 0.0 } else { (((x - x0) * vx + (y - y0) * vy) / len2).clamp(0.0, 1.0) };
                let (dx, dy) = (x - x0 - t * vx, y - y0 - t * vy);
                dx * dx + dy * dy <= 25.0
            }
        }
    }

    fn coords(&self) -> String {
        format!("{} {} {} {}", self.x0, self.y0, self.x1, self.y1)
    }
}

impl App {
    fn find(&self, id: u32) -> Option<usize> {
        self.shapes.iter().position(|s| s.id == id)
    }

    /// Shows the frame of the selected shape and writes the status line.
    fn show(&self) {
        let mut s = String::new();
        let mut what = String::from("no selection");
        match self.sel.and_then(|id| self.find(id)) {
            Some(i) => {
                let sh = &self.shapes[i];
                let (l, r) = (sh.x0.min(sh.x1), sh.x0.max(sh.x1));
                let (t, b) = (sh.y0.min(sh.y1), sh.y0.max(sh.y1));
                s += &format!(".c coords sel {} {} {} {}\n.c itemconfigure sel -state normal\n.c raise sel\n", l - 3, t - 3, r + 3, b + 3);
                what = format!("selected s{} {}", sh.id, TOOLS[sh.kind]);
            }
            None => s += ".c itemconfigure sel -state hidden\n",
        }
        s += &format!(".status configure -text {{tool {} | {} shapes | {}}}", TOOLS[self.tool], self.shapes.len(), what);
        tk::eval(&s);
    }

    fn press(&mut self, x: i32, y: i32) {
        tk::eval("focus .c");
        if self.tool == 0 {
            self.sel = self.shapes.iter().rev().find(|s| s.hit(x, y)).map(|s| s.id);
            self.drag = if self.sel.is_some() { Drag::Move(x, y) } else { Drag::None };
        } else {
            let id = self.next;
            self.next += 1;
            let sh = Shape { id, kind: self.tool, x0: x, y0: y, x1: x, y1: y };
            let (item, style) = match self.tool {
                1 => ("rectangle", "-outline #1e3a8a -width 2"),
                2 => ("oval", "-outline #1e3a8a -width 2"),
                _ => ("line", "-width 3"),
            };
            tk::eval(&format!(".c create {item} {} -fill {} {style} -tags {{shape s{id}}}", sh.coords(), COLORS[self.color]));
            self.shapes.push(sh);
            self.sel = Some(id);
            self.drag = Drag::Draw;
        }
        self.show();
    }

    fn motion(&mut self, x: i32, y: i32) {
        let Some(i) = self.sel.and_then(|id| self.find(id)) else { return };
        let sh = &mut self.shapes[i];
        match self.drag {
            Drag::None => return,
            Drag::Draw => {
                sh.x1 = x;
                sh.y1 = y;
            }
            Drag::Move(px, py) => {
                sh.x0 += x - px;
                sh.x1 += x - px;
                sh.y0 += y - py;
                sh.y1 += y - py;
                self.drag = Drag::Move(x, y);
            }
        }
        tk::eval(&format!(".c coords s{} {}", sh.id, sh.coords()));
        self.show();
    }

    fn release(&mut self) {
        if let (Drag::Draw, Some(i)) = (&self.drag, self.sel.and_then(|id| self.find(id))) {
            let sh = &mut self.shapes[i];
            if (sh.x1 - sh.x0).abs() < 3 && (sh.y1 - sh.y0).abs() < 3 {
                // A click with a shape tool draws no shape.
                self.remove();
            } else if sh.kind != 3 {
                // A rectangle and an ellipse keep the top left corner first.
                if sh.x0 > sh.x1 { std::mem::swap(&mut sh.x0, &mut sh.x1); }
                if sh.y0 > sh.y1 { std::mem::swap(&mut sh.y0, &mut sh.y1); }
                tk::eval(&format!(".c coords s{} {}", sh.id, sh.coords()));
            }
        }
        self.drag = Drag::None;
        self.show();
    }

    /// Removes the selected shape.
    fn remove(&mut self) {
        if let Some(i) = self.sel.and_then(|id| self.find(id)) {
            let sh = self.shapes.remove(i);
            tk::eval(&format!(".c delete s{}", sh.id));
        }
        self.sel = None;
        self.show();
    }

    /// Sets the color of the next shape and of the selected shape.
    fn fill(&mut self, color: usize) {
        self.color = color;
        if let Some(id) = self.sel {
            tk::eval(&format!(".c itemconfigure s{id} -fill {}", COLORS[color]));
        }
        tk::eval(&format!(".tools.now configure -background {}", COLORS[color]));
    }
}

#[no_mangle]
pub extern "C" fn app_init() {
    let app = Rc::new(RefCell::new(App { shapes: Vec::new(), sel: None, next: 1, tool: 1, color: 0, drag: Drag::None }));
    let mut s = String::from("wm title . Vector\nframe .tools\n");
    for (i, tool) in TOOLS.iter().enumerate() {
        let a = app.clone();
        let cmd = tk::on(move |_| {
            let mut a = a.borrow_mut();
            a.tool = i;
            a.show();
        });
        s += &format!("button .tools.{tool} -text {tool} -command {{{cmd}}}\npack .tools.{tool} -side left -padx 2\n");
    }
    let a = app.clone();
    let delete = tk::on(move |_| a.borrow_mut().remove());
    s += &format!("button .tools.delete -text delete -command {{{delete}}}\npack .tools.delete -side left -padx 8\n");
    for (i, color) in COLORS.iter().enumerate() {
        let a = app.clone();
        let cmd = tk::on(move |_| a.borrow_mut().fill(i));
        s += &format!("frame .tools.c{i} -width 22 -height 22 -background {color}\nbind .tools.c{i} <Button-1> {{{cmd}}}\npack .tools.c{i} -side left -padx 2\n");
    }
    s += &format!("frame .tools.now -width 44 -height 22 -background {}\npack .tools.now -side right -padx 2\n", COLORS[0]);
    s += "canvas .c -width 600 -height 380 -background white -highlightthickness 0 -borderwidth 0\n";
    s += "label .status -anchor w\npack .tools -fill x -padx 6 -pady 6\npack .c -padx 6\npack .status -fill x -padx 6 -pady 4\n";
    s += ".c create rectangle 0 0 0 0 -outline #2563eb -dash {4 3} -state hidden -tags sel\n";

    let a = app.clone();
    let press = tk::on(move |p| a.borrow_mut().press(p[0].parse().unwrap_or(0), p[1].parse().unwrap_or(0)));
    let a = app.clone();
    let motion = tk::on(move |p| a.borrow_mut().motion(p[0].parse().unwrap_or(0), p[1].parse().unwrap_or(0)));
    let a = app.clone();
    let release = tk::on(move |_| a.borrow_mut().release());
    s += &format!("bind .c <ButtonPress-1> {{{press} %x %y}}\nbind .c <B1-Motion> {{{motion} %x %y}}\nbind .c <ButtonRelease-1> {{{release}}}\n");
    s += &format!("bind .c <Delete> {{{delete}}}\nbind .c <BackSpace> {{{delete}}}\n");
    tk::eval(&s);
    app.borrow().show();
}
