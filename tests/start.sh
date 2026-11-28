#!/bin/sh
# Prints the size, the start time, and the count of calls of the imports
# at the start, for each module of dist/. The start time is the wall time
# of one headless run that loads the module, calls app_init, draws one
# frame, and exits: the median of 9 runs. The first line is the same run
# with no module.
#
# ZTK names the ztk program (default: ztk).
cd "$(dirname "$0")/.." || exit 2
ZTK=${ZTK:-ztk}
median() {
    for i in 1 2 3 4 5 6 7 8 9; do
        s=$(date +%s%N)
        "$@" >/dev/null 2>&1
        e=$(date +%s%N)
        echo $(( (e - s) / 1000000 ))
    done | sort -n | sed -n 5p
}
printf '%-22s %10s %8s %8s\n' module bytes ms calls
printf '%-22s %10s %8s %8s\n' "(no module)" - "$(median "$ZTK" --headless tests/start.tcl)" -
for module in dist/*.wasm; do
    printf '%-22s %10s %8s %8s\n' "$(basename "$module")" "$(wc -c < "$module")" \
        "$(median "$ZTK" --headless host/run.tcl "$module" tests/start.tcl)" \
        "$("$ZTK" --headless host/run.tcl "$module" tests/start.tcl 2>/dev/null | sed -n 's/^calls //p')"
done
