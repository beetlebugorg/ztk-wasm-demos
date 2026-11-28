# The host of the demos. It runs in ztk:
#
#   ztk host/run.tcl MODULE.wasm ?CHECK.tcl?
#
# It loads the module, gives it the imports of the module `tk` (tk.wit),
# and calls app_init. A command, a binding, or a timer of the app calls
# host::event, which calls the export app_event. With a check script, the
# host sources it after app_init.
#
# The imports have two layers. glue.tcl has one proc for each import: it
# reads the core arguments and writes the result. tools/gen.py writes
# that file. tk.tcl has the proc host::tk::NAME of each function, with
# Tcl values, over the commands of Tk.
package require ztcl::wasm

namespace eval host {
    variable inst ""       ;# the instance handle
    variable kept ""       ;# the full text of the last string result
    variable depth 0       ;# the count of calls of the module that are in progress
    variable ev {}         ;# the fields of the event: x y rootx rooty button delta key
    variable queue {}      ;# the events that wait for the return of the module
    variable calls 0       ;# the count of calls of the imports
    variable ids {}        ;# the name of set-id -> the path of the widget
    variable item_ids      ;# (path of the canvas, name of item-set-id) -> the item
    array set item_ids {}
}

# The text of len bytes at ptr.
proc host::str {ptr len} {
    variable inst
    if {$len == 0} { return "" }
    return [encoding convertfrom utf-8 [ztcl::wasm memory $inst read $ptr $len]]
}

# The list of words at ptr: for each word, its byte length as a 32-bit
# little-endian number, then its UTF-8 bytes.
proc host::words {ptr len} {
    variable inst
    if {$len == 0} { return {} }
    set buf [ztcl::wasm memory $inst read $ptr $len]
    set words {}
    set at 0
    while {$at + 4 <= $len} {
        binary scan $buf @${at}iu n
        incr at 4
        lappend words [encoding convertfrom utf-8 [string range $buf $at [expr {$at + $n - 1}]]]
        incr at $n
    }
    return $words
}

# The list of count f64 values at ptr.
proc host::f64s {ptr count} {
    variable inst
    if {$count == 0} { return {} }
    binary scan [ztcl::wasm memory $inst read $ptr [expr {$count * 8}]] q* values
    return $values
}

# Writes a string result: at most cap bytes at ptr. Keeps the full text
# for the import `result`. Gives the full byte length.
proc host::put_str {text ptr cap} {
    variable inst; variable kept
    set kept $text
    set bytes [encoding convertto utf-8 $text]
    set n [string length $bytes]
    if {$n > $cap} { set bytes [string range $bytes 0 [expr {$cap - 1}]] }
    if {$bytes ne ""} { ztcl::wasm memory $inst write $ptr $bytes }
    return $n
}

# Writes a list result: at most cap f64 values at ptr. Gives the full
# count.
proc host::put_f64s {values ptr cap} {
    variable inst
    set n [llength $values]
    set part [lrange $values 0 [expr {$cap - 1}]]
    if {[llength $part]} { ztcl::wasm memory $inst write $ptr [binary format q* $part] }
    return $n
}

# The Tk name of the case i of an enum.
proc host::enum {name i} {
    variable enums
    return [lindex [dict get $enums $name] $i]
}

# The Tk color of 0xRRGGBBAA. Alpha 0 gives the empty color.
proc host::color {v} {
    set v [expr {$v & 0xffffffff}]
    if {($v & 0xff) == 0} { return "" }
    return [format #%06x [expr {$v >> 8}]]
}

# Writes the error of an import to the standard error.
proc host::fail {name msg} {
    puts stderr "tk.$name: $msg"
}

# Calls an export. The depth count shows that the module is running.
# After the module returns, the events of the queue run.
proc host::run {name args} {
    variable inst; variable depth; variable queue
    incr depth
    set code [catch {ztcl::wasm call $inst $name {*}$args} r opts]
    incr depth -1
    if {$code} { puts stderr "$name: $r" }
    while {$depth == 0 && [llength $queue]} {
        set queue [lassign $queue next]
        event {*}$next
    }
    return -options $opts $r
}

# The script of each binding and timer of the app. It keeps the fields
# of the event and calls app_event with the callback. An event that
# fires while the module runs (for example in `update`) goes into a
# queue: the module is never entered two times.
proc host::event {cb args} {
    variable depth; variable ev; variable queue
    if {$depth > 0} {
        lappend queue [list $cb {*}$args]
        return
    }
    set ev $args
    run app_event $cb
    return
}

# The command of a widget. A scale adds its value, which the app reads
# from the widget.
proc host::command {cb args} {
    event $cb
}

# For check scripts: the path of the widget with a name of set-id.
proc w {id} {
    return [dict get $host::ids $id]
}

# For check scripts: the item with a name of item-set-id, on the canvas
# with a name of set-id.
proc item {canvas id} {
    return $host::item_ids([w $canvas],$id)
}

source [file join [file dirname [info script]] glue.tcl]
source [file join [file dirname [info script]] tk.tcl]

proc host::start {file} {
    variable inst; variable imports
    set m [ztcl::wasm load $file]
    set opts [list -imports [list tk $imports]]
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
            if {$name eq "_initialize"} { run _initialize }
        }
    }
    run app_init
}

if {[llength $argv] < 1} {
    puts stderr "usage: ztk host/run.tcl MODULE.wasm ?CHECK.tcl?"
    exit 2
}
host::start [lindex $argv 0]
if {[llength $argv] > 1} { source [lindex $argv 1] }
