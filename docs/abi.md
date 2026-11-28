# The ABI

One host script, `host/run.tcl`, runs each module. A module is a core WebAssembly module with one linear memory. The module imports three functions from the module `env` and exports two functions. Each text is UTF-8, as a pointer and a byte length in the linear memory.

## Imports

| Import | What it does |
|---|---|
| `env.tk_eval(ptr: i32, len: i32) -> i32` | Runs the text at `ptr` as a Tcl script at the global level. The host keeps the result. The return value is the byte length of the result. For a Tcl error, the host keeps the error message and gives `-(length + 1)`. |
| `env.tk_result(ptr: i32, cap: i32) -> i32` | Copies at most `cap` bytes of the kept text to `ptr`. Gives the count of bytes that it wrote. |
| `env.tk_log(ptr: i32, len: i32)` | Writes the text at `ptr` to the standard error of the host. |

A module from a WASI toolchain (TinyGo, the C library of the JavaScript engine) also imports `wasi_snapshot_preview1`. The host then gives the WASI imports with no folder, no arguments, and no environment.

## Exports

| Export | What it does |
|---|---|
| `memory` | The linear memory. |
| `app_init()` | Builds the widgets. The host calls it one time, after the instantiation. |
| `app_event(id: i32, len: i32)` | Runs the callback `id`. The host keeps the arguments of the event as one text of `len` bytes, and the module reads it with `tk_result`. |

## Callbacks

The app gives each callback a number, and uses the Tcl command `wasm_event ID ?arg ...?` in a `-command` option or a `bind` script:

```tcl
button .b -text Go -command {wasm_event 3}
bind .c <ButtonPress-1> {wasm_event 4 %x %y}
```

`wasm_event` joins the arguments with the byte `0x1f`, keeps that text, and calls `app_event(id, len)`. The module splits the text at `0x1f`.

## Rules

1. The module reads the kept text before its next call of `tk_eval`. Each `tk_eval` and each event replaces the kept text.
2. The host does not enter the module two times. An event that fires while the module runs (for example from `update` or `invoke` in a `tk_eval`) waits in the event queue until the module returns.
3. The host writes only to the buffer of a `tk_result` call. The module owns its memory, so the ABI needs no `alloc` export.
4. One `tk_eval` can run more than one command: the text is a script. The apps send the commands of one redraw as one script.

## The bindings

Each language has a small library that hides the pointers:

| Language | Run a command | Register a callback |
|---|---|---|
| Rust (`rust/tk`) | `tk::eval("label .l -text Hi")` | `tk::on(\|args\| ...)` gives the command text |
| Go (`go/tk`) | `tk.Eval("label .l -text Hi")` | `tk.On(func(args []string) { ... })` gives the command text |
| JavaScript (`js/tk.js`) | `tk.eval("label .l -text Hi")` | `tk.on((...args) => ...)` gives the command text |
