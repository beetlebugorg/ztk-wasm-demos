// The hello app: a label, an entry, and a button. The button writes a
// greeting with the text of the entry into the label.
package main

import "ztkdemo/tk"

//go:wasmexport app_init
func appInit() {
	tk.Eval("wm title . {Hello from Go}")
	tk.Eval("label .msg -text {Type a name.}")
	tk.Eval("entry .name -width 24")
	greet := tk.On(func(args []string) {
		name := tk.Eval(".name get")
		tk.Eval(".msg configure -text " + tk.Quote("Hello, "+name+", from Go!"))
	})
	tk.Eval("button .greet -text Greet -command {" + greet + "}")
	tk.Eval("pack .msg .name .greet -padx 16 -pady 8")
}

func main() {}
