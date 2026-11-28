//! The check of `tk::call`, the function for a Tk command that the
//! interface does not have. The button stores the text of the entry in a
//! Tcl variable with the command `set`, reads the variable with a second
//! `set`, and shows the result. The text goes as one word, with no
//! quoting.

pub use tk::app_event;
use tk::{Button, Entry, Label, Pack};

#[no_mangle]
pub extern "C" fn app_init() {
    let root = tk::root().title("Escape");
    let out = Label::new(root).id("out");
    let input = Entry::new(root).width(24).id("in");
    let copy = Button::new(root).text("Copy").id("copy").on_click(move || {
        tk::call(&["set", "::escape_value", &input.get()]);
        out.text(&tk::call(&["set", "::escape_value"]));
    });
    let pad = Pack { padx: 16, pady: 8, ..Pack::default() };
    out.pack(pad);
    input.pack(pad);
    copy.pack(pad);
}
