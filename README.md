# github.com/kjanat/go-modules

Actionlint's maintained fork of [bytecodealliance/go-modules](https://github.com/bytecodealliance/go-modules), including the WIT loader path and runtime cleanup fixes in [#429](https://github.com/bytecodealliance/go-modules/pull/429).

[![pkg.go.dev](https://img.shields.io/badge/docs-pkg.go.dev-blue.svg)](https://pkg.go.dev/github.com/kjanat/go-modules) [![build status](https://img.shields.io/github/actions/workflow/status/kjanat/go-modules/test.yaml?branch=master)](https://github.com/kjanat/go-modules/actions)

[WebAssembly](https://webassembly.org), [WASI](https://wasi.dev), and [Component Model](https://component-model.bytecodealliance.org/) tools for [Go](https://go.dev) and [TinyGo](https://tinygo.org).

## About

Package `wit/bindgen` contains code to generate Go bindings for [Component Model](https://component-model.bytecodealliance.org/) interfaces defined in [WIT](https://component-model.bytecodealliance.org/design/wit.html) (WebAssembly Interface Type) files. A goal of this project is to accelerate adoption of the Component Model and development of [WASI 0.2+](https://bytecodealliance.org/articles/WASI-0.2) in Go.

### Component Model

Package `cm` contains helper types and functions used by generated packages, such as `option<t>`, `result<ok, err>`, `variant`, `list`, and `resource`. These are intended for use by generated [Component Model](https://github.com/WebAssembly/component-model/blob/main/design/mvp/Explainer.md#type-definitions) bindings, where the caller converts to a Go equivalent. It attempts to map WIT semantics to their equivalent in Go where possible.

Generated code imports module `github.com/kjanat/go-modules/cm`. Its types are aliases of the `go.bytecodealliance.org/cm` types, and values pass between bindings generated for either path. It adds `cm.Map` for WIT `map<K, V>`.

## `wit-bindgen-go`

### WIT → Go

`wit-bindgen-go` generates Go bindings for WIT interfaces and worlds. It generates a Go package for each WIT world and interface, with the necessary types, functions, methods, and ABI glue code. Generated code will depend on package `cm` for core Component Model types like `list<t>`.

```console
wit-bindgen-go generate ../wasi-cli/wit
```

It also supports the [JSON representation](https://github.com/bytecodealliance/wasm-tools/pull/1203) of a fully-resolved WIT package:

```console
wit-bindgen-go generate wasi-cli.wit.json
```

Or pipe via `stdin`:

```console
wasm-tools component wit -j --all-features ../wasi-cli/wit | wit-bindgen-go generate
```

### JSON → WIT

For debugging purposes, `wit-bindgen-go` can also convert a JSON representation back into WIT. This is useful for validating that the intermediate representation faithfully represents the original WIT source.

```console
wit-bindgen-go wit example.wit.json
```

### WIT → JSON

Package `wit` can decode a JSON representation of a fully-resolved WIT file. Serializing WIT into JSON requires [wasm-tools](https://crates.io/crates/wasm-tools) v1.210.0 or higher. To convert a WIT file into JSON, run `wasm-tools` with the `-j` argument:

```console
wasm-tools component wit -j --all-features example.wit
```

This will emit JSON on `stdout`, which can be piped to a file or another program.

```console
wasm-tools component wit -j --all-features example.wit > example.wit.json
```

## WIT maps on standard Go and TinyGo

Generated bindings use `cm.Map` for map parameters and results, including maps in records, variants, and other maps. Standard Go bindings convert between Go values and the 32-bit Canonical ABI at the component boundary. TinyGo uses its native 32-bit Wasm layout.

Use the generated case constructors for variants. For results containing maps,
use `cm.MapOK[ResultType](value)`, `cm.MapErr[ResultType](value)`, or call
`SetOK` or `SetErr` on an existing result. Generic helpers can constrain a
pointer with `cm.MapResultPointer`. Standard Go on `wasip1` uses typed fields
so the garbage collector can trace maps in the active case. This representation
has a different Go layout and does not satisfy the shape-based `cm.AnyResult`
constraint used by `cm.OK` and `cm.Err`.

To build the core module for a standard Go component, use reactor mode and allow access to the runtime allocator during WASI initialization:

```sh
GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -ldflags=-checklinkname=0 -o guest.wasm .
```

The standard Go map ABI uses private Go runtime hooks. The integration suite
uses Go 1.27.4 and the WASI Preview 1 reactor adapter from Wasmtime 51. The
adapter must export `adapter_monotonic_clock_set_paused`. Enable component map
support in Wasmtime and run `mise run test:maps:go` when changing the Go toolchain
or adapter.

The allocator assumes a single Wasm thread and no component reentry during
`cabi_realloc`. It pins input bookkeeping to that thread and never acquires the
result-table lock. Before the Go heap is ready, allocation uses a monotonic
startup region. Resize preserves the old prefix and a zero-size request returns
zero. Startup memory remains reserved until instance disposal.

Wire helpers require valid Canonical ABI memory. Generated standard Go map
bindings use the `cabi_export_realloc` and `cabi_import_realloc` entry points
to give each call its own incoming buffers. Regenerate the bindings for the
whole component together when updating this runtime. Exports in that component
copy their memory-backed arguments into Go storage, so callbacks can keep the
lifted values after the call. A Go panic during lifting releases the entire
batch, including values the decoder never visited. Result storage
stays local until lowering succeeds, then remains live until post-return.
A WebAssembly engine trap can bypass Go unwinding. The host controls instance
lifetime after such a trap.

## Memory Safety and Garbage Collection

Package `cm` and generated bindings from `wit-bindgen-go` may have compatibility issues with the Go garbage collector. This is due to the memory representation of `variant` and `result` types as tagged unions where a pointer shape may be occupied by a non-pointer value. In Go (but not TinyGo), the GC may detect and throw an error if it detects a non-pointer value in an area it expects to see a pointer. This is an area of active development.

## License

This project is licensed under the Apache 2.0 license with the LLVM exception. See [LICENSE](LICENSE) for more details.
