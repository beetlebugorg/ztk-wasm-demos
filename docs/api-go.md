# The Go binding

The package `go/tk` wraps the wasm interface [tk.wit](../tk.wit). `raw.go` has the imports, the enums, and one function `rawNAME` for each import. `tools/gen.py` writes it. `tk.go` (428 lines, written by hand) gives each handle a type and each function a method. It builds no Tcl text.

```go
package main

import "ztkdemo/tk"

//go:wasmexport app_init
func appInit() {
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
}

func main() {}
```

The package exports `app_event`, which runs the callbacks.

## The types

| Type | What it is |
|---|---|
| `Widget` | A widget of each class. `tk.Root()` gives the main window. |
| `Frame`, `Label`, `Button`, `Entry`, `Checkbutton`, `Radiobutton`, `Scale`, `Listbox`, `Text`, `Canvas`, `Toplevel`, `Scrollbar` | One type for each class, with the methods of `Widget`. `tk.NewType(parent, tk.Opts{...})` makes the widget. |
| `Item` | An item of a canvas. |
| `Var`, `Font`, `Timer` | A variable, a font, and a timer of the host. |
| `Event` | The event of the callback that runs: `X()`, `Y()`, `RootX()`, `RootY()`, `Button()`, `Delta()`, `Key()`. |
| `Color` | `tk.RGB(0x60a5fa)`, or `tk.NoColor` for the empty color. |
| `Opts`, `ItemOpts`, `Pack`, `Grid`, `Place` | Option structs. A field with the zero value sets no option. |
| `Opt`, `Anchor`, `State`, `Justify`, `Relief`, `Orient`, `Side`, `Fill`, `EventKind` | The enums of tk.wit. A case has the name of its type first: `tk.AnchorW`, `tk.SideLeft`. |

## The methods

- **Options.** `Opts` has `ID`, `Text`, `Width`, `Height`, `Background`, `Foreground`, `Anchor`, `State`, `Justify`, `Relief`, `Font`, `TextVariable`, `Variable`, `Value`, and `Command`. `Configure(tk.Opts{...})` sets options later. `SetText`, `SetBackground`, and `SetState` set one option. `SetStr`, `SetInt`, `SetF64`, `SetBool`, and `SetColor` set an option by its `Opt` case, also to a zero value: `canvas.SetInt(tk.OptHighlightthickness, 0)`. `GetStr`, `GetInt`, `GetF64`, and `GetBool` read one.
- **Geometry.** `Pack(tk.Pack{...})`, `Grid(tk.Grid{...})`, `Place(tk.Place{...})`, `GridColumn(index, weight)`, `GridRow(index, weight)`.
- **Callbacks.** `Opts.Command` for a button, a checkbutton, a radiobutton, and a scale. `Bind(tk.EventKindButtonPress, func(e tk.Event) {...})`, `BindKey("Return", f)`, `BindKeyOnly` (no later binding of the key runs), and `BindSequence("<Control-z>", f)`. `tk.After(ms, func() {...})` gives a `Timer` with `Cancel`.
- **Widgets.** `Entry`: `Get`, `Set`, `Insert`, `Delete`, `Select`, `Cursor`. `Listbox`: `Insert`, `Delete`, `Selection`, `Size`. `Text`: `Insert`, `Get`, `Clear`. `Scale`: `SetRange`, `SetOrient`, `Get`, `Set`. `Scrollbar`: `Attach`.
- **Canvas.** `CreateRect`, `CreateOval`, `CreateLine`, `CreateText`, each with optional `tk.ItemOpts{...}`, and `FindClosest`. `Item`: `Configure`, `SetFill`, `SetText`, `SetAnchor`, `SetState`, `Coords`, `SetCoords`, `Move`, `Raise`, `Lower`, `Delete`, `Bind`.
- **Windows.** `SetTitle`, `SetGeometry`, `Focus`, `Destroy`, and `tk.Update()`.
- **The rest.** `tk.Call("wm", "attributes", ".", "-topmost", "1")` runs a Tk command that the interface does not have. Each word is one argument, with no quoting. `tk.Log` writes a line to the standard error.

## Build

```sh
make go
```

The build uses TinyGo with `-target=wasm-unknown -gc=conservative`. The module has no WASI import. The host calls its export `_initialize` before `app_init`. The checks ran only the apps hello, sheet, vector, and escape in Go: the gallery app, which uses the other functions, is in Rust.
