# Builds each module into dist/.
#
#   make rust    needs cargo and the target wasm32-unknown-unknown
#   make go      needs TinyGo
#   make js      needs zig, and gets the source of QuickJS (see js/build.sh)
#   make test    runs tests/run.sh

RUST_OUT = rust/target/wasm32-unknown-unknown/release

all: rust go

rust:
	cd rust && cargo build --release --target wasm32-unknown-unknown
	mkdir -p dist
	for app in hello sheet vector; do cp $(RUST_OUT)/$$app.wasm dist/rust-$$app.wasm; done

test:
	tests/run.sh

.PHONY: all rust test
