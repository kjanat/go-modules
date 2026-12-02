# Changelog

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Add `cm.MapOK`, `cm.MapErr`, and `cm.MapResultPointer` for portable construction and generic handling of map-bearing results.

### Changed

- Avoid lock contention in the standard Go map allocator and preserve bytes on startup reallocation.
- Track canonical input buffers per call so Go panic unwinding releases even unvisited input.
- Reject invalid variant tags and sequence spans that exceed memory32.

## [v0.5.0] - 2026-11-27

### Added

- `MapResult` stores map-bearing result cases in typed fields on stock Go WASI so the garbage collector can trace their payloads.
- The `cm/wasm32` package lets generated bindings convert Go values to and from the memory32 Canonical ABI and retain exported results until post-return.

## [v0.4.0] - 2026-11-24

### Added

- Module `github.com/kjanat/go-modules/cm`. Its types are aliases of the `go.bytecodealliance.org/cm` v0.3.0 types, and its functions call the upstream functions.
- `Map[K, V]` represents WIT `map<K, V>` with the memory layout of `List[Tuple[K, V]]`. `Get`, `All`, `Len`, and `Map` resolve duplicate keys to the last value. `ToMap` builds a `Map` from a Go map.
- `LowerMap` and `LiftMap` convert a `Map` to and from its ABI pointer and pair count.
- `Map` marshals to and from a JSON object through `encoding/json/v2`. Caller options apply to its values, and the caller's decoder decides whether duplicate names are allowed.

[Unreleased]: https://github.com/kjanat/go-modules/compare/cm/v0.5.0...HEAD
[v0.5.0]: https://github.com/kjanat/go-modules/compare/cm/v0.4.0...cm/v0.5.0
[v0.4.0]: https://github.com/kjanat/go-modules/tree/cm/v0.4.0
