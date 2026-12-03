#!/usr/bin/env bash
set -euo pipefail

tests_dir=$(cd "$(dirname "$0")/../tests" && pwd)
scratch=$(mktemp -d)
overlay=
trap 'rm -rf -- "$scratch"; if [[ -n "$overlay" ]]; then rm -rf -- "$overlay"; fi' EXIT

adapter=${WASI_REACTOR_ADAPTER:-}
go_bin=${WIT_MAP_TEST_GO:-go}
if [[ -z "$adapter" ]]; then
	read -r _ wasmtime_version _ <<<"$(wasmtime --version)"
	adapter="$scratch/wasi_snapshot_preview1.reactor.wasm"
	gh release download "v$wasmtime_version" --repo bytecodealliance/wasmtime \
		--pattern wasi_snapshot_preview1.reactor.wasm --dir "$scratch"
fi

sed '/^  import maps;/d' "$tests_dir/../testdata/codegen/maps.wit" >"$scratch/maps.wit"
cat >>"$scratch/maps.wit" <<'WIT'
world consumer {
  import maps;
  export check: func() -> u32;
}
WIT

build_component() {
	local world=$1 guest=$2
	shift 2
	GOWORK=off GOOS=wasip1 GOARCH=wasm "$go_bin" -C "$tests_dir" build -tags=wasm32test -ldflags=-checklinkname=0 \
		-buildmode=c-shared -o "$scratch/$guest.core.wasm" "$@" "./guest/maps-go/$guest"
	wasm-tools component embed --world "$world" "$scratch/maps.wit" \
		"$scratch/$guest.core.wasm" -o "$scratch/$guest.embedded.wasm"
	wasm-tools component new "$scratch/$guest.embedded.wasm" \
		--adapt "wasi_snapshot_preview1=$adapter" -o "$scratch/$guest.wasm"
}

build_component the-maps provider

# Redirect just the raw record-map call in the generated import thunk. The
# component adapter would otherwise supply only valid canonical results.
overlay=$(mktemp -d "$tests_dir/.maps-test.XXXXXX")
fixture=maps/foo/foo/maps/map_abi_wasip1.go
sed 's/^\([[:space:]]*\)wasmimport_RecordMap_memory32(/\1recordMapImportForTest(/' \
	"$tests_dir/$fixture" >"$overlay/record-map.go"
printf '{"Replace":{"%s":"%s/record-map.go"}}\n' "$fixture" "${overlay##*/}" >"$overlay/overlay.json"
build_component consumer consumer -overlay="${overlay##*/}/overlay.json"
wasm-tools compose "$scratch/consumer.wasm" -d "$scratch/provider.wasm" -o "$scratch/linked.wasm"
wasm-tools validate --features all "$scratch/linked.wasm"

check() {
	local component=$1 invocation=$2 expected=$3 actual
	actual=$(wasmtime run -W component-model-map=y,timeout=30s --invoke "$invocation" "$scratch/$component.wasm")
	printf '%s => %s\n' "$invocation" "$actual"
	[[ "$actual" == "$expected" ]]
}
check provider 'named-roundtrip({"x": 1, "x": 2})' '{"x": 2}'
check provider 'same-roundtrip({})' '{}'
check linked 'check()' 42

# Drive the provider with an independently authored memory32 layout.
wasm-tools parse "$tests_dir/guest/maps-go/indirect.wat" -o "$scratch/indirect.core.wasm"
wasm-tools component embed --world consumer "$scratch/maps.wit" \
	"$scratch/indirect.core.wasm" -o "$scratch/indirect.embedded.wasm"
wasm-tools component new "$scratch/indirect.embedded.wasm" -o "$scratch/indirect.wasm"
wasm-tools compose "$scratch/indirect.wasm" -d "$scratch/provider.wasm" -o "$scratch/indirect-linked.wasm"
check indirect-linked 'check()' 42

# This separate Wasmtime process checks the trap and its diagnostic. Recovery
# and reuse in the linked check above take place within Go, before any trap.
if wasmtime run -W component-model-map=y,timeout=30s --invoke 'anonymous-param({"key": 0})' \
	"$scratch/provider.wasm" >"$scratch/trap.log" 2>&1; then
	echo 'anonymous-param unexpectedly returned after a user trap' >&2
	exit 1
fi
grep -F 'intentional user trap after input reclamation' "$scratch/trap.log"
