// Package tk is the binding of the ABI of docs/abi.md for Go. An app
// calls Eval with a Tk command and On with a function. The package has
// the pointers, the result buffer, and the table of the callbacks.
package tk

import (
	"strconv"
	"strings"
	"unsafe"
)

//go:wasmimport env tk_eval
func tkEval(ptr unsafe.Pointer, n uint32) int32

//go:wasmimport env tk_result
func tkResult(ptr unsafe.Pointer, cap uint32) int32

//go:wasmimport env tk_log
func tkLog(ptr unsafe.Pointer, n uint32)

var callbacks []func(args []string)

// result reads the text that the host keeps: n bytes.
func result(n int) string {
	if n == 0 {
		return ""
	}
	buf := make([]byte, n)
	got := tkResult(unsafe.Pointer(&buf[0]), uint32(n))
	return string(buf[:got])
}

// TryEval runs a Tcl command. It gives the result and true, or the error
// message and false.
func TryEval(cmd string) (string, bool) {
	if cmd == "" {
		return "", true
	}
	n := tkEval(unsafe.Pointer(unsafe.StringData(cmd)), uint32(len(cmd)))
	if n < 0 {
		return result(int(-(n + 1))), false
	}
	return result(int(n)), true
}

// Eval runs a Tcl command and gives the result. It logs an error and
// gives an empty string for it.
func Eval(cmd string) string {
	r, ok := TryEval(cmd)
	if !ok {
		Log("error: " + r + "\n  in: " + cmd)
		return ""
	}
	return r
}

// Log writes a line to the standard error of the host.
func Log(text string) {
	if text != "" {
		tkLog(unsafe.Pointer(unsafe.StringData(text)), uint32(len(text)))
	}
}

// On registers a callback. It gives the Tcl command that calls it, for a
// -command option or a bind script. Words after the command, such as
// %x %y, are the arguments of the callback.
func On(f func(args []string)) string {
	callbacks = append(callbacks, f)
	return "wasm_event " + strconv.Itoa(len(callbacks)-1)
}

// Quote quotes a text as one word of a Tcl command.
func Quote(text string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, ch := range text {
		switch ch {
		case '"', '\\', '$', '[', ']', '{', '}':
			b.WriteByte('\\')
			b.WriteRune(ch)
		case '\n':
			b.WriteString("\\n")
		default:
			b.WriteRune(ch)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// appEvent is the export app_event. The host calls it for each Tk
// callback.
//
//go:wasmexport app_event
func appEvent(id int32, n int32) {
	var args []string
	if text := result(int(n)); text != "" {
		args = strings.Split(text, "\x1f")
	}
	if int(id) < len(callbacks) {
		callbacks[id](args)
	}
}
