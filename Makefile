# Builds each module into dist/.
#
#   make rust    needs cargo and the target wasm32-unknown-unknown
#   make go      needs TinyGo
#   make js      needs zig, and gets the source of QuickJS (see js/build.sh)
#   make gen     writes the files that follow from tk.wit (tools/gen.py)
#   make test    runs tests/run.sh

RUST_OUT = rust/target/wasm32-unknown-unknown/release

all: rust go

gen:
	python3 -I tools/gen.py

rust:
	cd rust && cargo build --release --target wasm32-unknown-unknown
	mkdir -p dist
	for app in hello sheet vector escape gallery; do cp $(RUST_OUT)/$$app.wasm dist/rust-$$app.wasm; done

# The target wasm-unknown has no WASI import. The conservative collector
# frees memory: the default of the target does not.
go:
	mkdir -p dist
	cd go && for app in hello sheet vector escape; do \
		tinygo build -target=wasm-unknown -gc=conservative -opt=z -no-debug -o ../dist/go-$$app.wasm ./$$app || exit 1; done

js:
	js/build.sh

test:
	tests/run.sh

.PHONY: all gen rust go js test
