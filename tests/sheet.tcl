# The checks of the spreadsheet app.
source [file join [file dirname [info script]] lib.tcl]

# Clicks a cell of the grid: column 0 is A, row 0 is row 1.
proc cell_click {col row} {
    lassign [box [w grid]] gx gy
    click_at [expr {$gx + 40 + $col * 84 + 42}] [expr {$gy + 24 + $row * 24 + 12}]
}
proc text {cell} { [w grid] itemcget [item grid $cell] -text }
# Types a text into the active cell and presses Return.
proc enter {text} { type $text; key Return }

check "a product of two cells" [text D2] 18
check "a sum of a column" [text D5] 79.05
check "a quotient with 4 decimals" [text D6] 4.1605
check "a text cell" [text A3] Paper

cell_click 1 1
check "a click selects the cell B2" [[w cell] cget -text] B2
check "the formula bar has the text of B2" [[w formula] get] 12
check "the frame is on B2" [[w grid] coords [item grid sel]] {124.0 48.0 208.0 72.0}
enter 20
check "an edit of B2 changes D2" [text D2] 30
check "an edit of B2 changes the sum D5" [text D5] 91.05
check "an edit of B2 changes B5" [text B5] 27
check "Return moves to B3" [[w cell] cget -text] B3

cell_click 3 1
check "the formula bar has the formula of D2" [[w formula] get] =B2*C2

cell_click 5 0
enter "=SUM(B2:C4)*2 - (C2+1)/2"
check "a formula with SUM and parentheses" [text F1] 104.05
enter "=F2+1"
check "a cycle gives an error" [text F2] #CYCLE
enter "=1/0"
check "a division by zero gives an error" [text F3] #DIV/0
enter "=A1+1"
check "a text in arithmetic gives an error" [text F4] #VALUE
enter "=Z99"
check "a name outside the sheet gives an error" [text F5] #REF
enter "=-b2*2"
check "a unary minus and a lower case name" [text F6] -40
key Up
check "Up moves to F6" [[w cell] cget -text] F6
check "the status has the value of F6" [[w status] cget -text] "F6 = -40"
cell_click 5 1
enter "=F1"
check "a fixed cycle computes again" [text F2] 104.05
finish
