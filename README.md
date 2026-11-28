# ztk-wasm-demos

This repository shows GUI apps written in Rust, Go, and JavaScript that run in [ztk](https://github.com/beetlebugorg/ztk), a Tk toolkit. Each app is a WebAssembly module. `ztcl::wasm`, the WebAssembly engine of the Tcl interpreter of ztk, runs the module. The module sends Tk commands as text to one small host script, and the host sends the Tk events to the module.

![The spreadsheet app](shots/rust-sheet.png)

## The claim and its limits

The claim: an app with all its logic in a language that compiles to WebAssembly runs as a native ztk window, with one host script of 96 lines and no Tcl code for each app.

The limits:

- The app builds its widgets with Tk command text (`button .b -text Go`). The bindings do not wrap each widget in a type of the language.
- The checks ran headless (`ztk --headless`) on x86-64 Linux, where the engine uses its JIT. No check ran a window on a display, and no check ran on a second platform.
- The runtime was a build of ztk 1.0.0-beta.3 from source. The released ztk 1.0.0-beta.3 binary for x86-64 Linux also runs each check (144 pass). No check ran the Homebrew formula itself.
- The JavaScript apps are the scripts plus the QuickJS engine in one module of 0.9 MB. The module is not in the repository: `make js` builds it.
- The ABI rule for an event that fires while the module runs (rule 2 of [docs/abi.md](docs/abi.md)) has no check: no app causes that case.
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
ztk host/run.tcl dist/go-sheet.wasm
make js && ztk host/run.tcl dist/js-sheet.wasm
```

The Rust and Go modules are in `dist/`. Build them again with `make rust` (cargo and the target `wasm32-unknown-unknown`) and `make go` (TinyGo). `make js` needs zig for `zig cc`, and gets the source of QuickJS (quickjs-ng v0.10.1, MIT license) on its first run.

Run the checks with `ZTK=path/to/ztk tests/run.sh`.

## The ABI

[docs/abi.md](docs/abi.md) has the full text.

```text
import env.tk_eval(ptr, len) -> i32    run UTF-8 Tcl text; the host keeps the result;
                                       gives its byte length, or -(length + 1) for an error
import env.tk_result(ptr, cap) -> i32  copy the kept text into the module memory
import env.tk_log(ptr, len)            write a line to the standard error
export app_init()                      build the widgets
export app_event(id, len)              run the callback id; the arguments are the kept
                                       text of len bytes, joined with the byte 0x1f
Tcl: wasm_event ID ?arg ...?           the command of each -command and bind script
The host writes only into the buffer of a tk_result call: the ABI has no alloc export.
The host never enters the module two times: a nested event waits in the event queue.
```

An app in Rust:

```rust
tk::eval("entry .name -width 24");
let greet = tk::on(|_| {
    let name = tk::eval(".name get");
    tk::eval(&format!(".msg configure -text {}", tk::quote(&format!("Hello, {name}!"))));
});
tk::eval(&format!("button .greet -text Greet -command {{{greet}}}"));
```

## The apps

| App | What it has |
|---|---|
| hello | A label, an entry, and a button that writes a greeting with the text of the entry. |
| sheet | A grid of 8 columns and 12 rows on a canvas, a formula bar, formulas with cell names, `+ - * /`, parentheses, and `SUM(A1:B3)`, a full recalculation after each edit, the errors `#ERR`, `#REF`, `#VALUE`, `#DIV/0`, and `#CYCLE`, a click to select a cell, and Return, Up, Down, Tab, and Escape. |
| vector | A canvas with tools for rectangles, ellipses, and lines, a select tool with a hit test in the app, a drag to move a shape, a delete button and the Delete key, and 5 fill colors. |

ztk has larger Tcl versions of the two apps (`examples/spreadsheet.tcl`, `examples/vector.tcl`). These versions have a part of their features: no scroll, undo, copy, resize handles, or export.

| Language | Toolchain and target | hello | sheet | vector | Source lines of the apps |
|---|---|---|---|---|---|
| Rust | rustc 1.95.0, `wasm32-unknown-unknown`, std, no WASI | works, 3 checks | works, 21 checks | works, 24 checks | 18, 369, 209 |
| Go | TinyGo 0.44.0, `-target=wasm-unknown -gc=conservative`, no WASI | works, 3 checks | works, 21 checks | works, 24 checks | 20, 420, 204 |
| JavaScript | QuickJS (quickjs-ng v0.10.1) built with `zig cc -target wasm32-wasi` (zig 0.17.0) | works, 3 checks | works, 21 checks | works, 24 checks | 11, 272, 143 |

`tests/run.sh` gave 144 `ok` lines and no `FAIL` line. One check script for each app (`tests/hello.tcl`, `tests/sheet.tcl`, `tests/vector.tcl`) runs for each language. A check script clicks, drags, and types with `ztk::inject`, and reads the widgets with `cget`, `itemcget`, `coords`, and `find`. The images of the sheet app and of the vector app at the end of the checks are the same files, byte for byte, for the three languages (`cmp shots/rust-sheet.png shots/go-sheet.png`).

The TinyGo target `wasip1` with `-buildmode=c-shared` also passed the checks of hello and sheet. The JavaScript module imports 5 functions of WASI for its C library, and needs no capability of ztcl.

## Sizes and start times

`tests/start.sh` measured these numbers on an x86-64 Linux machine with 8 CPU threads. The time is the wall time of one headless run that loads the module, calls `app_init`, draws one frame, and exits: the median of 9 runs. The same run with no module is 71 ms.

| Module | Bytes | Start, ms |
|---|---|---|
| rust-hello.wasm | 21,643 | 123 |
| rust-sheet.wasm | 76,402 | 229 |
| rust-vector.wasm | 32,034 | 157 |
| go-hello.wasm | 10,238 | 87 |
| go-sheet.wasm | 78,832 | 220 |
| go-vector.wasm | 39,608 | 103 |
| js-hello.wasm | 885,777 | 498 |
| js-sheet.wasm | 895,097 | 530 |
| js-vector.wasm | 890,753 | 624 |

## Screenshots

The check scripts made these images at the end of each run.

| | hello | sheet | vector |
|---|---|---|---|
| Rust | ![](shots/rust-hello.png) | ![](shots/rust-sheet.png) | ![](shots/rust-vector.png) |
| Go | ![](shots/go-hello.png) | ![](shots/go-sheet.png) | ![](shots/go-vector.png) |
| JavaScript | ![](shots/js-hello.png) | ![](shots/js-sheet.png) | ![](shots/js-vector.png) |

## The files

| Path | What it has |
|---|---|
| `host/run.tcl` | The host: loads a module, links the imports, calls `app_init`, and has the command `wasm_event`. |
| `docs/abi.md` | The ABI. |
| `rust/tk`, `go/tk`, `js/tk.js` | The binding of each language. |
| `rust/*`, `go/*`, `js/*.js` | The apps. |
| `js/host.c`, `js/build.sh` | The QuickJS module: the C code of the ABI and the build. |
| `tests/` | The check scripts, `run.sh`, and `start.sh`. |
| `dist/` | The built Rust and Go modules. |

## License

MIT. See [LICENSE](LICENSE). QuickJS has its own MIT license, and its source is not in this repository.
