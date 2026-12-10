# Changelog

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

The `github.com/kjanat/go-modules/cm` module lives in [`cm/`](cm/) and has its own [changelog](cm/CHANGELOG.md).

## [Unreleased]

### Changed

- The formatter skips generated map bindings so CI can compare them byte for byte with the generator's output. `cm.New` and `cm.NewVariant` now group type parameters that share the `any` constraint.
- Close the embedded wasm-tools runtime before decoding WIT output, and clean up failed or panicking initialization.
- Copy and release memory-backed arguments for non-map exports in worlds with map bindings.
- Scope canonical input ownership to each generated standard Go map call, including cleanup when lifting panics. Custom `--cm` runtimes for these bindings must provide the new `wasm32.Inputs` helpers.
- Keep temporary wire buffers alive through the final read of direct results in generated standard Go map exports.
- Emit record JSON tags only for exported Go fields.

## [v0.12.0] - 2026-11-27

### Added

- Generate stock Go WASI bindings for WIT map imports and exports, including nested maps and maps in records, variants, and results.

### Changed

- Upgrade `github.com/kjanat/go-modules/cm` to v0.5.0 and regenerate bindings. Use the generated variant constructors and initialize map-bearing results with `SetOK` or `SetErr`. Custom `--cm` runtimes must provide `MapResult` and the `wasm32` subpackage.

## [v0.11.1] - 2026-11-24

### Added

- Release `wit-bindgen-go` binaries for Windows arm64 and for FreeBSD amd64, 386, and arm64.
- Each release carries `checksums.txt` and an SPDX SBOM. Each binary has build provenance and SBOM attestations. Verify a binary with `gh attestation verify <file> --repo kjanat/go-modules`.

### Changed

- Breaking for download scripts: release assets are bare binaries named `wit-bindgen-go-<os>-<arch>`, with `.exe` on Windows. Releases up to v0.11.0 shipped `wit-bindgen-go-<os>-<arch>.tgz`.
- Build the embedded wasm-tools guest with Rust nightly-2026-11-24.

## [v0.11.0] - 2026-11-24

### Added

- Read and print WIT map types.
- Generate Go bindings for WIT `map<K, V>` as `cm.Map[K, V]`. `Get`, `All`, `Len`, and `Map` resolve duplicate keys to the last value, as the WIT specification requires. Lowering passes every pair to the ABI.

### Changed

- Build the embedded wasm-tools guest with Rust nightly-2026-11-23 and cargo `trim-paths`. The guest contains no host file paths, and CI rebuilds it byte for byte.
- Breaking: generated code imports `github.com/kjanat/go-modules/cm` by default. That module aliases every `go.bytecodealliance.org/cm` type, and values pass between both import paths unchanged. Run `go get github.com/kjanat/go-modules/cm` in modules that build generated code. A package selected with `--cm` or `CMPackage` must provide `Map`, `LowerMap`, and `LiftMap` to build bindings that use WIT maps.

## [v0.10.0] — 2026-11-18

### Changed

- Require Go 1.27.0 throughout the repository, including the standalone `cm` module, and use Go 1.27.4 for development and CI.
- Update the OCI client to regclient v0.11.7, the CLI to urfave/cli v3.14.0, and the Go module and analysis libraries to x/mod v0.43.0 and x/tools v0.52.0.
- Move the embedded WIT parser to wasm-tools 1.263.0 with upstream's parser limits. Text WIT must use non-empty records, tuples, and flags, and resource methods cannot reuse their resource's name. Use parameterless/resultless functions for unit signatures and rename colliding methods. These changes can affect a component interface; regenerate both sides of a changed contract.
- Update the WIT test diff helper to go-diff v1.4.5.

## [v0.9.3] — 2026-11-18

### Fixed

- Close the embedded WIT runtime before decoding its JSON output. Context-aware WIT loads now observe cancellation during JSON reads and before returning the result, and preserve guest and cleanup diagnostics if cancellation arrives during runtime teardown.
- Preserve both cancellation and the underlying HTTP or short-read error when an OCI manifest or blob request is interrupted. CLI callers can match either with `errors.Is`.

## [v0.9.2] — 2026-11-18

### Added

- Use `LoadWITContext` and `DecodeWITContext` to cancel execution of the embedded `wasm-tools` guest. The CLI now passes its context through. Cold compilation and blocked reads are outside this cancellation boundary.

### Changed

- Run the embedded tool with `github.com/kjanat/wazero` v1.12.2.

### Fixed

- Bound parser nesting and binary section allocation without changing the WIT syntax accepted by `wasm-tools` 1.232.0. Check component section lengths before arithmetic can overflow on Wasm32.

## [v0.9.1] — 2026-11-02

### Changed

- Pin `github.com/kjanat/wazero` to the v1.11.1 tag.

## [v0.9.0] — 2026-11-02

### Changed

- Import the fork as `github.com/kjanat/go-modules` again. Versions published as `go-modules.kjanat.dev` keep their original module path. The separate `go.bytecodealliance.org/cm` module stays upstream.

## [v0.8.0] - 2026-10-24

### Changed

- Import the fork as `go-modules.kjanat.dev`. The separate `go.bytecodealliance.org/cm` module stays upstream.
- Require Go 1.27 and select toolchain Go 1.27.3.
- Restrict test workflow tokens to read-only repository contents.

### Fixed

- Resolve WIT paths and generated package paths correctly on Windows.
- Preserve canonical ABI allocation alignment on Go 1.26 and later.
- Update compress to 1.18.7, regclient to 0.11.5 and xz to 0.5.15 to address dependency vulnerabilities.

## [v0.7.0] — 2025-05-25

### Changed

- Removed remaining Go 1.22 support.

### Fixed

- [#306](https://github.com/bytecodealliance/go-modules/issues/306): do not emit incompatible version feature gates when serializing WIT. For example, if a world with version `0.1.0` *includes* a world from another package with a `@since(version = 0.2.0)` feature gate, then strip that feature gate when serializing to WIT if the version is greater than the world’s package version.
- [#350](https://github.com/bytecodealliance/go-modules/issues/350): correctly align `record` size to the highest alignment of its fields, per [specification](https://github.com/WebAssembly/component-model/blob/main/design/mvp/CanonicalABI.md#element-size).
- [#352](https://github.com/bytecodealliance/go-modules/issues/352): do not use `tuple` types as data shape for `variant` or `result` types, as they may contain a `bool` or not be packed.
- [#356](https://github.com/bytecodealliance/go-modules/issues/356): sort WIT packages topologically by dependency before matching WIT world when generating Go bindings. Warn if there is an ambiguous match.
- Updated package `cm` to [v0.3.0](https://github.com/bytecodealliance/go-modules/releases/tag/cm%2Fv0.3.0) with multiple fixes, including a breaking change to `cm.BoolResult`.

## [v0.6.2] — 2025-03-16

### Fixed

- Files generated by `wit-bindgen-go generate` no longer have the execute bit set.
- Updated package `cm` to [v0.2.2](https://github.com/bytecodealliance/go-modules/releases/tag/cm%2Fv0.2.2) with error handling fixes.

## [v0.6.1] — 2025-03-16

### Changed

- Updated package `cm` to [v0.2.1](https://github.com/bytecodealliance/go-modules/releases/tag/cm%2Fv0.2.1) with JSON fixes.

## [v0.6.0] — 2025-03-15

### Added

- Initial support for Component Model [async](https://github.com/WebAssembly/component-model/blob/main/design/mvp/Async.md) types `stream`, `future`, and `error-context`.
- Initial support for JSON serialization of WIT `list`, `enum`, and `record` types.
- [`wasm-tools`](https://crates.io/crates/wasm-tools) is now vendored as a WebAssembly module, executed using [Wazero](https://wazero.io/). This allows package `wit` and `wit-bindgen-go` to run on any supported platform without needing to separately install `wasm-tools`.

### Changed

- Breaking: generated `*.wasm.go` files will now have correct WIT kebab-case base name. Interfaces or worlds with `-` in their name will require removal of the previous `*.wasm.go` files.
- Breaking: upgraded to `wasm-tools` [v1.227.1](https://github.com/bytecodealliance/wasm-tools/releases/tag/v1.227.1), which [removes support](https://github.com/bytecodealliance/wasm-tools/pull/2050) for multiple return values and flags with > 32 values. To ease migration, this package will continue to support JSON generated by `wasm-tools` v1.225.0 and earlier.
- Dropped support for TinyGo v0.32.0 and v0.33.0.
- Added support for Go 1.24 and dropped support for Go 1.22.

### Fixed

- [#281](https://github.com/bytecodealliance/go-modules/issues/281): errors from internal `wasm-tools` calls are no longer silently ignored. This required fixing a number of related issues, including synthetic world packages for Component Model metadata generation, WIT generation, and WIT keyword escaping in WIT package or interface names.
- [#284](https://github.com/bytecodealliance/go-modules/issues/284): do not use `bool` for `variant` or `result` GC shapes. TinyGo returns `result` and `variant` values with `bool` as 0 or 1, which breaks the memory representation of tagged unions (variants).
- [#288](https://github.com/bytecodealliance/go-modules/issues/288): correctly report the `wasm32` ABI alignment of `list<T>` as 4, rather than 8.
- [#306](https://github.com/bytecodealliance/go-modules/issues/306): run `wasm-tools` with the `--all-features` argument so feature-gated WIT is correctly found when synthesizing Component Model metadata for a Go package.

## [v0.5.0] — 2024-12-14

### Changed

- Breaking: package [`cm`](https://pkg.go.dev/go.bytecodealliance.org/cm) is now a separate [module](https://go.dev/ref/mod). This change was made in order to minimize the runtime dependencies of programs that depend on package `cm` but not the rest of the packages in this module. To update your code that depends on package `cm`, run `go get -u go.bytecodealliance.org/...`.

### Fixed

- [#264](https://github.com/bytecodealliance/go-modules/issues/264): fix lowering for imported functions that return named `bool` types.

## [v0.4.1] — 2024-12-09

### Added

- `wit-bindgen-go wit` now accepts an `--interface` argument in the form of `monotonic-clock`, `wasi:clocks/monotonic-clock`, or `wasi:clocks/monotonic-clock@0.2.0`. This filters the serialized WIT to a specific interface and the other interface(s) it references. This can be used to generate focused WIT with a minimal set of dependencies, and can be combined with the `--world` argument to filter serialized WIT to the intersection of a specific world and interface.

### Changed

- Breaking: package `wit` no longer interprets `-` to read from stdin when loading JSON or WIT using `wit.LoadJSON` or `wit.LoadWIT`. Use `wit.DecodeJSON` or `wit.DecodeWIT` to read JSON or WIT from an `io.Reader`.
- Breaking: `wit.ParseWIT` has been removed. Use `wit.DecodeWIT(bytes.NewReader(b))` instead.

### Fixed

- [#240](https://github.com/bytecodealliance/go-modules/issues/240): correctly handle cyclical data structures when generating variant lowering code.

## [v0.4.0] — 2024-11-05

This module has been renamed. Going forward, please use `go.bytecodealliance.org` instead of `github.com/bytecodealliance/wasm-tools-go`.

## [v0.3.1] — 2024-11-01

### Added

- `wit-bindgen-go` now accepts arguments that control the level of logging output on stderr. Verbose mode (`-v` or `--verbose`) will print informational log lines, warnings, and errors. Debug mode (`-vv` or `--debug`) will emit finer-grained debugging information. By default, `wit-bindgen-go` will print warnings or errors.
- New method `(cm.Result).Result() (ok OK, err Err, isErr bool)` added to streamline common patterns using `result` types. It has a value receiver, allowing it to be chained off a function call that returns a `Result`, eliminating the need to declare a temporary variable. For example: `stream, err, isErr := stream.BlockingRead(n)`

### Fixed

- [#215](https://github.com/bytecodealliance/go-modules/issues/215): generate variant accessor methods with the correct scope for Go names.

### New Contributors

- [@vados-cosmonic](https://github.com/vados-cosmonic): [#212](https://github.com/bytecodealliance/go-modules/issues/212) and [#214](https://github.com/bytecodealliance/go-modules/pull/214) — verbose logging controls in `wit-bindgen-go`.

## [v0.3.0] — 2024-10-11

### Added

- Go [type aliases](https://go.dev/ref/spec#Alias_declarations) are now generated for each WIT type alias (`type foo = bar`). Deep chains of type aliases (`type b = a; type c = b;`) are fully supported. Generated documentation now reflects whether a type is an alias. Fixes [#204](https://github.com/bytecodealliance/go-modules/issues/204).
- `go:wasmimport` and `go:wasmexport` functions are now generated in a separate `.wasm.go` file. This helps enable testing or use of generated packages outside of WebAssembly.
- `wit-bindgen-go generate` now generates a WIT file for each WIT world in its corresponding Go package directory. For example the `wasi:http/proxy` world would generate `wasi/http/proxy/proxy.wit`.
- `wit-bindgen-go wit` now accepts a `--world` argument in the form of `imports`, `wasi:clocks/imports`, or `wasi:clocks/imports@0.2.0`. This filters the serialized WIT to a specific world and interfaces it references. This can be used to generate focused WIT for a specific world with a minimal set of dependencies.

### Changed

- Method `wit.(*Package).WIT()` now interprets the non-empty string `name` argument as signal to render in single-file, multi-package braced form.
- `wit.(*Resolve).WIT()` and `wit.(*Package).WIT()` now accept a `*wit.World` as context to filter serialized WIT to a specific world.
- Packages are now sorted topologically by dependency in generated WIT files. For example, `wasi:cli` would be followed by its dependencies like `wasi:io`, `wasi:filesystem`, or `wasi:random`.

## [v0.2.4] — 2024-10-06

### Added

- Generated variant shape types (`...Shape`) now include [`structs.HostLayout`](https://github.com/golang/go/issues/66984).

## [v0.2.3] — 2024-10-05

### Added

- `wit-bindgen-go generate` now accepts a remote registry reference to pull down a WIT package and generate the Go code. Example: `wit-bindgen-go generate ghcr.io/webassembly/wasi/http:0.2.0`.

### Changed

- `cm.List` now stores list length as a `uintptr`, permitted by the [Go wasm types proposal](https://github.com/golang/go/issues/66984). It was previously a `uint`, which was removed from the list of permitted types. There should be no change in the memory layout in TinyGo `GOARCH=wasm` or Go `GOARCH=wasm32` using 32-bit pointers.
- The helper functions `cm.NewList`, `cm.LiftList`, and `cm.LiftString` now accept any integer type for `len`, defined as `cm.AnyInteger`.
- `cm.Option[T].Value()` method now value receiver (not pointer receiver), so it can be chained.

## [v0.2.2] — 2024-10-03

### Added

- All `struct` types in package `cm` now include `structs.HostLayout` on Go 1.23 or later.
- Added type constraints `AnyList`, `AnyResult`, and `AnyVariant` in package `cm` to constrain generic functions accepting any of those types.
- Variant types now implement `fmt.Stringer`, with a `String` method. Breaking: variant cases named `string` map to `String_` in Go.
- `cm.Option[T]` types now have a `Value()` convenience method that returns the zero value for `T` if the option represents the none case. For example, this simplifies getting an empty string or slice from `option<string>` or `option<list<T>>`, respectively.
- Added a release workflow to publish tagged releases to GitHub.

### Fixed

- `wit-bindgen-go --version` now displays the version without empty `()`.

## [v0.2.1] — 2024-09-26

### Added

- Generated structs and structs in package `cm` now include a [`HostLayout` field](https://github.com/golang/go/issues/66408) in order to conform with the [relaxed types proposal](https://github.com/golang/go/issues/66984) for `GOARCH=wasm32`. The `cm.HostLayout` type is an alias for `structs.HostLayout` on Go 1.23 or later, and a polyfill for Go 1.22 or earlier.
- [#163](https://github.com/bytecodealliance/go-modules/issues/163): added `cm.F32ToU64()` and `cm.U64ToF32()` for flattening `f32` and `u64` types in the Canonical ABI.
- Test data from [bytecodealliance/wit-bindgen/tests/codegen](https://github.com/bytecodealliance/wit-bindgen/tree/main/tests/codegen).

### Fixed

- [#159](https://github.com/bytecodealliance/go-modules/pull/159): correctly escape all WIT keywords, including when used in package names.
- [#160](https://github.com/bytecodealliance/go-modules/issues/160): fixed the use of Go reserved keywords in function returns as result types.
- [#161](https://github.com/bytecodealliance/go-modules/issues/161): correctly handle `constructor` as a WIT keyword in wit.
- [#165](https://github.com/bytecodealliance/go-modules/issues/165): fixed use of imported types in exported functions.
- [#167](https://github.com/bytecodealliance/go-modules/issues/167): fixed a logic flaw in `TestHasBorrow`.
- [#170](https://github.com/bytecodealliance/go-modules/issues/170): resolve implied names for interface imports and exports in a world.
- [#175](https://github.com/bytecodealliance/go-modules/issues/175): generated correct symbol names for imported and exported functions in worlds (`$root`) or interfaces declared inline in worlds.

## [v0.2.0] — 2024-09-05

**This project has moved!** `wasm-tools-go` is now an official [Bytecode Alliance](https://github.com/bytecodealliance) project.

Going forward, please update your Go imports from `github.com/ydnar/wasm-tools-go` to `github.com/bytecodealliance/wasm-tools-go`. Thanks to [@ricochet](https://github.com/ricochet), [@mossaka](https://github.com/mossaka), [@lxfontes](https://github.com/lxfontes), and others for their help making this possible.

### Changed

- Added support for `@deprecated` directive implemented in [`wasm-tools#1687`](https://github.com/bytecodealliance/wasm-tools/pull/1687).
- Removed support for `@since` feature gating implemented in [`wasm-tools#1741`](https://github.com/bytecodealliance/wasm-tools/pull/1741).

### Fixed

- [#151](https://github.com/bytecodealliance/go-modules/issues/151): backport support for JSON generated by `wasm-tools` prior to v1.209.0, which added `@since` and `@unstable` feature gates.

## [v0.1.5] — 2024-08-23

### Added

- `wit-bindgen-go --version` now reports the module version and git revision of the `wit-bindgen-go` command.

### Changed

- Omit the default `//go:build !wasip1` build tags from generated Go files. This enables `wit-bindgen-go` to target `GOOS=wasip1` (fixes [#147](https://github.com/bytecodealliance/go-modules/issues/147)).
- Package `wit` now serializes multi-package WIT files with an un-nested “root” package. See [WebAssembly/component-model#380](https://github.com/WebAssembly/component-model/pull/380) and [bytecodealliance/wasm-tools#1700](https://github.com/bytecodealliance/wasm-tools/pull/1700).

## [v0.1.4] — 2024-07-16

### Added

- `wit-bindgen-go generate` now accepts a `--cm` option to specify the Go import path to package `cm`. Used for custom or internal implementations of package `cm`. Defaults to `github.com/bytecodealliance/wasm-tools-go/cm`.
- `Tuple9`...`Tuple16` types in package `cm` to align with [component-model#373](https://github.com/WebAssembly/component-model/issues/373). Tuples with 9 to 16 types will no longer generate inline `struct` types.
- Documentation for Canonical ABI lift and lower helper functions in package `cm`.

### Changed

- Removed outdated documentation in [design](./design/README.md).

## [v0.1.3] — 2024-07-08

### Added

- [#128](https://github.com/bytecodealliance/go-modules/pull/128): implemented `String` method for `enum` types ([@rajatjindal](https://github.com/rajatjindal)).

### Fixed

- [#130](https://github.com/bytecodealliance/go-modules/issues/130): anonymous `tuple` types now correctly have exported Go struct fields.
- [#129](https://github.com/bytecodealliance/go-modules/issues/129): correctly handle zero-length `tuple` and `record` types, represented as `struct{}`.

## [v0.1.2] — 2024-07-05

### Added

- Canonical ABI lifting code for `flags` and `variant` types.
- Lifting code for `result` and `variant` will now panic if caller passes an invalid case.
- Additional test coverage for `variant` and `flags` cases.

### Removed

- Package `cm`: Removed unused functions `Reinterpret2`, `LowerResult`, `LowerBool`, `BoolToU64`, `S64ToF64`.
- Package `cm`: Removed unused experimental `flags` implementation behind a build tag.

### Fixed

- Lifting code for `result` with no error type will now correctly set `IsErr`.

## [v0.1.1] — 2024-07-04

This release changes the memory layout of `variant` and `result` types to permit passing these types on the stack safely. This required breaking changes to package `cm`, detailed below, as well as slightly more verbose type signatures for WIT functions that return a typed `result`.

### Breaking Changes

- Type `cm.Result` is now `cm.BoolResult`.
- Types `cm.OKResult` and `cm.ErrResult` have been removed, replaced with a more generalized `cm.Result[Shape, OK, Err]` type.

### Added

- WIT labels with uppercase acronyms or [initialisms](https://go.dev/wiki/CodeReviewComments#initialisms) are now preserved in Go form. For example, the WIT name `time-EOD` will result in the Go name `TimeEOD`.
- `OK` is now a predefined initialism. For example, the WIT name `state-ok` would previously translate into the Go name `StateOk` instead of the idiomatic `StateOK`.

### Fixed

- [#95](https://github.com/bytecodealliance/go-modules/issues/95): `wit-bindgen-go` now correctly generates packed `data` shape types for `variant` and `result` types.
- Fixed swapped `Shape` and `Align` type parameters in the functions `cm.New` and `cm.Case` for manipulating `variant` types.
- Variant validation now correctly reports `variant` instead of `result` in panic messages.

## [v0.1.0] — 2024-07-04

Initial version, supporting [TinyGo](https://tinygo.org/) + [WASI](https://wasi.dev) 0.2 (WASI Preview 2).

### Known Issues

- [#95](https://github.com/bytecodealliance/go-modules/issues/95): `variant` and `result` types without fully-packed `data` shape types will not correctly represent all associated types.
- [#111](https://github.com/bytecodealliance/go-modules/issues/111): `flags` types with > 32 labels are not correctly supported. See [component-model#370](https://github.com/WebAssembly/component-model/issues/370) and [wasm-tools#1635](https://github.com/bytecodealliance/wasm-tools/pull/1635) for more information.
- [#118](https://github.com/bytecodealliance/go-modules/issues/118): Canonial ABI [post-return](https://github.com/WebAssembly/component-model/blob/main/design/mvp/CanonicalABI.md#canon-lift) functions to clean up allocations are not currently generated.
- Because Go does not have a native tagged union type, pointers represented in `variant` and `result` types may not be visible to the garbage collector and may be freed while still in use.
- Support for mainline [Go](https://go.dev/).

[Unreleased]: https://github.com/kjanat/go-modules/compare/v0.12.0...HEAD
[v0.12.0]: https://github.com/kjanat/go-modules/compare/v0.11.1...v0.12.0
[v0.11.1]: https://github.com/kjanat/go-modules/compare/v0.11.0...v0.11.1
[v0.11.0]: https://github.com/kjanat/go-modules/compare/v0.10.0...v0.11.0
[v0.10.0]: https://github.com/kjanat/go-modules/compare/v0.9.3...v0.10.0
[v0.9.3]: https://github.com/kjanat/go-modules/compare/v0.9.2...v0.9.3
[v0.9.2]: https://github.com/kjanat/go-modules/compare/v0.9.1...v0.9.2
[v0.9.1]: https://github.com/kjanat/go-modules/compare/v0.9.0...v0.9.1
[v0.9.0]: https://github.com/kjanat/go-modules/compare/v0.8.0...v0.9.0
[v0.7.0]: https://github.com/bytecodealliance/go-modules/compare/v0.6.2..v0.7.0
[v0.6.2]: https://github.com/bytecodealliance/go-modules/compare/v0.6.1..v0.6.2
[v0.6.1]: https://github.com/bytecodealliance/go-modules/compare/v0.6.0..v0.6.1
[v0.6.0]: https://github.com/bytecodealliance/go-modules/compare/v0.5.0..v0.6.0
[v0.5.0]: https://github.com/bytecodealliance/go-modules/compare/v0.4.1..v0.5.0
[v0.4.1]: https://github.com/bytecodealliance/go-modules/compare/v0.4.0..v0.4.1
[v0.4.0]: https://github.com/bytecodealliance/go-modules/compare/v0.3.1..v0.4.0
[v0.3.1]: https://github.com/bytecodealliance/go-modules/compare/v0.3.0..v0.3.1
[v0.3.0]: https://github.com/bytecodealliance/go-modules/compare/v0.2.4..v0.3.0
[v0.2.4]: https://github.com/bytecodealliance/go-modules/compare/v0.2.3..v0.2.4
[v0.2.3]: https://github.com/bytecodealliance/go-modules/compare/v0.2.2..v0.2.3
[v0.2.2]: https://github.com/bytecodealliance/go-modules/compare/v0.2.1..v0.2.2
[v0.2.1]: https://github.com/bytecodealliance/go-modules/compare/v0.2.0...v0.2.1
[v0.2.0]: https://github.com/bytecodealliance/go-modules/compare/v0.1.5...v0.2.0
[v0.1.5]: https://github.com/bytecodealliance/go-modules/compare/v0.1.4...v0.1.5
[v0.1.4]: https://github.com/bytecodealliance/go-modules/compare/v0.1.3...v0.1.4
[v0.1.3]: https://github.com/bytecodealliance/go-modules/compare/v0.1.2...v0.1.3
[v0.1.2]: https://github.com/bytecodealliance/go-modules/compare/v0.1.1...v0.1.2
[v0.1.1]: https://github.com/bytecodealliance/go-modules/compare/v0.1.0...v0.1.1
[v0.1.0]: https://github.com/bytecodealliance/go-modules/tree/v0.1.0
