// The check of tk.Call, the function for a Tk command that the interface
// does not have. The button stores the text of the entry in a Tcl
// variable with the command `set`, reads the variable with a second
// `set`, and shows the result. The text goes as one word, with no
// quoting.
package main

import "ztkdemo/tk"

//go:wasmexport app_init
func appInit() {
	root := tk.Root()
	root.SetTitle("Escape")
	out := tk.NewLabel(root, tk.Opts{ID: "out"})
	in := tk.NewEntry(root, tk.Opts{ID: "in", Width: 24})
	copy := tk.NewButton(root, tk.Opts{ID: "copy", Text: "Copy", Command: func() {
		tk.Call("set", "::escape_value", in.Get())
		out.SetText(tk.Call("set", "::escape_value"))
	}})
	pad := tk.Pack{PadX: 16, PadY: 8}
	out.Pack(pad)
	in.Pack(pad)
	copy.Pack(pad)
}

func main() {}
