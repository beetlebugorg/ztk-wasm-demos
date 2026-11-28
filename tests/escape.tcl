# The checks of the function `call`: a text with the special characters
# of Tcl goes through as one word, with no change.
source [file join [file dirname [info script]] lib.tcl]

set value "a {b} \$c \[d\]"
click [w in]
type $value
click [w copy]
check "a word with braces, a dollar, and brackets is one word" $::escape_value $value
check "the result of call has the same text" [[w out] cget -text] $value
[w in] delete 0 end
click [w in]
set value "\\ \" \{ ; #"
type $value
click [w copy]
check "a word with a backslash, a quote, and an open brace is one word" [[w out] cget -text] $value
[w in] delete 0 end
click [w in]
set value [string repeat "long text " 40]
type $value
click [w copy]
check "a result of 400 bytes is complete" [[w out] cget -text] $value
finish
