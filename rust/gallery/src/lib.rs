//! The gallery app: one use of each part of the interface that the other
//! apps do not use. It has a checkbutton, two radiobuttons, a scale, a
//! listbox with a scrollbar, a text widget, variables, a font, a timer,
//! the grid and place geometry, a second window, and a canvas item with
//! a binding. A label shows the result of the last action.

pub use tk::app_event;
use tk::{
    rgb, Button, Canvas, Checkbutton, Entry, EventKind, Font, Frame, Grid, Label, Listbox, Opt, Orient, Place,
    Radiobutton, Scale, Scrollbar, Text, Toplevel, Var, STICKY_E, STICKY_N, STICKY_S, STICKY_W,
};

#[no_mangle]
pub extern "C" fn app_init() {
    let root = tk::root().title("Gallery").grid_column(1, 1).grid_row(7, 1);
    let cell = |row, column| Grid { row, column, sticky: STICKY_E | STICKY_W, padx: 4, pady: 2, ..Grid::default() };

    // The label shows a variable. Each action sets the variable.
    let out = Var::new();
    out.set("ready");
    Label::new(root).textvariable(out).font(Font::new("Helvetica", 14, true)).id("out")
        .grid(Grid { columnspan: 2, ..cell(0, 0) });

    let checked = Var::new();
    Checkbutton::new(root).text("Check").variable(checked).id("check").grid(cell(1, 0))
        .on_click(move || out.set(&format!("check {}", checked.get())));

    let choice = Var::new();
    choice.set("a");
    let radios = Frame::new(root).grid(cell(1, 1));
    for (column, value) in ["a", "b"].into_iter().enumerate() {
        Radiobutton::new(radios).text(value).variable(choice).value(value).id(&format!("radio_{value}"))
            .grid(Grid { column: column as i32, ..Grid::default() })
            .on_click(move || out.set(&format!("radio {}", choice.get())));
    }

    let scale = Scale::new(root).range(0.0, 10.0).orient(Orient::Horizontal).id("scale").grid(cell(2, 0));
    scale.on_change(move || out.set(&format!("scale {}", scale.get())));
    Button::new(root).text("Scale 7").id("scale7").grid(cell(2, 1)).on_click(move || scale.set(7.0));

    let list = Listbox::new(root).height(3).id("list").grid(cell(3, 0));
    for name in ["one", "two", "three", "four", "five"] {
        list.insert(-1, name);
    }
    list.delete(4, 4);
    Scrollbar::new(root).attach(list, true).grid(Grid { sticky: STICKY_N | STICKY_S | STICKY_W, ..cell(3, 1) });
    list.bind(EventKind::ButtonRelease, move |_| out.set(&format!("list {:?} of {}", list.selection(), list.size())));

    let text = Text::new(root).width(24).height(2).id("text").grid(cell(4, 0));
    text.insert("two ");
    text.insert("words");
    let entry = Entry::new(root).id("entry").grid(cell(4, 1));
    entry.set("abcdef");
    entry.delete(0, 2);
    entry.insert(-1, "!");
    // A key in the entry shows its keysym. Control-a has its own binding.
    entry.bind_key("", move |e| out.set(&format!("key {}", e.key())));
    entry.bind_sequence("<Control-a>", move |_| out.set("select all"));
    Button::new(root).text("Read").id("read").grid(cell(5, 0)).on_click(move || {
        out.set(&format!("{}|{}|{}", text.get(), entry.get(), entry.get_int(Opt::Width)));
        text.clear();
    });

    Button::new(root).text("Timer").id("timer").grid(cell(5, 1)).on_click(move || {
        let late = tk::after(10_000, move || out.set("late"));
        tk::after(20, move || out.set("timer"));
        late.cancel();
    });

    // A second window, and a button that destroys it.
    Button::new(root).text("Window").id("window").grid(cell(6, 0)).on_click(move || {
        let top = Toplevel::new(root).title("Second").geometry(260, 120).id("second");
        Label::new(top).text("A second window").grid(Grid::default());
        Button::new(top).text("Close").id("close").grid(Grid { row: 1, ..Grid::default() }).on_click(move || {
            top.destroy();
            // A variable and a font that the app frees.
            let v = Var::new();
            v.set("closed");
            out.set(&v.get());
            v.free();
            Font::new("Helvetica", 9, false).free();
        });
        // The timer fires in `update`, while the module runs. The host
        // runs its callback after this closure returns.
        tk::after(0, move || out.set("deferred"));
        tk::update();
        out.set("window");
    });

    // A click on the square moves it. The button reads its coordinates
    // and the nearest item to a point.
    let canvas = Canvas::new(root).width(120).height(40).background(rgb(0xffffff)).id("canvas").grid(cell(7, 0));
    let square = canvas.create_rect(10, 10, 30, 30).fill(rgb(0x60a5fa)).id("square");
    square.bind(EventKind::ButtonPress, move |e| {
        square.move_by(20, 0);
        let on_screen = e.root_x() >= 0 && e.root_y() >= 0;
        out.set(&format!("square at {} {} {} {}", e.x(), e.button(), e.delta(), on_screen));
    });
    Label::new(canvas).text("p").id("placed").place(Place { x: 100, y: 4, ..Place::default() });
    Button::new(root).text("Find").id("find").grid(cell(7, 1)).on_click(move || {
        let near = canvas.find_closest(5, 5) == Some(square.lower());
        let focus = canvas.set_bool(Opt::Takefocus, true).get_bool(Opt::Takefocus);
        out.set(&format!(
            "{:?} {} {} {} {} {} {}",
            square.coords(), near, canvas.get_int(Opt::Width), square.get_str(Opt::Fill),
            scale.get_f64(Opt::To), focus, canvas.get_str(Opt::Background),
        ));
    });
}
