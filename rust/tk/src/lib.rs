//! The binding of the wasm interface `tk` (tk.wit) for Rust. Each type
//! is a handle of the host, and each method is one import of `raw.rs`,
//! which tools/gen.py writes. The crate adds the table of the callbacks:
//! a closure gets a number, and the export `app_event` runs it.
//!
//! A widget is a `Copy` value. A setter gives the widget back, so the
//! setters chain: `Label::new(root).text("Hi").width(20)`.

mod raw;

use std::cell::RefCell;

pub use raw::{Anchor, EventKind, Fill, Justify, Opt, Orient, Relief, Side, State};
pub use raw::{STICKY_E, STICKY_N, STICKY_S, STICKY_W};

/// A color: 0xRRGGBBAA. `Color::NONE` is the empty color of Tk.
#[derive(Clone, Copy, PartialEq, Debug)]
pub struct Color(pub u32);

impl Color {
    pub const NONE: Color = Color(0);
}

/// The color of 0xRRGGBB.
pub const fn rgb(v: u32) -> Color {
    Color((v << 8) | 0xff)
}

/// The event of the callback that runs. Each method reads one field from
/// the host.
#[derive(Clone, Copy)]
pub struct Event;

impl Event {
    pub fn x(self) -> i32 { raw::event_x() }
    pub fn y(self) -> i32 { raw::event_y() }
    pub fn root_x(self) -> i32 { raw::event_root_x() }
    pub fn root_y(self) -> i32 { raw::event_root_y() }
    pub fn button(self) -> i32 { raw::event_button() }
    pub fn delta(self) -> i32 { raw::event_delta() }
    /// The keysym of a key event, such as `Return`.
    pub fn key(self) -> String { raw::event_key() }
}

enum Slot {
    Empty,
    Many(Box<dyn FnMut(Event)>),
    Once(Box<dyn FnOnce()>),
}

thread_local! {
    static CALLBACKS: RefCell<Vec<Slot>> = const { RefCell::new(Vec::new()) };
}

/// Puts a callback in the table. Gives its number.
fn register(slot: Slot) -> i32 {
    CALLBACKS.with(|c| {
        let mut c = c.borrow_mut();
        c.push(slot);
        c.len() as i32 - 1
    })
}

fn many(f: impl FnMut(Event) + 'static) -> i32 {
    register(Slot::Many(Box::new(f)))
}

/// The export `app_event`. The host calls it for each callback.
#[no_mangle]
pub extern "C" fn app_event(id: i32) {
    // The callback leaves the table while it runs, so it can register a
    // new callback.
    let slot = CALLBACKS.with(|c| c.borrow_mut().get_mut(id as usize).map(|s| std::mem::replace(s, Slot::Empty)));
    match slot {
        Some(Slot::Many(mut f)) => {
            f(Event);
            CALLBACKS.with(|c| c.borrow_mut()[id as usize] = Slot::Many(f));
        }
        Some(Slot::Once(f)) => f(),
        _ => {}
    }
}

/// The options of `pack`.
#[derive(Clone, Copy)]
pub struct Pack {
    pub side: Side,
    pub fill: Fill,
    pub expand: bool,
    pub padx: i32,
    pub pady: i32,
}

impl Default for Pack {
    fn default() -> Pack {
        Pack { side: Side::Top, fill: Fill::None, expand: false, padx: 0, pady: 0 }
    }
}

/// The options of `grid`. `sticky` has the bits `STICKY_N` to `STICKY_W`.
#[derive(Clone, Copy, Default)]
pub struct Grid {
    pub row: i32,
    pub column: i32,
    pub rowspan: i32,
    pub columnspan: i32,
    pub sticky: i32,
    pub padx: i32,
    pub pady: i32,
}

/// The options of `place`. A width or a height of 0 keeps the natural size.
#[derive(Clone, Copy, Default)]
pub struct Place {
    pub x: i32,
    pub y: i32,
    pub width: i32,
    pub height: i32,
}

/// A Tcl variable of the host, for the options `textvariable` and `variable`.
#[derive(Clone, Copy, PartialEq)]
pub struct Var(i32);

impl Var {
    pub fn new() -> Var { Var(raw::variable_new()) }
    pub fn set(self, value: &str) { raw::variable_set(self.0, value) }
    pub fn get(self) -> String { raw::variable_get(self.0) }
    pub fn free(self) { raw::variable_free(self.0) }
}

impl Default for Var {
    fn default() -> Var { Var::new() }
}

/// A font of the host.
#[derive(Clone, Copy, PartialEq)]
pub struct Font(i32);

impl Font {
    pub fn new(family: &str, size: i32, bold: bool) -> Font { Font(raw::font_new(family, size, bold)) }
    pub fn free(self) { raw::font_free(self.0) }
}

/// A timer of `after`.
#[derive(Clone, Copy, PartialEq)]
pub struct Timer(i32);

impl Timer {
    pub fn cancel(self) { raw::after_cancel(self.0) }
}

/// Runs a closure one time after a count of milliseconds.
pub fn after(ms: i32, f: impl FnOnce() + 'static) -> Timer {
    Timer(raw::after(ms, register(Slot::Once(Box::new(f)))))
}

/// Handles the pending events and draws.
pub fn update() { raw::update() }

/// Writes a line to the standard error of the host.
pub fn log(message: &str) { raw::log(message) }

/// Runs a Tk command from a list of words, for a command that the
/// interface does not have. No word goes through the Tcl parser.
pub fn call(words: &[&str]) -> String { raw::call(words) }

/// The main window.
pub fn root() -> Widget { Widget(raw::root()) }

/// The methods of each widget type.
macro_rules! common {
    ($name:ident) => {
        impl $name {
            /// The handle of the host.
            pub fn handle(self) -> i32 { self.0 }
            /// Gives the widget a name for check scripts and tools.
            pub fn id(self, name: &str) -> Self { raw::set_id(self.0, name); self }
            pub fn text(self, v: &str) -> Self { self.set_str(Opt::Text, v) }
            pub fn width(self, v: i32) -> Self { self.set_int(Opt::Width, v) }
            pub fn height(self, v: i32) -> Self { self.set_int(Opt::Height, v) }
            pub fn background(self, v: Color) -> Self { self.set_color(Opt::Background, v) }
            pub fn foreground(self, v: Color) -> Self { self.set_color(Opt::Foreground, v) }
            pub fn anchor(self, v: Anchor) -> Self { self.set_int(Opt::Anchor, v as i32) }
            pub fn state(self, v: State) -> Self { self.set_int(Opt::State, v as i32) }
            pub fn justify(self, v: Justify) -> Self { self.set_int(Opt::Justify, v as i32) }
            pub fn relief(self, v: Relief) -> Self { self.set_int(Opt::Relief, v as i32) }
            pub fn borderwidth(self, v: i32) -> Self { self.set_int(Opt::Borderwidth, v) }
            pub fn highlightthickness(self, v: i32) -> Self { self.set_int(Opt::Highlightthickness, v) }
            pub fn font(self, f: Font) -> Self { raw::set_font(self.0, f.0); self }
            pub fn set_str(self, o: Opt, v: &str) -> Self { raw::set_str(self.0, o, v); self }
            pub fn set_int(self, o: Opt, v: i32) -> Self { raw::set_int(self.0, o, v); self }
            pub fn set_f64(self, o: Opt, v: f64) -> Self { raw::set_f64(self.0, o, v); self }
            pub fn set_bool(self, o: Opt, v: bool) -> Self { raw::set_bool(self.0, o, v); self }
            pub fn set_color(self, o: Opt, v: Color) -> Self { raw::set_color(self.0, o, v.0); self }
            pub fn set_var(self, o: Opt, v: Var) -> Self { raw::set_var(self.0, o, v.0); self }
            pub fn get_str(self, o: Opt) -> String { raw::get_str(self.0, o) }
            pub fn get_int(self, o: Opt) -> i32 { raw::get_int(self.0, o) }
            pub fn get_f64(self, o: Opt) -> f64 { raw::get_f64(self.0, o) }
            pub fn get_bool(self, o: Opt) -> bool { raw::get_bool(self.0, o) }
            pub fn pack(self, p: Pack) -> Self { raw::pack(self.0, p.side, p.fill, p.expand, p.padx, p.pady); self }
            pub fn grid(self, g: Grid) -> Self {
                raw::grid(self.0, g.row, g.column, g.rowspan, g.columnspan, g.sticky, g.padx, g.pady);
                self
            }
            pub fn place(self, p: Place) -> Self { raw::place(self.0, p.x, p.y, p.width, p.height); self }
            /// Gives a column of the grid of this widget a weight.
            pub fn grid_column(self, index: i32, weight: i32) -> Self { raw::grid_columnconfigure(self.0, index, weight); self }
            /// Gives a row of the grid of this widget a weight.
            pub fn grid_row(self, index: i32, weight: i32) -> Self { raw::grid_rowconfigure(self.0, index, weight); self }
            /// Runs a closure for an event.
            pub fn bind(self, e: EventKind, f: impl FnMut(Event) + 'static) -> Self { raw::bind(self.0, e, many(f)); self }
            /// Runs a closure for a key, by its keysym such as `Return`.
            pub fn bind_key(self, key: &str, f: impl FnMut(Event) + 'static) -> Self { raw::bind_key(self.0, key, many(f), false); self }
            /// Runs a closure for a key. No later binding of the key runs.
            pub fn bind_key_only(self, key: &str, f: impl FnMut(Event) + 'static) -> Self { raw::bind_key(self.0, key, many(f), true); self }
            /// Runs a closure for a Tk event pattern, such as `<Control-z>`.
            pub fn bind_sequence(self, sequence: &str, f: impl FnMut(Event) + 'static) -> Self { raw::bind_sequence(self.0, sequence, many(f), false); self }
            pub fn focus(self) { raw::focus(self.0) }
            /// Destroys the widget and each widget in it.
            pub fn destroy(self) { raw::destroy(self.0) }
            /// Sets the title of the window of a toplevel.
            pub fn title(self, title: &str) -> Self { raw::window_title(self.0, title); self }
            /// Sets the size of the window of a toplevel.
            pub fn geometry(self, width: i32, height: i32) -> Self { raw::window_geometry(self.0, width, height); self }
        }
    };
}

/// A widget type of one Tk class.
macro_rules! widget {
    ($name:ident, $create:ident, $doc:literal) => {
        #[doc = $doc]
        #[derive(Clone, Copy, PartialEq)]
        pub struct $name(i32);
        impl $name {
            /// Makes the widget in a parent.
            pub fn new(parent: impl Into<Widget>) -> Self { $name(raw::$create(parent.into().0)) }
        }
        impl From<$name> for Widget {
            fn from(w: $name) -> Widget { Widget(w.0) }
        }
        common!($name);
    };
}

/// A widget of each class: the main window, or the result of `into()`.
#[derive(Clone, Copy, PartialEq)]
pub struct Widget(i32);
common!(Widget);

widget!(Frame, frame, "A frame.");
widget!(Label, label, "A label.");
widget!(Button, button, "A button.");
widget!(Entry, entry, "An entry: one line of text.");
widget!(Checkbutton, checkbutton, "A checkbutton.");
widget!(Radiobutton, radiobutton, "A radiobutton.");
widget!(Scale, scale, "A scale.");
widget!(Listbox, listbox, "A listbox.");
widget!(Text, text, "A text widget.");
widget!(Canvas, canvas, "A canvas.");
widget!(Toplevel, toplevel, "A toplevel: a second window.");
widget!(Scrollbar, scrollbar, "A scrollbar.");

/// The command of a button, a checkbutton, a radiobutton, or a scale.
macro_rules! command {
    ($name:ident, $method:ident) => {
        impl $name {
            /// Runs a closure for the command of the widget.
            pub fn $method(self, mut f: impl FnMut() + 'static) -> Self {
                raw::on_command(self.0, many(move |_| f()));
                self
            }
        }
    };
}
command!(Button, on_click);
command!(Checkbutton, on_click);
command!(Radiobutton, on_click);
command!(Scale, on_change);

impl Label {
    pub fn textvariable(self, v: Var) -> Self { self.set_var(Opt::Textvariable, v) }
}

impl Checkbutton {
    pub fn variable(self, v: Var) -> Self { self.set_var(Opt::Variable, v) }
}

impl Radiobutton {
    pub fn variable(self, v: Var) -> Self { self.set_var(Opt::Variable, v) }
    /// The value that the variable gets when the user selects this button.
    pub fn value(self, v: &str) -> Self { self.set_str(Opt::Value, v) }
}

/// An index of -1 is the end.
impl Entry {
    pub fn textvariable(self, v: Var) -> Self { self.set_var(Opt::Textvariable, v) }
    pub fn get(self) -> String { raw::entry_get(self.0) }
    pub fn set(self, value: &str) { raw::entry_set(self.0, value) }
    pub fn insert(self, index: i32, value: &str) { raw::entry_insert(self.0, index, value) }
    pub fn delete(self, first: i32, last: i32) { raw::entry_delete(self.0, first, last) }
    pub fn select(self, first: i32, last: i32) { raw::entry_select(self.0, first, last) }
    pub fn cursor(self, index: i32) { raw::entry_cursor(self.0, index) }
}

/// An index of -1 is the end.
impl Listbox {
    pub fn insert(self, index: i32, value: &str) { raw::listbox_insert(self.0, index, value) }
    pub fn delete(self, first: i32, last: i32) { raw::listbox_delete(self.0, first, last) }
    /// The first selected index.
    pub fn selection(self) -> Option<usize> {
        let i = raw::listbox_selection(self.0);
        if i < 0 { None } else { Some(i as usize) }
    }
    pub fn size(self) -> usize { raw::listbox_size(self.0) as usize }
}

impl Text {
    /// Adds text at the end.
    pub fn insert(self, value: &str) { raw::text_insert(self.0, value) }
    pub fn get(self) -> String { raw::text_get(self.0) }
    /// Deletes all the text.
    pub fn clear(self) { raw::text_delete(self.0) }
}

impl Scale {
    pub fn range(self, from: f64, to: f64) -> Self { self.set_f64(Opt::From, from).set_f64(Opt::To, to) }
    pub fn orient(self, v: Orient) -> Self { self.set_int(Opt::Orient, v as i32) }
    pub fn get(self) -> f64 { raw::scale_get(self.0) }
    pub fn set(self, value: f64) { raw::scale_set(self.0, value) }
}

impl Scrollbar {
    /// Connects the scrollbar and the view of a widget.
    pub fn attach(self, target: impl Into<Widget>, vertical: bool) -> Self {
        raw::scrollbar_attach(self.0, target.into().0, vertical);
        self
    }
}

impl Canvas {
    fn item(self, i: i32) -> Item { Item { canvas: self.0, item: i } }
    pub fn create_rect(self, x1: impl Into<f64>, y1: impl Into<f64>, x2: impl Into<f64>, y2: impl Into<f64>) -> Item {
        self.item(raw::canvas_rect(self.0, x1.into(), y1.into(), x2.into(), y2.into()))
    }
    pub fn create_oval(self, x1: impl Into<f64>, y1: impl Into<f64>, x2: impl Into<f64>, y2: impl Into<f64>) -> Item {
        self.item(raw::canvas_oval(self.0, x1.into(), y1.into(), x2.into(), y2.into()))
    }
    /// A line through the points x1 y1 x2 y2 and more.
    pub fn create_line(self, points: &[f64]) -> Item { self.item(raw::canvas_line(self.0, points)) }
    pub fn create_text(self, x: impl Into<f64>, y: impl Into<f64>, value: &str) -> Item {
        self.item(raw::canvas_text(self.0, x.into(), y.into(), value))
    }
    /// The top item that is nearest to a point.
    pub fn find_closest(self, x: impl Into<f64>, y: impl Into<f64>) -> Option<Item> {
        let i = raw::canvas_find_closest(self.0, x.into(), y.into());
        if i == 0 { None } else { Some(self.item(i)) }
    }
}

/// An item of a canvas.
#[derive(Clone, Copy, PartialEq)]
pub struct Item {
    canvas: i32,
    item: i32,
}

impl Item {
    /// Gives the item a name for check scripts and tools.
    pub fn id(self, name: &str) -> Self { raw::item_set_id(self.canvas, self.item, name); self }
    pub fn fill(self, v: Color) -> Self { self.set_color(Opt::Fill, v) }
    pub fn outline(self, v: Color) -> Self { self.set_color(Opt::Outline, v) }
    pub fn width(self, v: f64) -> Self { self.set_f64(Opt::Width, v) }
    pub fn text(self, v: &str) -> Self { self.set_str(Opt::Text, v) }
    pub fn anchor(self, v: Anchor) -> Self { self.set_int(Opt::Anchor, v as i32) }
    pub fn state(self, v: State) -> Self { self.set_int(Opt::State, v as i32) }
    /// The length of the dashes of the outline.
    pub fn dash(self, v: i32) -> Self { self.set_int(Opt::Dash, v) }
    pub fn set_str(self, o: Opt, v: &str) -> Self { raw::item_set_str(self.canvas, self.item, o, v); self }
    pub fn set_int(self, o: Opt, v: i32) -> Self { raw::item_set_int(self.canvas, self.item, o, v); self }
    pub fn set_f64(self, o: Opt, v: f64) -> Self { raw::item_set_f64(self.canvas, self.item, o, v); self }
    pub fn set_color(self, o: Opt, v: Color) -> Self { raw::item_set_color(self.canvas, self.item, o, v.0); self }
    pub fn get_str(self, o: Opt) -> String { raw::item_get_str(self.canvas, self.item, o) }
    pub fn coords(self) -> Vec<f64> { raw::item_coords_get(self.canvas, self.item) }
    pub fn set_coords(self, points: &[f64]) -> Self { raw::item_coords_set(self.canvas, self.item, points); self }
    pub fn move_by(self, dx: impl Into<f64>, dy: impl Into<f64>) -> Self {
        raw::item_move(self.canvas, self.item, dx.into(), dy.into());
        self
    }
    pub fn delete(self) { raw::item_delete(self.canvas, self.item) }
    pub fn raise(self) -> Self { raw::item_raise(self.canvas, self.item); self }
    pub fn lower(self) -> Self { raw::item_lower(self.canvas, self.item); self }
    /// Runs a closure for an event on the item.
    pub fn bind(self, e: EventKind, f: impl FnMut(Event) + 'static) -> Self {
        raw::item_bind(self.canvas, self.item, e, many(f));
        self
    }
}
