#!/bin/sh
# Builds dist/js-APP.wasm for each app: QuickJS, host.c, raw.c, raw.js,
# tk.js, and the script of the app in one module for wasm32-wasi.
#
# Needs zig (for `zig cc`), curl, tar, sha256sum, and python3. The first
# run gets the source of QuickJS (quickjs-ng, MIT license) into
# js/quickjs/. That folder is not in the repository.
set -e
cd "$(dirname "$0")"
VERSION=v0.10.1
SHA=4e917eea3bb6051a0551fdd3aac45199ff705fa08920c15b824a08c5fbb032e4
OUT=${OUT:-../dist}
BUILD=${BUILD:-build}

if [ ! -f quickjs/quickjs.c ]; then
    mkdir -p quickjs
    curl -sL -o quickjs/src.tar.gz "https://github.com/quickjs-ng/quickjs/archive/refs/tags/$VERSION.tar.gz"
    echo "$SHA  quickjs/src.tar.gz" | sha256sum -c -
    tar xzf quickjs/src.tar.gz -C quickjs --strip-components=1
    rm quickjs/src.tar.gz
fi

CC="zig cc -target wasm32-wasi -O2 -D_GNU_SOURCE -DNDEBUG -Iquickjs"
mkdir -p "$BUILD" "$OUT"

# The objects of the engine are the same for each app.
for src in quickjs libregexp libunicode cutils xsum; do
    # See demo_clock_gettime in host.c.
    [ -f "$BUILD/$src.o" ] || $CC -Dclock_gettime=demo_clock_gettime -c "quickjs/$src.c" -o "$BUILD/$src.o"
done
$CC -c host.c -o "$BUILD/host.o"
$CC -c raw.c -o "$BUILD/raw.o"

# Writes a C file with two texts: raw.js and tk.js, and the app.
embed() {
    python3 -I - "$1" > "$BUILD/embed.c" <<'PY'
import sys
for name, paths in (("tk_js", ["raw.js", "tk.js"]), ("app_js", [sys.argv[1]])):
    data = b"".join(open(path, "rb").read() for path in paths)
    body = ",".join(str(b) for b in data)
    print(f"const char {name}[] = {{{body},0}};\nconst int {name}_len = {len(data)};")
PY
}

for app in ${*:-hello sheet vector escape}; do
    [ -f "$app.js" ] || continue
    embed "$app.js"
    $CC -mexec-model=reactor -Wl,-z,stack-size=1048576 -Wl,--strip-all \
        "$BUILD/embed.c" "$BUILD"/*.o -o "$OUT/js-$app.wasm"
    ls -l "$OUT/js-$app.wasm"
done
