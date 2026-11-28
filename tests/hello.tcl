# The checks of the hello app.
source [file join [file dirname [info script]] lib.tcl]

check "the label has the first text" [.msg cget -text] "Type a name."
click .name
type "Tk"
check "the entry has the typed text" [.name get] "Tk"
click .greet
check "the button writes the greeting" [string match "Hello, Tk, from *!" [.msg cget -text]] 1
finish
