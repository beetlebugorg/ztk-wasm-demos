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
use tk::{rgb, Anchor, Button, Canvas, EventKind, Fill, Frame, Item, Label, Pack, Side, State};

const COLORS: [u32; 5] = [0x60a5fa, 0xf87171, 0x34d399, 0xfbbf24, 0xa78bfa];
const TOOLS: [&str; 4] = ["select", "rect", "oval", "line"];

struct Shape {
    id: u32,
    kind: usize, // an index of TOOLS: 1 rect, 2 oval, 3 line
    item: Item,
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
    canvas: Canvas,
    frame: Item,   // the frame of the selected shape
    now: Frame,    // shows the color of the next shape
    status: Label,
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

    /// Moves the item to the corners of the shape.
    fn place(&self) {
        self.item.set_coords(&[self.x0 as f64, self.y0 as f64, self.x1 as f64, self.y1 as f64]);
    }
}

impl App {
    fn find(&self, id: u32) -> Option<usize> {
        self.shapes.iter().position(|s| s.id == id)
    }

    /// Shows the frame of the selected shape and writes the status line.
    fn show(&self) {
        let mut what = String::from("no selection");
        match self.sel.and_then(|id| self.find(id)) {
            Some(i) => {
                let sh = &self.shapes[i];
                let (l, r) = (sh.x0.min(sh.x1), sh.x0.max(sh.x1));
                let (t, b) = (sh.y0.min(sh.y1), sh.y0.max(sh.y1));
                self.frame.set_coords(&[(l - 3) as f64, (t - 3) as f64, (r + 3) as f64, (b + 3) as f64]);
                self.frame.state(State::Normal).raise();
                what = format!("selected s{} {}", sh.id, TOOLS[sh.kind]);
            }
            None => {
                self.frame.state(State::Hidden);
            }
        }
        self.status.text(&format!("tool {} | {} shapes | {}", TOOLS[self.tool], self.shapes.len(), what));
    }

    fn press(&mut self, x: i32, y: i32) {
        self.canvas.focus();
        if self.tool == 0 {
            self.sel = self.shapes.iter().rev().find(|s| s.hit(x, y)).map(|s| s.id);
            self.drag = if self.sel.is_some() { Drag::Move(x, y) } else { Drag::None };
        } else {
            let id = self.next;
            self.next += 1;
            let color = rgb(COLORS[self.color]);
            let item = match self.tool {
                1 => self.canvas.create_rect(x, y, x, y).fill(color).outline(rgb(0x1e3a8a)).width(2.0),
                2 => self.canvas.create_oval(x, y, x, y).fill(color).outline(rgb(0x1e3a8a)).width(2.0),
                _ => self.canvas.create_line(&[x as f64, y as f64, x as f64, y as f64]).fill(color).width(3.0),
            };
            item.id(&format!("s{id}"));
            self.shapes.push(Shape { id, kind: self.tool, item, x0: x, y0: y, x1: x, y1: y });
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
        sh.place();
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
                sh.place();
            }
        }
        self.drag = Drag::None;
        self.show();
    }

    /// Removes the selected shape.
    fn remove(&mut self) {
        if let Some(i) = self.sel.and_then(|id| self.find(id)) {
            self.shapes.remove(i).item.delete();
        }
        self.sel = None;
        self.show();
    }

    /// Sets the color of the next shape and of the selected shape.
    fn fill(&mut self, color: usize) {
        self.color = color;
        if let Some(i) = self.sel.and_then(|id| self.find(id)) {
            self.shapes[i].item.fill(rgb(COLORS[color]));
        }
        self.now.background(rgb(COLORS[color]));
    }
}

#[no_mangle]
pub extern "C" fn app_init() {
    let root = tk::root().title("Vector");
    let tools = Frame::new(root);
    let canvas = Canvas::new(root).width(600).height(380).background(rgb(0xffffff)).highlightthickness(0).borderwidth(0).id("canvas");
    let status = Label::new(root).anchor(Anchor::W).id("status");
    let now = Frame::new(tools).width(44).height(22).background(rgb(COLORS[0]));
    let frame = canvas.create_rect(0, 0, 0, 0).outline(rgb(0x2563eb)).dash(4).state(State::Hidden).id("sel");
    let app = Rc::new(RefCell::new(App {
        shapes: Vec::new(), sel: None, next: 1, tool: 1, color: 0, drag: Drag::None, canvas, frame, now, status,
    }));

    let left = |padx| Pack { side: Side::Left, padx, ..Pack::default() };
    for (i, tool) in TOOLS.iter().enumerate() {
        let a = app.clone();
        Button::new(tools).text(tool).id(tool).pack(left(2)).on_click(move || {
            let mut a = a.borrow_mut();
            a.tool = i;
            a.show();
        });
    }
    let a = app.clone();
    Button::new(tools).text("delete").id("delete").pack(left(8)).on_click(move || a.borrow_mut().remove());
    for (i, color) in COLORS.iter().enumerate() {
        let a = app.clone();
        Frame::new(tools).width(22).height(22).background(rgb(*color)).id(&format!("c{i}")).pack(left(2))
            .bind(EventKind::ButtonPress, move |_| a.borrow_mut().fill(i));
    }
    now.pack(Pack { side: Side::Right, padx: 2, ..Pack::default() });
    tools.pack(Pack { fill: Fill::X, padx: 6, pady: 6, ..Pack::default() });
    canvas.pack(Pack { padx: 6, ..Pack::default() });
    status.pack(Pack { fill: Fill::X, padx: 6, pady: 4, ..Pack::default() });

    let a = app.clone();
    canvas.bind(EventKind::ButtonPress, move |e| a.borrow_mut().press(e.x(), e.y()));
    let a = app.clone();
    canvas.bind(EventKind::ButtonMotion, move |e| a.borrow_mut().motion(e.x(), e.y()));
    let a = app.clone();
    canvas.bind(EventKind::ButtonRelease, move |_| a.borrow_mut().release());
    for key in ["Delete", "BackSpace"] {
        let a = app.clone();
        canvas.bind_key(key, move |_| a.borrow_mut().remove());
    }
    app.borrow().show();
}
