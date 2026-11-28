#!/bin/sh
# Runs each app of dist/ headless in ztk with its check script. Prints
# one line for each check: ok or FAIL. Saves an image of each app in
# shots/. The exit status is 1 when a check fails. A module that is not
# built gives a skip line.
#
#   tests/run.sh            each language
#   tests/run.sh rust go    only these languages
#
# ZTK names the ztk program (default: ztk).
cd "$(dirname "$0")/.." || exit 2
ZTK=${ZTK:-ztk}
langs=${*:-rust go js}
status=0
for lang in $langs; do
    for app in hello sheet vector escape gallery; do
        module=dist/$lang-$app.wasm
        # Only Rust has the gallery app.
        [ "$app" = gallery ] && [ "$lang" != rust ] && continue
        if [ ! -f "$module" ]; then
            echo "skip $lang-$app: no $module (make $lang)"
            continue
        fi
        out=$("$ZTK" --headless host/run.tcl "$module" "tests/$app.tcl" "$lang-$app" "shots/$lang-$app.png" 2>&1)
        code=$?
        echo "$out" | grep -E '^(ok|FAIL) '
        echo "$out" | grep -vE '^(ok|FAIL) |^ztk: slow frame|^$' | sed "s/^/     $lang-$app: /"
        if [ $code -ne 0 ] || ! echo "$out" | grep -q '^ok '; then
            echo "FAIL $lang-$app exit status $code"
            status=1
        fi
    done
done
exit $status
