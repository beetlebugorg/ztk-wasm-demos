# The checks of the gallery app: the parts of the interface that the
# other apps do not use.
source [file join [file dirname [info script]] lib.tcl]

proc out {} { [w out] cget -text }
# Clicks a point near the left edge of a widget.
proc click_left {w dx dy} {
    lassign [box $w] x y
    click_at [expr {$x + $dx}] [expr {$y + $dy}]
}

# Waits for the timers of a count of milliseconds.
proc wait {ms} {
    after $ms {set ::waited 1}
    vwait ::waited
}

check "a label shows its variable" [out] ready
check "a label has a font of the host" [font actual [[w out] cget -font] -weight] bold
click [w check]
check "a checkbutton sets its variable and runs its command" [out] "check 1"
click [w radio_b]
check "a radiobutton sets its variable to its value" [out] "radio b"
click [w scale7]
check "scale set" [[w scale] get] 7
# A click in the trough, right of the slider, moves the slider one step.
lassign [box [w scale]] sx sy sw sh
click_at [expr {$sx + $sw - 6}] [expr {$sy + $sh - 8}]
wait 50
check "a scale runs its command, and scale get has the value" [out] "scale [format %.0f [[w scale] get]]"
check "a scale has its range" [list [[w scale] cget -from] [[w scale] cget -to]] {0.0 10.0}
check "a listbox has its items after insert and delete" [[w list] get 0 end] {one two three four}
check "a scrollbar is attached to the listbox" [expr {[[w list] cget -yscrollcommand] ne ""}] 1
click_left [w list] 20 8
check "a click selects a listbox item" [out] "list Some(0) of 4"
click [w read]
check "text get, entry edits, and get-int" [out] "two words|cdef!|[[w entry] cget -width]"
check "text clear" [[w text] get 1.0 end-1c] ""
click [w entry]
type x
check "a key binding has the keysym" [out] "key x"
ztk::inject . key a -state 4
update
check "a binding of a Tk event pattern" [out] "select all"
click [w timer]
wait 200
check "a timer runs one time, and a canceled timer does not run" [out] timer
click [w window]
check "a toplevel is a second window" [wm title [w second]] Second
# The app sets "window" after `update`. The timer of `update` sets
# "deferred" after the callback returns.
check "an event that fires while the module runs waits for its return" [out] deferred
check "the window has its size" [lindex [split [wm geometry [w second]] +] 0] 260x120
[w close] invoke
update
check "destroy removes the window and its handles" [list [out] [dict exists $host::ids second] [dict exists $host::ids close]] {closed 0 0}
check "the app frees a variable and a font" [list [array size host::var] [array size host::tk::fonts]] {3 1}
click_left [w canvas] 20 20
check "an item binding runs with the event fields" [out] "square at 20 1 0 true"
check "item move" [[w canvas] coords [item canvas square]] {30.0 10.0 50.0 30.0}
click [w find]
check "item coords, find closest, lower, and the getters" [out] "\[30.0, 10.0, 50.0, 30.0\] true 120 #60a5fa 10 true #ffffff"
check "place puts a widget at a point" [list [dict get [place info [w placed]] -x] [dict get [place info [w placed]] -y]] {100 4}
check "grid has the cell and the sticky sides" [list [dict get [grid info [w find]] -row] [dict get [grid info [w find]] -sticky]] {7 ew}
check "a row of the grid has its weight" [grid rowconfigure . 7 -weight] 1
finish
