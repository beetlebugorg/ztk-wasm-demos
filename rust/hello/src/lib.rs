//! The hello app: a label, an entry, and a button. The button writes a
//! greeting with the text of the entry into the label.

pub use tk::app_event;

#[no_mangle]
pub extern "C" fn app_init() {
    tk::eval("wm title . {Hello from Rust}");
    tk::eval("label .msg -text {Type a name.}");
    tk::eval("entry .name -width 24");
    let greet = tk::on(|_| {
        let name = tk::eval(".name get");
        let text = format!("Hello, {name}, from Rust!");
        tk::eval(&format!(".msg configure -text {}", tk::quote(&text)));
    });
    tk::eval(&format!("button .greet -text Greet -command {{{greet}}}"));
    tk::eval("pack .msg .name .greet -padx 16 -pady 8");
}
