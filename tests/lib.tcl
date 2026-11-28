# The helpers of the check scripts. A check script runs in the host after
# app_init. It drives the app with real events and reads the state of
# the widgets.

set ::fails 0

# Prints one line for a check: ok or FAIL, and the name.
proc check {name got want} {
    if {$got eq $want} {
        puts "ok   $::label $name"
    } else {
        puts "FAIL $::label $name: got '$got', want '$want'"
        incr ::fails
    }
}

# The box of a widget in the coordinates of the toplevel: x y w h.
proc box {w} {
    foreach row [ztk::tree .] {
        lassign $row path class x y bw bh
        if {$path eq $w} { return [list $x $y $bw $bh] }
    }
    error "no widget $w"
}

# Clicks button 1 at a point of the toplevel.
proc click_at {x y} {
    ztk::inject . motion $x $y
    ztk::inject . press 1 $x $y
    ztk::inject . release 1 $x $y
    update
}

# Clicks the center of a widget.
proc click {w} {
    lassign [box $w] x y bw bh
    click_at [expr {$x + $bw / 2}] [expr {$y + $bh / 2}]
}

# Drags button 1 from one point of the toplevel to a second point. A
# motion of ztk::inject has the state of button 1 only with -state 256.
proc drag {x0 y0 x1 y1} {
    ztk::inject . motion $x0 $y0
    ztk::inject . press 1 $x0 $y0
    ztk::inject . motion [expr {($x0 + $x1) / 2}] [expr {($y0 + $y1) / 2}] -state 256
    ztk::inject . motion $x1 $y1 -state 256
    ztk::inject . release 1 $x1 $y1
    update
}

# Types a text into the widget that has the focus.
proc type {text} {
    ztk::inject . text $text
    update
}

# Presses and releases a key.
proc key {keysym} {
    ztk::inject . key $keysym
    update
}

# Saves the image of the window and ends the run.
proc finish {} {
    update
    set f [open $::shot wb]
    puts -nonewline $f [binary decode base64 [ztk::snapshot .]]
    close $f
    exit [expr {$::fails > 0}]
}

# The host gets: MODULE CHECK LABEL SHOT.
lassign $::argv -> -> ::label ::shot
update
