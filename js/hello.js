// The hello app: a label, an entry, and a button. The button writes a
// greeting with the text of the entry into the label.
const root = tk.root.setTitle("Hello from JavaScript");
const msg = new tk.Label(root, { id: "msg", text: "Type a name." });
const name = new tk.Entry(root, { id: "name", width: 24 });
const greet = new tk.Button(root, {
    id: "greet",
    text: "Greet",
    command: () => msg.configure({ text: `Hello, ${name.value}, from JavaScript!` }),
});
for (const w of [msg, name, greet]) w.pack({ padx: 16, pady: 8 });
