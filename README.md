# ztk-wasm-demos

This repository shows GUI apps written in Rust, Go, and JavaScript that run in [ztk](https://github.com/beetlebugorg/ztk), a Tk toolkit. Each app is a WebAssembly module. `ztcl::wasm`, the WebAssembly engine of the Tcl interpreter of ztk, runs the module. The module imports the Tk API as typed wasm functions: the module `tk`. One interface file, [tk.wit](tk.wit), defines these functions for each language.

![The spreadsheet app](shots/rust-sheet.png)

## The wasm interface

[tk.wit](tk.wit) is the one definition of the interface. It has 91 functions. A widget, a canvas item, a variable, a font, and a timer are handles from the host. An option is a case of an enum, and a number goes as a number. No Tcl text goes from the app to the host. An excerpt:

```wit
interface tk {
    type widget = s32;
    type item = s32;
    type color = u32;

    enum opt { text, width, height, background, foreground, fill, outline, anchor, state, ... }
    enum side { top, bottom, left, right }
    enum event-kind { button-press, button-release, button-motion, motion, ... }

    root: func() -> widget;
    label: func(parent: widget) -> widget;
    button: func(parent: widget) -> widget;
    entry: func(parent: widget) -> widget;
    canvas: func(parent: widget) -> widget;
    destroy: func(w: widget);

    set-str: func(w: widget, o: opt, value: string);
    set-int: func(w: widget, o: opt, value: s32);
    set-color: func(w: widget, o: opt, value: color);
    get-str: func(w: widget, o: opt) -> string;

    on-command: func(w: widget, callback: s32);
    bind: func(w: widget, e: event-kind, callback: s32);
    after: func(ms: s32, callback: s32) -> timer;
    event-x: func() -> s32;
    event-key: func() -> string;

    pack: func(w: widget, s: side, f: fill, expand: bool, padx: s32, pady: s32);
    entry-get: func(w: widget) -> string;

    canvas-rect: func(c: widget, x1: f64, y1: f64, x2: f64, y2: f64) -> item;
    item-coords-set: func(c: widget, i: item, points: list<f64>);
    item-set-color: func(c: widget, i: item, o: opt, value: color);

    // Runs a Tk command from a list of words. No word goes through the Tcl parser.
    call: func(words: list<string>) -> string;
}
```

The file has the form of a WIT interface. The module is a core WebAssembly module, and the component model tools are not in use: each function is one core import `tk.NAME`. A string parameter is a pointer and a byte length. A string result goes into a buffer of the module. The app exports `app_init()` and `app_event(callback: i32)`. [docs/abi.md](docs/abi.md) has the core signature of each function and the rules.

`tools/gen.py` reads tk.wit and writes the files that follow from it (`make gen`):

| File | What it has |
|---|---|
| `host/glue.tcl` | One Tcl proc for each import. It reads the core arguments and writes the result. |
| `rust/tk/src/raw.rs`, `go/tk/raw.go`, `js/raw.c`, `js/raw.js` | The imports, the enums, and one function for each import, for each language. |
| `docs/abi.md` | The core signatures. |

The host is Tcl code in this demo. `host/tk.tcl` (324 lines) has one proc for each function over the commands of Tk, and the handle tables. `host/run.tcl` loads a module and routes the events. No app has its own Tcl code. A native implementation of the module `tk` inside ztk is the next step: it removes the Tcl layer between the import and the widget.

## The hello app in each language

Each language has a binding written by hand over its generated import layer. A binding gives each handle a type and each function a method. It builds no Tcl text.

Rust ([docs/api-rust.md](docs/api-rust.md)):

```rust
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
```

Go ([docs/api-go.md](docs/api-go.md)):

```go
root := tk.Root()
root.SetTitle("Hello from Go")
msg := tk.NewLabel(root, tk.Opts{ID: "msg", Text: "Type a name."})
name := tk.NewEntry(root, tk.Opts{ID: "name", Width: 24})
greet := tk.NewButton(root, tk.Opts{ID: "greet", Text: "Greet", Command: func() {
	msg.SetText("Hello, " + name.Get() + ", from Go!")
}})
pad := tk.Pack{PadX: 16, PadY: 8}
msg.Pack(pad)
name.Pack(pad)
greet.Pack(pad)
```

JavaScript ([docs/api-js.md](docs/api-js.md)):

```js
const root = tk.root.setTitle("Hello from JavaScript");
const msg = new tk.Label(root, { id: "msg", text: "Type a name." });
const name = new tk.Entry(root, { id: "name", width: 24 });
const greet = new tk.Button(root, {
    id: "greet",
    text: "Greet",
    command: () => msg.configure({ text: `Hello, ${name.value}, from JavaScript!` }),
});
for (const w of [msg, name, greet]) w.pack({ padx: 16, pady: 8 });
```

The `id` is a name for the check scripts. The app has no path name of a widget.

## The claim and its limits

The claim: an app with all its logic in a language that compiles to WebAssembly runs as a native ztk window through typed wasm imports, with one host for each language and no Tcl code in the app or in its binding.

The limits:

- The host implements the imports in Tcl. Each import is a call of a Tcl proc.
- The interface has the 12 classic widget classes and the functions of the apps. tk.wit lists the parts that it does not have: images, menus, the ttk widgets, text tags, canvas tags, dialogs, the clipboard, and more. The function `call` reaches these with a list of words.
- The checks ran headless (`ztk --headless`) on x86-64 Linux, where the engine uses its JIT. No check ran a window on a display, and no check ran on a second platform.
- The gallery app, which uses the functions that the three apps do not use, is only in Rust. The Go and JavaScript wrappers of those functions come from the same generator, and they had no run.
- The function `log` has no check. The rule for an event that fires while the module runs (rule 2 of docs/abi.md) has one check, in the gallery app: a timer that fires in `update`.
- The JavaScript apps are the scripts plus the QuickJS engine in one module of 0.9 MB. The module is not in the repository: `make js` builds it.
- [NOTES.md](NOTES.md) has the gaps of ztk and `ztcl::wasm` that this work found.

## Run a demo

Install ztk:

```sh
brew install beetlebugorg/tap/ztk
```

Run an app from the top folder of the repository:

```sh
ztk host/run.tcl dist/rust-hello.wasm
ztk host/run.tcl dist/rust-sheet.wasm
ztk host/run.tcl dist/rust-vector.wasm
ztk host/run.tcl dist/rust-gallery.wasm
ztk host/run.tcl dist/go-sheet.wasm
make js && ztk host/run.tcl dist/js-sheet.wasm
```

The Rust and Go modules are in `dist/`. Build them again with `make rust` (cargo and the target `wasm32-unknown-unknown`) and `make go` (TinyGo). `make js` needs zig for `zig cc`, and gets the source of QuickJS (quickjs-ng v0.10.1, MIT license) on its first run.

Run the checks with `ZTK=path/to/ztk tests/run.sh`.

## The apps

| App | What it has |
|---|---|
| hello | A label, an entry, and a button that writes a greeting with the text of the entry. |
| sheet | A grid of 8 columns and 12 rows on a canvas, a formula bar, formulas with cell names, `+ - * /`, parentheses, and `SUM(A1:B3)`, a full recalculation after each edit, the errors `#ERR`, `#REF`, `#VALUE`, `#DIV/0`, and `#CYCLE`, a click to select a cell, and Return, Up, Down, Tab, and Escape. |
| vector | A canvas with tools for rectangles, ellipses, and lines, a select tool with a hit test in the app, a drag to move a shape, a delete button and the Delete key, and 5 fill colors. |
| escape | The check of `call`: a text such as `a {b} $c [d]` goes to a Tk command as one word and comes back with no change. |
| gallery (Rust) | A checkbutton, radiobuttons, a scale, a listbox with a scrollbar, a text widget, variables, a font, a timer, grid and place, a second window, and a canvas item with a binding. |

ztk has larger Tcl versions of the sheet and vector apps (`examples/spreadsheet.tcl`, `examples/vector.tcl`). These versions have a part of their features: no scroll, undo, copy, resize handles, or export.

| Language | Toolchain and target | hello | sheet | vector | escape | gallery |
|---|---|---|---|---|---|---|
| Rust | rustc 1.95.0, `wasm32-unknown-unknown`, std, no WASI | works, 3 checks | works, 21 checks | works, 24 checks | works, 4 checks | works, 26 checks |
| Go | TinyGo 0.44.0, `-target=wasm-unknown -gc=conservative`, no WASI | works, 3 checks | works, 21 checks | works, 24 checks | works, 4 checks | not written |
| JavaScript | QuickJS (quickjs-ng v0.10.1) built with `zig cc -target wasm32-wasi` (zig 0.17.0) | works, 3 checks | works, 21 checks | works, 24 checks | works, 4 checks | not written |

`tests/run.sh` gave 182 `ok` lines and no `FAIL` line, with a build of ztk from source and with the released binary of ztk 1.0.0-beta.3 for x86-64 Linux. One check script for each app runs for each language. A check script clicks, drags, and types with `ztk::inject`, and reads the widgets with `cget`, `itemcget`, `coords`, and `find`. The images of the sheet app and of the vector app at the end of the checks are the same files, byte for byte, for the three languages (`cmp shots/rust-sheet.png shots/go-sheet.png`).

The JavaScript module imports functions of WASI for its C library, and needs no capability of ztcl.

## Sizes, start times, and calls

`tests/start.sh` measured these numbers with the released binary of ztk 1.0.0-beta.3 on an x86-64 Linux machine with 8 CPU threads. The time is the wall time of one headless run that loads the module, calls `app_init`, draws one frame, and exits: the median of 9 runs. The same run with no module is 4 ms. A second run of the script changed a time by up to 5 ms. The calls are the calls of the imports in that run.

| Module | Bytes | Start, ms | Calls at the start |
|---|---|---|---|
| rust-hello.wasm | 18,192 | 7 | 15 |
| rust-sheet.wasm | 70,108 | 16 | 406 |
| rust-vector.wasm | 22,866 | 10 | 93 |
| rust-escape.wasm | 16,835 | 7 | 14 |
| rust-gallery.wasm | 50,843 | 13 | 112 |
| go-hello.wasm | 7,432 | 6 | 15 |
| go-sheet.wasm | 75,277 | 15 | 406 |
| go-vector.wasm | 15,291 | 9 | 93 |
| go-escape.wasm | 8,586 | 6 | 14 |
| js-hello.wasm | 916,802 | 47 | 15 |
| js-sheet.wasm | 925,986 | 66 | 406 |
| js-vector.wasm | 921,826 | 52 | 93 |
| js-escape.wasm | 916,986 | 47 | 14 |

The first version of this repository sent Tcl scripts as text, with one script for a full redraw. The typed interface makes more calls, and each call does less. `tests/calls.tcl` counts the calls of one user action. The numbers of the text version are from the commit `d50c5c7`, with the same counter in its two imports and the same binary.

| Measure | Text version | Typed interface |
|---|---|---|
| Calls at the start of the sheet app (Rust) | 20 | 406 |
| Calls for one edit of a cell of the sheet app | 9 | 28 |
| Calls for one pointer motion of a drag in the vector app | 5 | 7 |
| Start of rust-sheet.wasm, ms | 14 | 16 |
| Start of go-sheet.wasm, ms | 14 | 15 |
| rust-sheet.wasm, bytes | 76,402 | 70,108 |
| go-vector.wasm, bytes | 39,608 | 15,291 |

## Screenshots

The check scripts made these images at the end of each run.

| | hello | sheet | vector |
|---|---|---|---|
| Rust | ![](shots/rust-hello.png) | ![](shots/rust-sheet.png) | ![](shots/rust-vector.png) |
| Go | ![](shots/go-hello.png) | ![](shots/go-sheet.png) | ![](shots/go-vector.png) |
| JavaScript | ![](shots/js-hello.png) | ![](shots/js-sheet.png) | ![](shots/js-vector.png) |

The gallery app in Rust:

![](shots/rust-gallery.png)

## The files

| Path | What it has |
|---|---|
| `tk.wit` | The interface. |
| `tools/gen.py` | The generator of the files that follow from tk.wit. |
| `host/run.tcl`, `host/tk.tcl`, `host/glue.tcl` | The host: the loader and the events, the functions over Tk, and the generated glue. |
| `docs/abi.md` | The core signatures and the rules. |
| `docs/api-rust.md`, `docs/api-go.md`, `docs/api-js.md` | The binding of each language. |
| `rust/tk`, `go/tk`, `js/tk.js` | The bindings. |
| `rust/*`, `go/*`, `js/*.js` | The apps. |
| `js/host.c`, `js/raw.c`, `js/build.sh` | The QuickJS module: the C code and the build. |
| `tests/` | The check scripts, `run.sh`, `start.sh`, and `calls.tcl`. |
| `dist/` | The built Rust and Go modules. |

## License

MIT. See [LICENSE](LICENSE). QuickJS has its own MIT license, and its source is not in this repository.
