//! The hello app: a label, an entry, and a button. The button writes a
//! greeting with the text of the entry into the label.

pub use tk::app_event;
use tk::{Button, Entry, Label, Pack};

#[no_mangle]
pub extern "C" fn app_init() {
    let root = tk::root().title("Hello from Rust");
    let msg = Label::new(root).text("Type a name.").id("msg");
    let name = Entry::new(root).width(24).id("name");
    let greet = Button::new(root).text("Greet").id("greet").on_click(move || {
        msg.text(&format!("Hello, {}, from Rust!", name.get()));
    });
    let pad = Pack { padx: 16, pady: 8, ..Pack::default() };
    msg.pack(pad);
    name.pack(pad);
    greet.pack(pad);
}
