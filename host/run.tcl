# The host of the demos. It runs in ztk:
#
#   ztk host/run.tcl MODULE.wasm ?CHECK.tcl?
#
# It loads the module, links the imports of docs/abi.md, and calls
# app_init. Each Tk callback of the app calls the command `wasm_event`,
# which calls the export app_event. With a check script, the host sources
# it after app_init.
package require ztcl::wasm

namespace eval host {
    variable inst ""       ;# the instance handle
    variable result ""     ;# the result of the last tk_eval, or the event arguments
    variable depth 0       ;# the count of calls of the module that are in progress
}

# The import env.tk_eval. Runs the UTF-8 text at ptr as a Tcl command at
# the global level. Keeps the result and gives its byte length. For an
# error, it keeps the message and gives -(length + 1).
proc host::tk_eval {ptr len} {
    variable inst; variable result
    set script [ztcl::wasm memory $inst string $ptr $len]
    set code [catch {uplevel #0 $script} result]
    set n [string length [encoding convertto utf-8 $result]]
    if {$code == 1} { return [expr {-($n + 1)}] }
    return $n
}

# The import env.tk_result. Copies at most cap bytes of the kept text to
# ptr and gives the count of bytes that it wrote.
proc host::tk_result {ptr cap} {
    variable inst; variable result
    set bytes [encoding convertto utf-8 $result]
    if {[string length $bytes] > $cap} { set bytes [string range $bytes 0 [expr {$cap - 1}]] }
    if {$bytes ne ""} { ztcl::wasm memory $inst write $ptr $bytes }
    return [string length $bytes]
}

# The import env.tk_log. Writes the text at ptr to the standard error.
proc host::tk_log {ptr len} {
    variable inst
    puts stderr [ztcl::wasm memory $inst string $ptr $len]
}

# Calls an export. The depth count shows that the module is running.
proc host::call {name args} {
    variable inst; variable depth
    incr depth
    set code [catch {ztcl::wasm call $inst $name {*}$args} r opts]
    incr depth -1
    if {$code} { puts stderr "$name: $r" }
    return -options $opts $r
}

# The command of each Tk callback of the app. It keeps the arguments,
# joined with the byte 0x1f, and calls app_event with the id and the byte
# length. An event that fires while the module runs waits until the
# module returns: the module is never entered two times.
proc wasm_event {id args} {
    if {$host::depth > 0} {
        after 0 [list wasm_event $id {*}$args]
        return
    }
    set host::result [join $args \x1f]
    host::call app_event $id [string length [encoding convertto utf-8 $host::result]]
    return
}

proc host::start {file} {
    variable inst
    set m [ztcl::wasm load $file]
    set opts [list -imports {env {tk_eval host::tk_eval tk_result host::tk_result tk_log host::tk_log}}]
    # A module from a WASI toolchain gets the WASI imports. They have no
    # folder, no clock, and no arguments.
    set wasi 0
    foreach {mod name kind type} [ztcl::wasm imports $m] {
        if {$mod eq "wasi_snapshot_preview1"} { set wasi 1 }
    }
    if {$wasi} { lappend opts -wasi {} }
    set inst [ztcl::wasm instantiate $m {*}$opts]
    # The engine calls _initialize of a WASI module. A module with no WASI
    # import can also have it, for the setup of its runtime.
    if {!$wasi} {
        foreach {name kind type} [ztcl::wasm exports $m] {
            if {$name eq "_initialize"} { call _initialize }
        }
    }
    call app_init
}

if {[llength $argv] < 1} {
    puts stderr "usage: ztk host/run.tcl MODULE.wasm ?CHECK.tcl?"
    exit 2
}
host::start [lindex $argv 0]
if {[llength $argv] > 1} { source [lindex $argv 1] }
