// The check of tk.call, the function for a Tk command that the interface
// does not have. The button stores the text of the entry in a Tcl
// variable with the command `set`, reads the variable with a second
// `set`, and shows the result. The text goes as one word, with no
// quoting.
const root = tk.root.setTitle("Escape");
const out = new tk.Label(root, { id: "out" });
const input = new tk.Entry(root, { id: "in", width: 24 });
const copy = new tk.Button(root, {
    id: "copy",
    text: "Copy",
    command: () => {
        tk.call(["set", "::escape_value", input.value]);
        out.configure({ text: tk.call(["set", "::escape_value"]) });
    },
});
for (const w of [out, input, copy]) w.pack({ padx: 16, pady: 8 });
