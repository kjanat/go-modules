(module
  ;; Independent memory32 caller. The 17 flat arguments lower to one
  ;; pointer, and the u32 result stays direct.
  (import "foo:foo/maps" "wide-params" (func $wide-params (param i32) (result i32)))
  (memory (export "memory") 1)
  (data (i32.const 128) "x")
  (func (export "check") (result i32)
    ;; One map pair at 112: string pointer, string length, u32 value.
    i32.const 112
    i32.const 128
    i32.store
    i32.const 116
    i32.const 1
    i32.store
    i32.const 120
    i32.const 11
    i32.store

    ;; Indirect argument tuple at 16. The two one-byte fields share a
    ;; word and the first u32 following them starts at offset 16.
    i32.const 16
    i32.const 112
    i32.store
    i32.const 20
    i32.const 1
    i32.store
    i32.const 24
    f32.const 1.5
    f32.store
    i32.const 28
    i32.const -7
    i32.store8
    i32.const 29
    i32.const 5
    i32.store8

    i32.const 32 i32.const 1 i32.store
    i32.const 36 i32.const 2 i32.store
    i32.const 40 i32.const 3 i32.store
    i32.const 44 i32.const 4 i32.store
    i32.const 48 i32.const 5 i32.store
    i32.const 52 i32.const 6 i32.store
    i32.const 56 i32.const 7 i32.store
    i32.const 60 i32.const 8 i32.store
    i32.const 64 i32.const 9 i32.store
    i32.const 68 i32.const 10 i32.store
    i32.const 72 i32.const 11 i32.store
    i32.const 76 i32.const 12 i32.store
    i32.const 16
    call $wide-params))
