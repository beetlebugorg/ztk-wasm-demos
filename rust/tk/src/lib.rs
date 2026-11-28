//! The binding of the ABI of docs/abi.md for Rust. An app calls `eval`
//! with a Tk command and `on` with a closure. The crate has the pointers,
//! the result buffer, and the table of the callbacks.

use std::cell::RefCell;

#[link(wasm_import_module = "env")]
extern "C" {
    fn tk_eval(ptr: *const u8, len: usize) -> i32;
    fn tk_result(ptr: *mut u8, cap: usize) -> i32;
    fn tk_log(ptr: *const u8, len: usize);
}

type Callback = Box<dyn FnMut(&[&str])>;

thread_local! {
    static CALLBACKS: RefCell<Vec<Option<Callback>>> = RefCell::new(Vec::new());
}

/// Reads the text that the host keeps: `len` bytes.
fn result(len: usize) -> String {
    let mut buf = vec![0u8; len];
    let n = unsafe { tk_result(buf.as_mut_ptr(), len) } as usize;
    buf.truncate(n);
    String::from_utf8_lossy(&buf).into_owned()
}

/// Runs a Tcl command. Gives the result, or the error message.
pub fn try_eval(cmd: &str) -> Result<String, String> {
    let n = unsafe { tk_eval(cmd.as_ptr(), cmd.len()) };
    if n < 0 {
        Err(result((-(n + 1)) as usize))
    } else {
        Ok(result(n as usize))
    }
}

/// Runs a Tcl command and gives the result. Logs an error and gives an
/// empty string for it.
pub fn eval(cmd: &str) -> String {
    match try_eval(cmd) {
        Ok(r) => r,
        Err(e) => {
            log(&format!("error: {e}\n  in: {cmd}"));
            String::new()
        }
    }
}

/// Writes a line to the standard error of the host.
pub fn log(text: &str) {
    unsafe { tk_log(text.as_ptr(), text.len()) }
}

/// Registers a callback. Gives the Tcl command that calls it, for a
/// `-command` option or a `bind` script. Words after the command, such as
/// `%x %y`, are the arguments of the callback.
pub fn on(f: impl FnMut(&[&str]) + 'static) -> String {
    CALLBACKS.with(|c| {
        let mut c = c.borrow_mut();
        c.push(Some(Box::new(f)));
        format!("wasm_event {}", c.len() - 1)
    })
}

/// Quotes a text as one word of a Tcl command.
pub fn quote(text: &str) -> String {
    let mut out = String::with_capacity(text.len() + 2);
    out.push('"');
    for ch in text.chars() {
        match ch {
            '"' | '\\' | '$' | '[' | ']' | '{' | '}' => {
                out.push('\\');
                out.push(ch);
            }
            '\n' => out.push_str("\\n"),
            _ => out.push(ch),
        }
    }
    out.push('"');
    out
}

/// The export `app_event`. The host calls it for each Tk callback.
#[no_mangle]
pub extern "C" fn app_event(id: i32, len: i32) {
    let text = result(len as usize);
    let args: Vec<&str> = if text.is_empty() { Vec::new() } else { text.split('\x1f').collect() };
    // The callback leaves the table while it runs, so it can call `on`.
    let f = CALLBACKS.with(|c| c.borrow_mut().get_mut(id as usize).and_then(|s| s.take()));
    if let Some(mut f) = f {
        f(&args);
        CALLBACKS.with(|c| c.borrow_mut()[id as usize] = Some(f));
    }
}
