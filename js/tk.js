// The binding of the wasm interface `tk` (tk.wit) for JavaScript. Each
// class is a handle of the host, and each method calls functions of the
// object __tk: raw.c has one function for each import, and tools/gen.py
// writes it. This file adds the table of the callbacks: a function gets a
// number, and the host runs it through __dispatch.
//
// A constructor gets the parent and an options object. The name of an
// enum case is a string, such as "w" for an anchor. A color is a string
// "#rrggbb", and "" is the empty color of Tk.
const tk = (() => {
    const callbacks = [];

    // Puts a callback in the table. Gives its number.
    const register = (f, once = false) => callbacks.push({ f, once }) - 1;

    // The event of the callback that runs. Each property reads one field
    // from the host.
    const event = {
        get x() { return __tk.event_x(); },
        get y() { return __tk.event_y(); },
        get rootX() { return __tk.event_root_x(); },
        get rootY() { return __tk.event_root_y(); },
        get button() { return __tk.event_button(); },
        get delta() { return __tk.event_delta(); },
        // The keysym of a key event, such as Return.
        get key() { return __tk.event_key(); },
    };

    // host.c calls this function for each callback.
    globalThis.__dispatch = (id) => {
        const c = callbacks[id];
        if (!c) return;
        if (c.once) callbacks[id] = null;
        c.f(event);
    };

    // The number 0xRRGGBBAA of a color string.
    const color = (s) => (s === "" ? 0 : ((parseInt(s.slice(1), 16) << 8) | 0xff) >>> 0);

    // The number of an enum case, from its name or its number.
    const enumCase = (type, v) => (typeof v === "number" ? v : type[v.replace("-", "_")]);

    // The kind of each option: how its value goes to the host.
    const enums = { anchor: Anchor, state: State, justify: Justify, relief: Relief, orient: Orient };
    const kinds = {
        text: "str", value: "str", show: "str",
        width: "int", height: "int", borderwidth: "int", highlightthickness: "int", padx: "int",
        pady: "int", wraplength: "int", length: "int", dash: "int",
        from: "f64", to: "f64", resolution: "f64",
        background: "color", foreground: "color", fill: "color", outline: "color",
    };

    // Sets one option with the setters of a widget or of an item.
    function setOption(set, name, v) {
        if (name in enums) set.int(Opt[name], enumCase(enums[name], v));
        else if (kinds[name] === "str") set.str(Opt[name], String(v));
        else if (kinds[name] === "int") set.int(Opt[name], v);
        else if (kinds[name] === "f64") set.f64(Opt[name], v);
        else if (kinds[name] === "color") set.color(Opt[name], color(v));
        else throw new Error(`tk: no option ${name}`);
    }

    class Widget {
        constructor(handle, options) {
            this.handle = handle;
            if (options) this.configure(options);
        }

        // Sets options. `id` is a name for check scripts and tools.
        // `command` is a function for a button, a checkbutton, a
        // radiobutton, or a scale.
        configure(options) {
            const h = this.handle;
            const set = {
                str: (o, v) => __tk.set_str(h, o, v), int: (o, v) => __tk.set_int(h, o, v),
                f64: (o, v) => __tk.set_f64(h, o, v), color: (o, v) => __tk.set_color(h, o, v),
            };
            for (const [name, v] of Object.entries(options)) {
                if (name === "id") __tk.set_id(h, v);
                else if (name === "command") __tk.on_command(h, register(() => v()));
                else if (name === "font") __tk.set_font(h, v.handle);
                else if (name === "textvariable" || name === "variable") __tk.set_var(h, Opt[name], v.handle);
                else setOption(set, name, v);
            }
            return this;
        }

        // The value of an option: a string, a number, or the name of an
        // enum case.
        get(name) {
            if (name in enums) return Object.keys(enums[name])[__tk.get_int(this.handle, Opt[name])];
            if (kinds[name] === "int") return __tk.get_int(this.handle, Opt[name]);
            if (kinds[name] === "f64") return __tk.get_f64(this.handle, Opt[name]);
            return __tk.get_str(this.handle, Opt[name]);
        }

        pack({ side = "top", fill = "none", expand = false, padx = 0, pady = 0 } = {}) {
            __tk.pack(this.handle, Side[side], Fill[fill], expand, padx, pady);
            return this;
        }

        // `sticky` is a string of the letters n, e, s, and w.
        grid({ row = 0, column = 0, rowspan = 1, columnspan = 1, sticky = "", padx = 0, pady = 0 } = {}) {
            const bits = [...sticky].reduce((b, letter) => b | Sticky[letter], 0);
            __tk.grid(this.handle, row, column, rowspan, columnspan, bits, padx, pady);
            return this;
        }

        // A width or a height of 0 keeps the natural size.
        place({ x = 0, y = 0, width = 0, height = 0 } = {}) {
            __tk.place(this.handle, x, y, width, height);
            return this;
        }

        // Gives a column or a row of the grid of this widget a weight.
        gridColumn(index, weight) { __tk.grid_columnconfigure(this.handle, index, weight); return this; }
        gridRow(index, weight) { __tk.grid_rowconfigure(this.handle, index, weight); return this; }

        // Runs a function for an event: the name of a case of EventKind,
        // such as "button_press".
        bind(kind, f) { __tk.bind(this.handle, enumCase(EventKind, kind), register(f)); return this; }
        // Runs a function for a key, by its keysym such as "Return".
        bindKey(key, f) { __tk.bind_key(this.handle, key, register(f), false); return this; }
        // Runs a function for a key. No later binding of the key runs.
        bindKeyOnly(key, f) { __tk.bind_key(this.handle, key, register(f), true); return this; }
        // Runs a function for a Tk event pattern, such as "<Control-z>".
        bindSequence(sequence, f) { __tk.bind_sequence(this.handle, sequence, register(f), false); return this; }

        focus() { __tk.focus(this.handle); }
        // Destroys the widget and each widget in it.
        destroy() { __tk.destroy(this.handle); }
        // Sets the title and the size of the window of a toplevel.
        setTitle(title) { __tk.window_title(this.handle, title); return this; }
        setGeometry(width, height) { __tk.window_geometry(this.handle, width, height); return this; }
    }

    // A class for a widget class of Tk.
    const widgetClass = (create, Base = Widget) => class extends Base {
        constructor(parent, options) { super(create(parent.handle), options); }
    };

    // An index of -1 is the end.
    class EntryMethods extends Widget {
        get value() { return __tk.entry_get(this.handle); }
        set value(v) { __tk.entry_set(this.handle, v); }
        insert(index, v) { __tk.entry_insert(this.handle, index, v); }
        delete(first, last) { __tk.entry_delete(this.handle, first, last); }
        select(first, last) { __tk.entry_select(this.handle, first, last); }
        cursor(index) { __tk.entry_cursor(this.handle, index); }
    }

    // An index of -1 is the end.
    class ListboxMethods extends Widget {
        insert(index, v) { __tk.listbox_insert(this.handle, index, v); }
        delete(first, last) { __tk.listbox_delete(this.handle, first, last); }
        // The first selected index, or -1.
        get selection() { return __tk.listbox_selection(this.handle); }
        get size() { return __tk.listbox_size(this.handle); }
    }

    class TextMethods extends Widget {
        // Adds text at the end.
        insert(v) { __tk.text_insert(this.handle, v); }
        get value() { return __tk.text_get(this.handle); }
        // Deletes all the text.
        clear() { __tk.text_delete(this.handle); }
    }

    class ScaleMethods extends Widget {
        get value() { return __tk.scale_get(this.handle); }
        set value(v) { __tk.scale_set(this.handle, v); }
    }

    class ScrollbarMethods extends Widget {
        // Connects the scrollbar and the view of a widget.
        attach(target, vertical = true) { __tk.scrollbar_attach(this.handle, target.handle, vertical); return this; }
    }

    // An item of a canvas.
    class Item {
        constructor(canvas, item, options) {
            this.canvas = canvas;
            this.item = item;
            if (options) this.configure(options);
        }

        // Sets options. `id` is a name for check scripts and tools.
        configure(options) {
            const c = this.canvas, i = this.item;
            const set = {
                str: (o, v) => __tk.item_set_str(c, i, o, v), int: (o, v) => __tk.item_set_int(c, i, o, v),
                f64: (o, v) => __tk.item_set_f64(c, i, o, v), color: (o, v) => __tk.item_set_color(c, i, o, v),
            };
            for (const [name, v] of Object.entries(options)) {
                if (name === "id") __tk.item_set_id(c, i, v);
                else if (name === "width") set.f64(Opt.width, v);
                else setOption(set, name, v);
            }
            return this;
        }

        get(name) { return __tk.item_get_str(this.canvas, this.item, Opt[name]); }
        get coords() { return __tk.item_coords_get(this.canvas, this.item); }
        setCoords(...points) { __tk.item_coords_set(this.canvas, this.item, points); return this; }
        move(dx, dy) { __tk.item_move(this.canvas, this.item, dx, dy); return this; }
        delete() { __tk.item_delete(this.canvas, this.item); }
        raise() { __tk.item_raise(this.canvas, this.item); return this; }
        lower() { __tk.item_lower(this.canvas, this.item); return this; }
        // Runs a function for an event on the item.
        bind(kind, f) { __tk.item_bind(this.canvas, this.item, enumCase(EventKind, kind), register(f)); return this; }
    }

    class CanvasMethods extends Widget {
        createRect(x1, y1, x2, y2, options) { return new Item(this.handle, __tk.canvas_rect(this.handle, x1, y1, x2, y2), options); }
        createOval(x1, y1, x2, y2, options) { return new Item(this.handle, __tk.canvas_oval(this.handle, x1, y1, x2, y2), options); }
        // A line through the points x1 y1 x2 y2 and more.
        createLine(points, options) { return new Item(this.handle, __tk.canvas_line(this.handle, points), options); }
        createText(x, y, text, options) { return new Item(this.handle, __tk.canvas_text(this.handle, x, y, text), options); }
        // The top item that is nearest to a point, or null.
        findClosest(x, y) {
            const i = __tk.canvas_find_closest(this.handle, x, y);
            return i === 0 ? null : new Item(this.handle, i);
        }
    }

    // A Tcl variable of the host, for the options textvariable and
    // variable.
    class Var {
        constructor(value = "") {
            this.handle = __tk.variable_new();
            if (value !== "") this.value = value;
        }
        get value() { return __tk.variable_get(this.handle); }
        set value(v) { __tk.variable_set(this.handle, String(v)); }
        free() { __tk.variable_free(this.handle); }
    }

    // A font of the host.
    class Font {
        constructor(family, size, bold = false) { this.handle = __tk.font_new(family, size, bold); }
        free() { __tk.font_free(this.handle); }
    }

    return {
        // The main window.
        root: new Widget(__tk.root()),
        Widget, Item, Var, Font,
        Frame: widgetClass(__tk.frame),
        Label: widgetClass(__tk.label),
        Button: widgetClass(__tk.button),
        Entry: widgetClass(__tk.entry, EntryMethods),
        Checkbutton: widgetClass(__tk.checkbutton),
        Radiobutton: widgetClass(__tk.radiobutton),
        Scale: widgetClass(__tk.scale, ScaleMethods),
        Listbox: widgetClass(__tk.listbox, ListboxMethods),
        Text: widgetClass(__tk.text, TextMethods),
        Canvas: widgetClass(__tk.canvas, CanvasMethods),
        Toplevel: widgetClass(__tk.toplevel),
        Scrollbar: widgetClass(__tk.scrollbar, ScrollbarMethods),

        // Runs a function one time after a count of milliseconds. Gives a
        // timer with the method cancel.
        after(ms, f) {
            const t = __tk.after(ms, register(() => f(), true));
            return { cancel: () => __tk.after_cancel(t) };
        },
        // Handles the pending events and draws.
        update() { __tk.update(); },
        // Writes a line to the standard error of the host.
        log(message) { __tk.log(String(message)); },
        // Runs a Tk command from an array of words, for a command that the
        // interface does not have. No word goes through the Tcl parser.
        call(words) { return __tk.call(words.map(String)); },
    };
})();
globalThis.tk = tk;
