#!/bin/sh
# Regenerate the wasi:http@0.3.2 bindings in src/internal/wasi/http/v0.3.2.
# Needs wit-bindgen 0.64.0 or newer (for --stackful-exports).
# Run from the root of the TinyGo source tree.

set -e

WIT_BINDGEN=${WIT_BINDGEN:-wit-bindgen}
out=src/internal/wasi/http/v0.3.2
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

"$WIT_BINDGEN" go lib/wasi-libc/wasi/p3/wit \
	-w wasi:http/service@0.3.2 \
	--stackful-exports \
	--pkg-name internal/wasi/http/v0.3.2 \
	--out-dir "$tmp" >/dev/null

# Keep only what net/http uses. exports/export_wasi_http_handler is not
# generated, it is written by hand.
for pkg in imports/wasi_http_types imports/wasi_http_client exports/wit_exports; do
	rm -rf "$out/$pkg"
	mkdir -p "$out/$pkg"
	cp "$tmp/$pkg"/* "$out/$pkg/"
	# The runtime is vendored in src/internal/wit.
	for f in "$out/$pkg"/*.go; do
		sed 's|"go.bytecodealliance.org/pkg/wit/|"internal/wit/|' "$f" > "$f.tmp"
		mv "$f.tmp" "$f"
	done
done

gofmt -w "$out"
