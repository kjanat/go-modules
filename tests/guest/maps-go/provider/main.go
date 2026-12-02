//go:build wasip1 && wasm && !tinygo && wasm32test

package main

import (
	"runtime"
	"sync"

	"github.com/kjanat/go-modules/cm"
	"github.com/kjanat/go-modules/cm/wasm32"
	"tests/maps/foo/foo/maps"
)

func init() {
	checkRecovery := sync.OnceFunc(maps.CheckPanickedExportForTest)
	maps.Exports.AllocationsBalanced = func() bool {
		checkRecovery()
		return allocationsBalanced()
	}
	maps.Exports.LegacyString = func(s string) {
		if s != "legacy" {
			panic("bad legacy input")
		}
	}
	maps.Exports.WideParams = func(x maps.Names, factor float32, offset int8, access maps.Rights,
		a, b, c, d, e, f, g, h, i, j, k, l uint32) uint32 {
		if value, ok := x.Get("x"); !ok || value != 11 || factor != 1.5 || offset != -7 ||
			access != maps.RightsRead|maps.RightsExecute ||
			[12]uint32{a, b, c, d, e, f, g, h, i, j, k, l} != [12]uint32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12} {
			panic("incorrect indirect arguments")
		}
		return 42
	}
	maps.Exports.NamedRoundtrip = func(x maps.Names) maps.Names {
		n, ok := x.Get("x")
		if !ok {
			panic("missing x")
		}
		return maps.Names(cm.ToMap(map[string]uint32{"x": n}))
	}
	maps.Exports.RecordMap = func(x maps.Config) maps.Config { return x }
	maps.Exports.VariantMap = func(x maps.Entry) maps.Entry {
		if tags := x.Tags(); tags != nil {
			assertLiveMap(x, *tags)
		}
		return x
	}
	maps.Exports.OptionMap = func(x cm.Option[cm.Map[bool, string]]) cm.Option[cm.Map[uint16, int8]] {
		if v := x.Some(); v != nil {
			if s, _ := v.Get(true); s == "in" {
				return cm.Some(cm.ToMap(map[uint16]int8{4: -3}))
			}
		}
		return cm.None[cm.Map[uint16, int8]]()
	}
	maps.Exports.ResultMap = func() cm.MapResult[cm.Map[int16, uint8], cm.Map[int16, uint8], cm.Map[int32, string]] {
		var outcome cm.MapResult[cm.Map[int16, uint8], cm.Map[int16, uint8], cm.Map[int32, string]]
		outcome.SetErr(cm.ToMap(map[int32]string{-7: "out"}))
		return outcome
	}
	maps.Exports.MixedResultRoundtrip = func(x maps.MixedResult) maps.MixedResult {
		if entries := x.Err(); entries != nil {
			assertLiveMap(x, *entries)
		}
		return x
	}
	maps.Exports.Nested = func(x cm.Map[string, cm.Map[uint8, float64]]) cm.Map[int64, maps.Names] {
		inner, _ := x.Get("in")
		n, _ := inner.Get(3)
		return cm.ToMap(map[int64]maps.Names{-5: maps.Names(cm.ToMap(map[string]uint32{"out": uint32(n)}))})
	}
	maps.Exports.SameRoundtrip = func(x maps.Same) maps.Same { return x }
	maps.Exports.AnonymousRet = func() cm.Map[rune, bool] { return cm.ToMap(map[rune]bool{'z': true}) }
	maps.Exports.AnonymousParam = func(x cm.Map[string, uint64]) {
		if !allocationsBalanced() {
			panic("decoded input still rooted on entry to user code")
		}
		if v, _ := x.Get("key"); v != 100 {
			panic("intentional user trap after input reclamation")
		}
	}
}

//go:noinline
func finalizeEntries[K comparable, V any](m cm.Map[K, V], done chan struct{}) {
	entries, _ := cm.LowerMap[cm.Tuple[K, V]](m)
	runtime.SetFinalizer(entries, func(*cm.Tuple[K, V]) { close(done) })
}

func assertLiveMap[T any, K comparable, V any](x T, m cm.Map[K, V]) {
	done := make(chan struct{})
	finalizeEntries(m, done)
	for range 10 {
		runtime.GC()
		runtime.Gosched()
		select {
		case <-done:
			panic("live variant or result lost its map backing allocation")
		default:
		}
	}
	runtime.KeepAlive(x)
}

func main() {}

func allocationsBalanced() bool {
	in, out, inBytes, outBytes := wasm32.AllocationSnapshotForTest()
	return in == 0 && out == 0 && inBytes == 0 && outBytes == 0
}
