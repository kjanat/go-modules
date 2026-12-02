//go:build wasip1 && wasm && !tinygo && wasm32test

package maps

import (
	"fmt"
	"math"
	"runtime"
	"strings"

	"github.com/kjanat/go-modules/cm"
	"github.com/kjanat/go-modules/cm/wasm32"
)

// CheckPanickedExportForTest drives the generated core wrapper directly so Go
// can catch each panic before it crosses the WebAssembly boundary.
func CheckPanickedExportForTest() {
	wasm32.CheckImportCleanupForTest()

	// A legacy export can hand an alias into user code. A subsequent
	// managed call must not collect the legacy buffer.
	legacyCollected := make(chan struct{}, 1)
	legacy := wasm32.WatchExportBufferForTest(legacyCollected)
	defer wasm32.ReleaseInput(legacy)
	for i, b := range []byte("legacy") {
		wasm32.Store(legacy+uint32(i), b)
	}
	wasmexport_LegacyString(cm.U32ToPointer[byte](legacy), 6)
	baselineInputs, _, baselineBytes, _ := wasm32.AllocationSnapshotForTest()
	if baselineInputs != 1 || baselineBytes == 0 {
		panic("legacy argument was not retained")
	}

	collected := make(chan struct{}, 2)
	first := wasm32.WatchExportBufferForTest(collected)
	later := wasm32.WatchExportBufferForTest(collected)
	expectExportPanic("canonical ABI sequence exceeds memory32", func() {
		// The first count overflows memory32. The second input is never read.
		wasmexport_RecordMap_memory32(first, math.MaxUint32, later, 1)
	})
	for attempt := 0; attempt < 20 && len(collected) < 2; attempt++ {
		runtime.GC()
		runtime.Gosched()
	}
	if len(collected) != 2 {
		panic("export argument buffers remained rooted after panic")
	}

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

	if in, out, inBytes, outBytes := wasm32.AllocationSnapshotForTest(); in != baselineInputs || out != 0 || inBytes != baselineBytes || outBytes != 0 {
		panic("failed export left canonical buffers rooted")
	}

	Exports.RecordMap = original
	addr := wasmexport_RecordMap_memory32(0, 0, 0, 0)
	wasmexport_RecordMap_memory32_post(addr)
	if len(legacyCollected) != 0 || wasm32.Load[byte](legacy) != 'l' {
		panic("managed export reclaimed a legacy buffer")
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
