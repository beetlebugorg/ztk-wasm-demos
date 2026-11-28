# A check script that ends the run at once. tests/start.sh uses it to
# measure the start of an app. With a module, it prints the count of
# calls of the imports.
update
if {[info exists host::calls]} { puts "calls $host::calls" }
exit
