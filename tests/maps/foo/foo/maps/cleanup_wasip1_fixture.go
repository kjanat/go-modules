//go:build wasip1 && wasm && !tinygo && wasm32test

package maps

import (
	"fmt"
	"math"
	"runtime"
	"strings"
	"time"

	"github.com/kjanat/go-modules/cm"
	"github.com/kjanat/go-modules/cm/wasm32"
)

// CheckPanickedExportForTest drives the generated core wrapper directly so Go
// can catch each panic before it crosses the WebAssembly boundary.
func CheckPanickedExportForTest() {
	wasm32.CheckImportCleanupForTest()

	checkNonMapExportCleanup()

	collected := make(chan struct{}, 2)
	first := wasm32.WatchExportBufferForTest(collected)
	later := wasm32.WatchExportBufferForTest(collected)
	expectExportPanic("canonical ABI sequence exceeds memory32", func() {
		// The first count overflows memory32. The second input is never read.
		wasmexport_RecordMap_memory32(first, math.MaxUint32, later, 1)
	})
	waitForBufferFinalizers(collected, "export argument buffers remained rooted after panic")

	original := Exports.RecordMap
	defer func() { Exports.RecordMap = original }()
	Exports.RecordMap = func(Config) Config { panic("user callback failed") }
	expectExportPanic("user callback failed", func() { wasmexport_RecordMap_memory32(0, 0, 0, 0) })
	Exports.RecordMap = func(Config) Config {
		return Config{
			Labels: cm.ToMap(map[string]string{"nested": "already lowered"}),
			Counts: cm.LiftMap[Names]((*cm.Tuple[string, uint32])(nil), 1),
		}
	}
	expectExportPanic("unsafe.Slice", func() { wasmexport_RecordMap_memory32(0, 0, 0, 0) })

	if in, out, inBytes, outBytes := wasm32.AllocationSnapshotForTest(); in != 0 || out != 0 || inBytes != 0 || outBytes != 0 {
		panic("failed export left canonical buffers rooted")
	}

	Exports.RecordMap = original
	addr := wasmexport_RecordMap_memory32(0, 0, 0, 0)
	wasmexport_RecordMap_memory32_post(addr)
}

// Exercise a non-map export sharing the map world's allocator. Its callback
// keeps a nested string after returning, and the host keeps the result until
// post-return.
func checkNonMapExportCleanup() {
	original := Exports.LegacyStrings
	defer func() { Exports.LegacyStrings = original }()
	var retained string
	Exports.LegacyStrings = func(x cm.List[string]) cm.List[string] {
		retained = x.Slice()[0]
		return x
	}

	for range 8 {
		collected := make(chan struct{}, 2)
		header := wasm32.WatchExportBufferForTest(collected)
		data := wasm32.WatchExportBufferForTest(collected)
		wasm32.Store(header, data)
		wasm32.Store(header+4, uint32(len("nested")))
		for i, b := range []byte("nested") {
			wasm32.Store(data+uint32(i), b)
		}
		result := wasmexport_LegacyStrings_memory32(header, 1)
		waitForBufferFinalizers(collected, "non-map argument buffers remained rooted")
		if retained != "nested" {
			panic("saved non-map argument changed after its wire buffers were collected")
		}
		if value := wasm32.LoadString(wasm32.Load[uint32](result)); value != "nested" {
			panic("non-map result lost its backing data before post-return")
		}
		wasmexport_LegacyStrings_memory32_post(result)
		if in, out, bytesIn, bytesOut := wasm32.AllocationSnapshotForTest(); in != 0 || out != 0 || bytesIn != 0 || bytesOut != 0 {
			panic("non-map export left canonical buffers rooted")
		}
	}
}

func waitForBufferFinalizers(collected <-chan struct{}, failure string) {
	deadline := time.NewTimer(2 * time.Second)
	defer deadline.Stop()
	retry := time.NewTicker(10 * time.Millisecond)
	defer retry.Stop()

	runtime.GC()
	for received := 0; received < 2; {
		select {
		case <-collected:
			received++
		case <-retry.C:
			runtime.GC()
		case <-deadline.C:
			panic(fmt.Sprintf("%s: received %d of 2 finalizer notifications", failure, received))
		}
	}
}

func expectExportPanic(want string, f func()) {
	defer func() {
		if got := recover(); got == nil || !strings.Contains(fmt.Sprint(got), want) {
			panic(fmt.Sprintf("generated export panic = %v, want %q", got, want))
		}
	}()
	f()
}
