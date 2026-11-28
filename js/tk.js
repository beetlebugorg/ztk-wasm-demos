// The binding of the ABI of docs/abi.md for JavaScript. An app calls
// tk.eval with a Tk command and tk.on with a function. The C code of
// host.c gives __tk_eval and __tk_log, and calls __dispatch.
"use strict";
const tk = {
    callbacks: [],

    // Runs a Tcl command and gives the result. Throws an Error for a Tcl
    // error.
    eval(cmd) {
        return __tk_eval(cmd);
    },

    // Writes a line to the standard error of the host.
    log(text) {
        __tk_log(String(text));
    },

    // Registers a callback. Gives the Tcl command that calls it, for a
    // -command option or a bind script. Words after the command, such as
    // %x %y, are the arguments of the callback.
    on(f) {
        tk.callbacks.push(f);
        return "wasm_event " + (tk.callbacks.length - 1);
    },

    // Quotes a text as one word of a Tcl command.
    quote(text) {
        return '"' + String(text).replace(/["\\$\[\]{}]/g, "\\$&").replace(/\n/g, "\\n") + '"';
    },
};
globalThis.tk = tk;

// host.c calls this function for each Tk callback.
globalThis.__dispatch = function (id, text) {
    const f = tk.callbacks[id];
    if (f) f(...(text === "" ? [] : text.split("\x1f")));
};
