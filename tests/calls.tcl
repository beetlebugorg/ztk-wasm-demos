# Prints the count of calls of the imports for one user action: an edit
# of the cell B2 of the sheet app (type 20, press Return), and one
# pointer motion of a drag that draws a rectangle in the vector app.
#
#   ztk --headless host/run.tcl dist/rust-sheet.wasm tests/calls.tcl sheet
#   ztk --headless host/run.tcl dist/rust-vector.wasm tests/calls.tcl vector
update
proc box {w} {
    foreach row [ztk::tree .] {
        lassign $row path class x y bw bh
        if {$path eq $w} { return [list $x $y] }
    }
}
if {[lindex $argv 2] eq "sheet"} {
    lassign [box [w grid]] gx gy
    set x [expr {$gx + 40 + 84 + 42}]
    set y [expr {$gy + 24 + 24 + 12}]
    ztk::inject . motion $x $y
    ztk::inject . press 1 $x $y
    ztk::inject . release 1 $x $y
    update
    ztk::inject . text 20
    update
    set before $host::calls
    ztk::inject . key Return
    update
    puts "calls of one edit: [expr {$host::calls - $before}]"
} else {
    lassign [box [w canvas]] cx cy
    ztk::inject . motion [expr {$cx + 50}] [expr {$cy + 50}]
    ztk::inject . press 1 [expr {$cx + 50}] [expr {$cy + 50}]
    update
    set before $host::calls
    ztk::inject . motion [expr {$cx + 90}] [expr {$cy + 80}] -state 256
    update
    puts "calls of one motion: [expr {$host::calls - $before}]"
}
exit
