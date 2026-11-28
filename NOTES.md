# Notes on ztk and ztcl::wasm

These are the gaps that the work on the demos found. Each one has the command, the result, and the expected result. The runtimes were a build of ztk from source and the released binary, both `ztk 1.0.0-beta.3` with `ztcl::wasm`.

No bug of the wasm engine showed. Each module of the three toolchains ran with the same results as in Node.js, where the comparison was made (the TinyGo modules and the QuickJS module).

## 1. `ztk --screenshot` writes no file when the script calls `exit`

```sh
printf 'label .l -text hi\npack .l\nupdate\nexit\n' > s1.tcl
ztk --headless --screenshot s1.png s1.tcl; ls s1.png
```

Result: the exit status is 0, no `s1.png` exists, and ztk prints no message. With no `exit` in the script and `--time 100` or `--exit-after-frames 2`, the file exists.

Expected: the help text says "write the last frame at the exit", so a file for an exit from the script too, or a message.

The check scripts use `ztk::snapshot .` and write the PNG bytes themselves.

The released binary of ztk 1.0.0-beta.3 gives the same result.

## 2. A motion of `ztk::inject` after a press has no button state

```tcl
canvas .c -width 200 -height 200
pack .c
bind .c <B1-Motion> {puts "b1motion %x %y"}
update
ztk::inject . motion 50 50
ztk::inject . press 1 50 50
ztk::inject . motion 80 80
ztk::inject . release 1 80 80
update
exit
```

Result: no line. With `ztk::inject . motion 80 80 -state 256`, the script prints `b1motion 80 80`.

Expected: the source comment of `ztk::inject` says that the event goes through the dispatcher "as for a real event". A real backend gives a motion the state of the pressed button. The option `-state` is in that comment, and `docs/agents.md` and the skill `ztk-app` do not show it for a drag. Either the dispatcher adds the button state, or the docs show `-state 256` for a drag.

The released binary of ztk 1.0.0-beta.3 gives the same result.

## 3. A trap gives no location

A module that reaches `unreachable` gives the error `wasm trap: unreachable` with no function index and no call stack. Two causes in this work gave the same text: a TinyGo module with `_initialize` not called, and an `abort()` of the C library. Node.js prints `wasm-function[55]:0x605e` for each frame. The index of the function that trapped in the error code (`ZTCL WASM TRAP ...`) is enough to find the cause with a disassembler.

## 4. `_initialize` runs only for a module with a WASI import

The engine runs `_initialize` after the instantiation when the module imports from `wasi_snapshot_preview1`. A TinyGo module for `-target=wasm-unknown` has no WASI import and exports `_initialize`, which starts the Go runtime. Without that call, the first export traps with `unreachable`. `host/run.tcl` calls `_initialize` for such a module. This is a choice of the engine and not a defect. The doc of `ztcl::wasm` does not say that the script must make the call for a module with no WASI import.

## 5. QuickJS stops when the clock is off

With no capability `clock`, `clock_time_get` gives `ENOTCAPABLE`, as the doc says. QuickJS calls `abort()` when the monotonic clock fails (`js__hrtime_ns` in `cutils.c`), so `JS_NewRuntime` traps. The build of `js/` compiles `cutils.c` with a counter in the place of `clock_gettime` (`demo_clock_gettime` in `js/host.c`), and the module then needs no capability. `Date.now()` uses `gettimeofday` and has no real time without the capability `clock`: this was not measured.

This is a property of QuickJS with the sandbox and not a defect of the engine. An option of `-wasi` for a fake clock that counts (deterministic) can remove the need for the change.

## 6. `scale set` does not run the command of the scale

```tcl
scale .s -from 0 -to 10 -command {puts cmd}
pack .s
update
.s set 7
update
after 50 {set d 1}; vwait d
puts [.s get]
exit
```

Result: the script prints `7` and no `cmd` line, with the build from source and with the released binary of ztk 1.0.0-beta.3. A click in the trough runs the command.

Expected: the manual page of the Tk scale says that the command runs when the value changes through a widget command. A comparison with wish was not made, because this work had no display. The gallery check sets the scale with a click for this reason.
