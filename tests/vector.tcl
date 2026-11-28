# The checks of the vector drawing app.
source [file join [file dirname [info script]] lib.tcl]

# Points of the canvas, as points of the toplevel.
set c [w canvas]
lassign [box $c] cx cy
# The item of a shape, by its name.
proc s {n} { item canvas s$n }
proc cdrag {x0 y0 x1 y1} { drag [expr {$::cx + $x0}] [expr {$::cy + $y0}] [expr {$::cx + $x1}] [expr {$::cy + $y1}] }
proc cclick {x y} { click_at [expr {$::cx + $x}] [expr {$::cy + $y}] }
# The count of the items, without the frame of the selection.
proc count {} { expr {[llength [$::c find all]] - 1} }
proc sel {} { $::c itemcget [item canvas sel] -state }

check "the canvas starts with no shape" [count] 0
click [w rect]
cdrag 50 50 150 120
check "a drag with the rect tool draws a rectangle" [$c type [s 1]] rectangle
check "the rectangle has the corners of the drag" [$c coords [s 1]] {50.0 50.0 150.0 120.0}
click [w oval]
cdrag 300 160 200 60
check "a drag with the oval tool draws an ellipse" [$c type [s 2]] oval
check "the ellipse has its top left corner first" [$c coords [s 2]] {200.0 60.0 300.0 160.0}
click [w line]
cdrag 60 200 260 260
check "a drag with the line tool draws a line" [$c type [s 3]] line
check "the line has the ends of the drag" [$c coords [s 3]] {60.0 200.0 260.0 260.0}
check "the canvas has 3 shapes" [count] 3
cclick 400 300
check "a click with a shape tool draws no shape" [count] 3

click [w select]
cclick 100 80
check "a click selects the rectangle" [[w status] cget -text] "tool select | 3 shapes | selected s1 rect"
check "the frame is around the rectangle" [$c coords [item canvas sel]] {47.0 47.0 153.0 123.0}
cdrag 100 80 140 110
check "a drag moves the rectangle" [$c coords [s 1]] {90.0 80.0 190.0 150.0}
check "the frame moves with the rectangle" [$c coords [item canvas sel]] {87.0 77.0 193.0 153.0}
click [w c1]
check "a color button changes the fill" [$c itemcget [s 1] -fill] #f87171
check "the other shapes keep their fill" [$c itemcget [s 2] -fill] #60a5fa

cclick 204 64
check "a corner of the box of the ellipse is not on the ellipse" [sel] hidden
cclick 160 232
check "a click near the line selects the line" [[w status] cget -text] "tool select | 3 shapes | selected s3 line"
click [w c2]
check "a color button changes the color of the line" [$c itemcget [s 3] -fill] #34d399
cclick 250 110
check "a click selects the ellipse" [[w status] cget -text] "tool select | 3 shapes | selected s2 oval"
click [w delete]
check "the delete button removes the ellipse" [list [count] [$c type [s 2]]] {2 {}}
check "the frame hides with no selection" [sel] hidden
cclick 160 232
key Delete
check "the Delete key removes the line" [list [count] [$c type [s 3]]] {1 {}}

click [w c3]
click [w oval]
cdrag 330 200 520 330
check "a new shape has the current color" [$c itemcget [s 5] -fill] #fbbf24
click [w c4]
click [w line]
cdrag 240 300 60 180
click [w rect]
click [w c0]
cdrag 400 40 560 150
check "the canvas has 4 shapes at the end" [count] 4
finish
