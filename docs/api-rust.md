# The Rust binding

The crate `rust/tk` wraps the wasm interface [tk.wit](../tk.wit). `src/raw.rs` has the imports, the enums, and one safe function for each import. `tools/gen.py` writes it. `src/lib.rs` (399 lines, written by hand) gives each handle a type and each function a method. It builds no Tcl text.

```rust
pub use tk::app_event;
use tk::{Button, Entry, Label, Pack};

#[no_mangle]
pub extern "C" fn app_init() {
    let root = tk::root().title("Hello from Rust");
    let msg = Label::new(root).text("Type a name.").id("msg");
    let name = Entry::new(root).width(24).id("name");
    let greet = Button::new(root).text("Greet").id("greet").on_click(move || {
        msg.text(&format!("Hello, {}, from Rust!", name.get()));
    });
    let pad = Pack { padx: 16, pady: 8, ..Pack::default() };
    msg.pack(pad);
    name.pack(pad);
    greet.pack(pad);
}
```

An app is a `cdylib` crate. It exports `app_init`, and `pub use tk::app_event` exports the function that runs the callbacks.

## The types

| Type | What it is |
|---|---|
| `Widget` | A widget of each class. `tk::root()` gives the main window. |
| `Frame`, `Label`, `Button`, `Entry`, `Checkbutton`, `Radiobutton`, `Scale`, `Listbox`, `Text`, `Canvas`, `Toplevel`, `Scrollbar` | One type for each class. `Type::new(parent)` makes the widget. |
| `Item` | An item of a canvas. |
| `Var`, `Font`, `Timer` | A variable, a font, and a timer of the host. |
| `Event` | The event of the callback that runs: `x()`, `y()`, `root_x()`, `root_y()`, `button()`, `delta()`, `key()`. |
| `Color` | `rgb(0x60a5fa)`, or `Color::NONE` for the empty color. |
| `Pack`, `Grid`, `Place` | The options of the geometry methods, as structs with `Default`. |
| `Opt`, `Anchor`, `State`, `Justify`, `Relief`, `Orient`, `Side`, `Fill`, `EventKind` | The enums of tk.wit. |

Each type is `Copy`: a value is a handle, and a closure gets a copy with `move`.

## The methods

- **Options.** A setter gives the widget back, so the setters chain: `text`, `width`, `height`, `background`, `foreground`, `anchor`, `state`, `justify`, `relief`, `borderwidth`, `highlightthickness`, `font`, and `id`. `set_str`, `set_int`, `set_f64`, `set_bool`, and `set_color` set an option by its `Opt` case. `get_str`, `get_int`, `get_f64`, and `get_bool` read one.
- **Geometry.** `pack(Pack)`, `grid(Grid)`, `place(Place)`, `grid_column(index, weight)`, `grid_row(index, weight)`.
- **Callbacks.** `on_click(|| ...)` for a button, a checkbutton, and a radiobutton. `on_change(|| ...)` for a scale. `bind(EventKind, |e| ...)`, `bind_key("Return", |e| ...)`, `bind_key_only` (no later binding of the key runs), and `bind_sequence("<Control-z>", |e| ...)`. `tk::after(ms, || ...)` gives a `Timer` with `cancel`.
- **Widgets.** `Entry`: `get`, `set`, `insert`, `delete`, `select`, `cursor`. `Listbox`: `insert`, `delete`, `selection`, `size`. `Text`: `insert`, `get`, `clear`. `Scale`: `range`, `orient`, `get`, `set`. `Scrollbar`: `attach`. `Label`, `Entry`, `Checkbutton`, and `Radiobutton` have `textvariable` or `variable`.
- **Canvas.** `create_rect`, `create_oval`, `create_line`, `create_text`, and `find_closest`. `Item`: `fill`, `outline`, `width`, `text`, `anchor`, `state`, `dash`, `id`, `coords`, `set_coords`, `move_by`, `raise`, `lower`, `delete`, `bind`.
- **Windows.** `title`, `geometry`, `focus`, `destroy`, and `tk::update()`.
- **The rest.** `tk::call(&["wm", "attributes", ".", "-topmost", "1"])` runs a Tk command that the interface does not have. Each word is one argument, with no quoting. `tk::log` writes a line to the standard error.

## Build

```sh
rustup target add wasm32-unknown-unknown
make rust
```

The module has no WASI import. It uses the standard library for `String`, `Vec`, and `format!`.
