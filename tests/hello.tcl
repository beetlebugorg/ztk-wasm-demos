# The checks of the hello app.
source [file join [file dirname [info script]] lib.tcl]

check "the label has the first text" [[w msg] cget -text] "Type a name."
click [w name]
type "Tk"
check "the entry has the typed text" [[w name] get] "Tk"
click [w greet]
check "the button writes the greeting" [string match "Hello, Tk, from *!" [[w msg] cget -text]] 1
finish
