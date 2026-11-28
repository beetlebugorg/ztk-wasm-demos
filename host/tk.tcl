# The functions of the module `tk` (tk.wit) over the commands of Tk. The
# proc host::tk::NAME gets Tcl values: glue.tcl converts the core
# arguments, the enums (to their Tk names), and the colors.
#
# The host has the handle tables. A widget handle is a key of `path`. An
# item handle is the item number of its canvas.
#
# Some procs of this namespace have the name of a Tk command, such as
# `pack`. So each Tk command here has the prefix `::`.

namespace eval host::tk {
    variable path          ;# widget handle -> path
    array set path {1 .}
    variable next 2        ;# the next widget handle
    variable fonts         ;# font handle -> font name
    array set fonts {}
    variable timers        ;# timer handle -> the id of `after`
    array set timers {}
    variable count 0       ;# the last handle of a variable, a font, or a timer
    # The options whose number is the case of an enum.
    variable enumopt {-anchor anchor -state state -justify justify -relief relief -orient orient}
    # The Tk pattern of each case of event-kind.
    variable pattern {
        button_press <ButtonPress-1> button_release <ButtonRelease-1> button_motion <B1-Motion>
        motion <Motion> double_click <Double-Button-1> enter <Enter> leave <Leave>
        wheel <MouseWheel> focus_in <FocusIn> focus_out <FocusOut> key_press <KeyPress>
    }
}
# The Tcl variables of variable-new.
array set host::var {}

# ---- Widgets ----

# The path of a widget handle.
proc host::tk::W {h} {
    variable path
    return $path($h)
}

# Makes a widget of a class in a parent. Gives its handle.
proc host::tk::make {class parent} {
    variable path; variable next
    set h $next
    incr next
    set p [string trimright [W $parent] .].w$h
    ::$class $p
    set path($h) $p
    return $h
}

proc host::tk::root {} { return 1 }
foreach class {frame label button entry checkbutton radiobutton scale listbox text canvas toplevel scrollbar} {
    proc host::tk::$class {parent} "make $class \$parent"
}
unset class

proc host::tk::destroy {w} {
    variable path
    set p [W $w]
    ::destroy $p
    foreach {h q} [array get path] {
        if {$q eq $p || [string match $p.* $q]} {
            unset path($h)
            array unset ::host::item_ids $q,*
        }
    }
    dict for {id q} $::host::ids {
        if {$q eq $p || [string match $p.* $q]} { dict unset ::host::ids $id }
    }
    return
}

proc host::tk::set_id {w id} {
    dict set ::host::ids $id [W $w]
    return
}

# ---- Options ----

# The Tk value of a number: the name of the case for an enum option.
proc host::tk::intval {o v} {
    variable enumopt
    if {[dict exists $enumopt $o]} { return [::host::enum [dict get $enumopt $o] $v] }
    return $v
}

# The number of a Tk value: the case for an enum option.
proc host::tk::intof {o v} {
    variable enumopt
    if {[dict exists $enumopt $o]} { return [lsearch -exact [dict get $::host::enums [dict get $enumopt $o]] $v] }
    return [expr {int($v)}]
}

proc host::tk::set_str {w o value} { [W $w] configure $o $value; return }
proc host::tk::set_int {w o value} { [W $w] configure $o [intval $o $value]; return }
proc host::tk::set_f64 {w o value} { [W $w] configure $o $value; return }
proc host::tk::set_bool {w o value} { [W $w] configure $o [expr {$value != 0}]; return }
proc host::tk::set_color {w o value} { [W $w] configure $o $value; return }
proc host::tk::set_var {w o v} { [W $w] configure $o ::host::var($v); return }
proc host::tk::set_font {w f} {
    variable fonts
    [W $w] configure -font $fonts($f)
    return
}
proc host::tk::get_str {w o} { return [[W $w] cget $o] }
proc host::tk::get_int {w o} { return [intof $o [[W $w] cget $o]] }
proc host::tk::get_f64 {w o} { return [expr {double([[W $w] cget $o])}] }
proc host::tk::get_bool {w o} { return [expr {[[W $w] cget $o] ? 1 : 0}] }

# ---- Callbacks and events ----

# The script of a binding: the callback and the fields of the event.
proc host::tk::script {cb stop} {
    set s "host::event $cb %x %y %X %Y %b %D %K"
    if {$stop} { append s "; break" }
    return $s
}

proc host::tk::on_command {w callback} {
    [W $w] configure -command [list host::command $callback]
    return
}

proc host::tk::bind {w e callback} {
    variable pattern
    ::bind [W $w] [dict get $pattern $e] [script $callback 0]
    return
}

proc host::tk::bind_key {w key callback stop} {
    ::bind [W $w] [expr {$key eq "" ? "<KeyPress>" : "<KeyPress-$key>"}] [script $callback $stop]
    return
}

proc host::tk::bind_sequence {w sequence callback stop} {
    ::bind [W $w] $sequence [script $callback $stop]
    return
}

proc host::tk::after {ms callback} {
    variable timers; variable count
    set t [incr count]
    set timers($t) [::after $ms [list host::tk::fire $t $callback]]
    return $t
}

# Runs the callback of a timer and frees the handle.
proc host::tk::fire {t callback} {
    variable timers
    unset -nocomplain timers($t)
    ::host::event $callback
}

proc host::tk::after_cancel {t} {
    variable timers
    if {[info exists timers($t)]} {
        ::after cancel $timers($t)
        unset timers($t)
    }
    return
}

# A number field of the event, or 0 for a field that the event does not
# have.
proc host::tk::field {i} {
    set v [lindex $::host::ev $i]
    if {![string is integer -strict $v]} { return 0 }
    return $v
}

proc host::tk::event_x {} { return [field 0] }
proc host::tk::event_y {} { return [field 1] }
proc host::tk::event_root_x {} { return [field 2] }
proc host::tk::event_root_y {} { return [field 3] }
proc host::tk::event_button {} { return [field 4] }
proc host::tk::event_delta {} { return [field 5] }
proc host::tk::event_key {} {
    set k [lindex $::host::ev 6]
    return [expr {$k eq "??" ? "" : $k}]
}

# ---- Geometry and windows ----

proc host::tk::pack {w s f expand padx pady} {
    ::pack [W $w] -side $s -fill $f -expand $expand -padx $padx -pady $pady
    return
}

proc host::tk::grid {w row column rowspan columnspan sticky padx pady} {
    set st ""
    foreach {bit letter} {1 n 2 e 4 s 8 w} {
        if {$sticky & $bit} { append st $letter }
    }
    ::grid [W $w] -row $row -column $column -rowspan [expr {max($rowspan, 1)}] \
        -columnspan [expr {max($columnspan, 1)}] -sticky $st -padx $padx -pady $pady
    return
}

proc host::tk::grid_columnconfigure {parent index weight} {
    ::grid columnconfigure [W $parent] $index -weight $weight
    return
}

proc host::tk::grid_rowconfigure {parent index weight} {
    ::grid rowconfigure [W $parent] $index -weight $weight
    return
}

proc host::tk::place {w x y width height} {
    set opts [list -x $x -y $y]
    if {$width > 0} { lappend opts -width $width }
    if {$height > 0} { lappend opts -height $height }
    ::place [W $w] {*}$opts
    return
}

proc host::tk::focus {w} { ::focus [W $w]; return }
proc host::tk::update {} { ::update; return }
proc host::tk::window_title {w title} { ::wm title [W $w] $title; return }
proc host::tk::window_geometry {w width height} { ::wm geometry [W $w] ${width}x$height; return }

# ---- Widget operations ----

# The Tk index of a number: -1 is the end.
proc host::tk::index {i} {
    return [expr {$i < 0 ? "end" : $i}]
}

proc host::tk::entry_get {w} { return [[W $w] get] }
proc host::tk::entry_set {w value} {
    set p [W $w]
    $p delete 0 end
    $p insert 0 $value
    return
}
proc host::tk::entry_insert {w i value} { [W $w] insert [index $i] $value; return }
proc host::tk::entry_delete {w first last} { [W $w] delete [index $first] [index $last]; return }
proc host::tk::entry_select {w first last} { [W $w] selection range [index $first] [index $last]; return }
proc host::tk::entry_cursor {w i} { [W $w] icursor [index $i]; return }
proc host::tk::listbox_insert {w i value} { [W $w] insert [index $i] $value; return }
proc host::tk::listbox_delete {w first last} { [W $w] delete [index $first] [index $last]; return }
proc host::tk::listbox_selection {w} {
    set s [[W $w] curselection]
    return [expr {[llength $s] ? [lindex $s 0] : -1}]
}
proc host::tk::listbox_size {w} { return [[W $w] size] }
proc host::tk::text_insert {w value} { [W $w] insert end $value; return }
proc host::tk::text_get {w} { return [[W $w] get 1.0 end-1c] }
proc host::tk::text_delete {w} { [W $w] delete 1.0 end; return }
proc host::tk::scale_get {w} { return [expr {double([[W $w] get])}] }
proc host::tk::scale_set {w value} { [W $w] set $value; return }
proc host::tk::scrollbar_attach {bar target vertical} {
    set b [W $bar]
    set t [W $target]
    if {$vertical} {
        $b configure -orient vertical -command [list $t yview]
        $t configure -yscrollcommand [list $b set]
    } else {
        $b configure -orient horizontal -command [list $t xview]
        $t configure -xscrollcommand [list $b set]
    }
    return
}

# ---- Variables and fonts ----

proc host::tk::variable_new {} {
    variable count
    set v [incr count]
    set ::host::var($v) ""
    return $v
}
proc host::tk::variable_set {v value} { set ::host::var($v) $value; return }
proc host::tk::variable_get {v} { return $::host::var($v) }
proc host::tk::variable_free {v} { unset -nocomplain ::host::var($v); return }

proc host::tk::font_new {family size bold} {
    variable fonts; variable count
    set f [incr count]
    set fonts($f) [::font create -family $family -size $size -weight [expr {$bold ? "bold" : "normal"}]]
    return $f
}
proc host::tk::font_free {f} {
    variable fonts
    if {[info exists fonts($f)]} {
        ::font delete $fonts($f)
        unset fonts($f)
    }
    return
}

# ---- Canvas ----

proc host::tk::canvas_rect {c x1 y1 x2 y2} { return [[W $c] create rectangle $x1 $y1 $x2 $y2] }
proc host::tk::canvas_oval {c x1 y1 x2 y2} { return [[W $c] create oval $x1 $y1 $x2 $y2] }
proc host::tk::canvas_line {c points} { return [[W $c] create line {*}$points] }
proc host::tk::canvas_text {c x y value} { return [[W $c] create text $x $y -text $value] }
proc host::tk::canvas_find_closest {c x y} {
    set i [[W $c] find closest $x $y]
    return [expr {$i eq "" ? 0 : [lindex $i 0]}]
}
proc host::tk::item_set_id {c i id} { set ::host::item_ids([W $c],$id) $i; return }
proc host::tk::item_coords_set {c i points} { [W $c] coords $i {*}$points; return }
proc host::tk::item_coords_get {c i} { return [[W $c] coords $i] }
proc host::tk::item_move {c i dx dy} { [W $c] move $i $dx $dy; return }
proc host::tk::item_set_str {c i o value} { [W $c] itemconfigure $i $o $value; return }
proc host::tk::item_set_int {c i o value} { [W $c] itemconfigure $i $o [intval $o $value]; return }
proc host::tk::item_set_f64 {c i o value} { [W $c] itemconfigure $i $o $value; return }
proc host::tk::item_set_color {c i o value} { [W $c] itemconfigure $i $o $value; return }
proc host::tk::item_get_str {c i o} { return [[W $c] itemcget $i $o] }
proc host::tk::item_delete {c i} { [W $c] delete $i; return }
proc host::tk::item_raise {c i} { [W $c] raise $i; return }
proc host::tk::item_lower {c i} { [W $c] lower $i; return }
proc host::tk::item_bind {c i e callback} {
    variable pattern
    [W $c] bind $i [dict get $pattern $e] [script $callback 0]
    return
}

# ---- The rest ----

proc host::tk::call {words} { return [uplevel #0 $words] }
proc host::tk::result {} { return $::host::kept }
proc host::tk::log {message} { puts stderr $message; return }
