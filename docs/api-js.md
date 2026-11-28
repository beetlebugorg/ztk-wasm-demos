# The JavaScript binding

A JavaScript app runs in QuickJS, compiled to WebAssembly with the app in the same module. `js/raw.c` gives the script the object `__tk` with one function for each import of the wasm interface [tk.wit](../tk.wit), and `js/raw.js` has the enums. `tools/gen.py` writes the two files. `js/tk.js` (276 lines, written by hand) gives each handle a class. It builds no Tcl text.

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

The script of the app runs one time, at `app_init`. The global object `tk` has the binding.

## The classes

| Class | What it is |
|---|---|
| `tk.Widget` | A widget of each class. `tk.root` is the main window. |
| `tk.Frame`, `tk.Label`, `tk.Button`, `tk.Entry`, `tk.Checkbutton`, `tk.Radiobutton`, `tk.Scale`, `tk.Listbox`, `tk.Text`, `tk.Canvas`, `tk.Toplevel`, `tk.Scrollbar` | One class for each Tk class. `new tk.Type(parent, {options})` makes the widget. |
| `tk.Item` | An item of a canvas. |
| `tk.Var`, `tk.Font` | A variable and a font of the host. |

A color is a string `"#rrggbb"`, and `""` is the empty color. The name of an enum case is a string: `"w"` for an anchor, `"hidden"` for a state, `"left"` for a side. The binding converts each one to its number.

## The methods

- **Options.** The options object has `id`, `text`, `width`, `height`, `background`, `foreground`, `anchor`, `state`, `justify`, `relief`, `borderwidth`, `highlightthickness`, `font`, `textvariable`, `variable`, `value`, `from`, `to`, `orient`, and `command`. `configure({...})` sets options later, and `get("width")` reads one.
- **Geometry.** `pack({side, fill, expand, padx, pady})`, `grid({row, column, rowspan, columnspan, sticky, padx, pady})`, `place({x, y, width, height})`, `gridColumn(index, weight)`, `gridRow(index, weight)`.
- **Callbacks.** `command` for a button, a checkbutton, a radiobutton, and a scale. `bind("button_press", (e) => ...)`, `bindKey("Return", f)`, `bindKeyOnly` (no later binding of the key runs), and `bindSequence("<Control-z>", f)`. The event has the properties `x`, `y`, `rootX`, `rootY`, `button`, `delta`, and `key`. `tk.after(ms, f)` gives a timer with `cancel()`.
- **Widgets.** `Entry`: the property `value`, `insert`, `delete`, `select`, `cursor`. `Listbox`: `insert`, `delete`, the properties `selection` and `size`. `Text`: `insert`, the property `value`, `clear`. `Scale`: the property `value`. `Scrollbar`: `attach`.
- **Canvas.** `createRect`, `createOval`, `createLine`, `createText`, each with an options object, and `findClosest`. `Item`: `configure`, `get`, the property `coords`, `setCoords`, `move`, `raise`, `lower`, `delete`, `bind`.
- **Windows.** `setTitle`, `setGeometry`, `focus`, `destroy`, and `tk.update()`.
- **The rest.** `tk.call(["wm", "attributes", ".", "-topmost", "1"])` runs a Tk command that the interface does not have. Each word is one argument, with no quoting. `tk.log` writes a line to the standard error.

## Build

```sh
make js
```

`js/build.sh` needs zig for `zig cc -target wasm32-wasi`. Its first run gets the source of QuickJS (quickjs-ng v0.10.1). The build makes one module for each app: the engine, `raw.c`, `raw.js`, `tk.js`, and the script. The checks ran only the apps hello, sheet, vector, and escape in JavaScript: the gallery app, which uses the other functions, is in Rust.
