// The hello app: a label, an entry, and a button. The button writes a
// greeting with the text of the entry into the label.
tk.eval("wm title . {Hello from JavaScript}");
tk.eval("label .msg -text {Type a name.}");
tk.eval("entry .name -width 24");
const greet = tk.on(() => {
    const name = tk.eval(".name get");
    tk.eval(".msg configure -text " + tk.quote(`Hello, ${name}, from JavaScript!`));
});
tk.eval(`button .greet -text Greet -command {${greet}}`);
tk.eval("pack .msg .name .greet -padx 16 -pady 8");
