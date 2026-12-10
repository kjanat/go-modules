//go:build wasip1 && wasm && !tinygo && wasm32test

package wasm32

import (
	"math"
	"runtime"
)

// AllocationSnapshotForTest reports pending input and retained result allocations.
// Batches owned by individual wrappers are outside these tables.
func AllocationSnapshotForTest() (inputs, results int, inputBytes, resultBytes uint64) {
	resultAllocations.Lock()
	defer resultAllocations.Unlock()
	procPin()
	inputs = len(inputAllocations)
	for _, buf := range inputAllocations {
		inputBytes += uint64(len(buf))
	}
	for _, buf := range exportInputs.buffers {
		inputs++
		inputBytes += uint64(len(buf))
	}
	procUnpin()
	results = len(resultAllocations.arenas)
	for _, arena := range resultAllocations.arenas {
		for _, buf := range arena.buffers {
			resultBytes += uint64(len(buf))
		}
	}
	return inputs, results, inputBytes, resultBytes
}

// StressReallocForTest exercises the callback with live roots and GC pressure.
func StressReallocForTest() {
	checkRealloc(func(addr, oldSize, align, size uint32) uint32 {
		procPin()
		defer procUnpin()
		return reallocStartup(addr, oldSize, align, size)
	})
	checkRealloc(realloc)

	// Hold the result lock across a host-style allocation. The callback
	// must make progress while the ordinary Go goroutine holds that lock.
	locked, release := make(chan struct{}), make(chan struct{})
	unlocked := make(chan struct{})
	go func() {
		resultAllocations.Lock()
		close(locked)
		<-release
		resultAllocations.Unlock()
		close(unlocked)
	}()
	<-locked
	checkRealloc(realloc)
	close(release)
	<-unlocked

	var roots [1024]uint32
	for i := range roots {
		addr := realloc(0, 0, 8, 32<<10)
		Store(addr, uint32(i))
		roots[i] = addr
		if i%128 == 0 {
			runtime.GC()
		}
	}
	// Exercise result retention from another goroutine while reallocation
	// is active, including result-table growth.
	done := make(chan struct{})
	go func() {
		defer close(done)
		var results [1024]uint32
		for i := range results {
			arena := new(Arena)
			results[i] = arena.Allocate(128, 8)
			arena.RetainResult(results[i])
			runtime.Gosched()
		}
		for _, result := range results {
			ReleaseResult(result)
		}
	}()
	for i, addr := range roots {
		if Load[uint32](addr) != uint32(i) {
			panic("canonical input lost its backing buffer")
		}
		resized := realloc(addr, 32<<10, 8, 8)
		if Load[uint32](resized) != uint32(i) {
			panic("resizing canonical input under pressure lost data")
		}
		ReleaseInput(resized)
		runtime.Gosched()
	}
	<-done
}

func checkRealloc(resize func(addr, oldSize, align, size uint32) uint32) {
	first := resize(0, 0, 8, 8)
	Store(first, uint64(0x1122334455667788))
	grown := resize(first, 8, 16, 64)
	if grown%16 != 0 || Load[uint64](grown) != 0x1122334455667788 {
		panic("growing canonical input lost data or alignment")
	}
	shrunk := resize(grown, 64, 4, 4)
	if shrunk%4 != 0 || Load[uint32](shrunk) != 0x55667788 || resize(shrunk, 4, 4, 0) != 0 {
		panic("shrinking or freeing canonical input failed")
	}
}

// CheckWireBoundsForTest exercises rejection before an invalid address or tag
// can be used to load a value or write a case.
func CheckWireBoundsForTest() {
	arena := new(Arena)
	defer runtime.KeepAlive(arena)
	header := arena.Allocate(8, 4)
	Store(header, uint32(math.MaxUint32))
	Store(header+4, uint32(2))
	expectWirePanic("canonical ABI sequence exceeds memory32", func() {
		LoadSequence(header, 4, Load[uint32])
	})

	layout := Layout{
		Flat:   1,
		Fields: []Field{{Layout: &Layout{Flat: 1, Scalar: 1}}},
		Cases:  []Field{{}},
	}
	Store(header, byte(42))
	expectWirePanic("invalid canonical ABI variant tag", func() {
		layout.Unflatten(header, []uint64{1})
	})
	if Load[byte](header) != 42 {
		panic("invalid canonical tag changed memory")
	}
}

func expectWirePanic(want string, f func()) {
	defer func() {
		if recover() != want {
			panic("expected wire panic: " + want)
		}
	}()
	f()
}

// WatchExportBufferForTest allocates an input and observes when its Go root dies.
func WatchExportBufferForTest(collect chan<- struct{}) uint32 {
	addr := reallocExport(0, 0, 4, 96)
	watchBufferForTest(exportInputs.buffers[addr], collect)
	return addr
}

// WatchImportBufferForTest allocates a return buffer in the current import scope.
func WatchImportBufferForTest(collect chan<- struct{}) uint32 {
	if importInputs == nil {
		panic("generated import did not establish an input scope")
	}
	addr := reallocImport(0, 0, 4, 96)
	watchBufferForTest(importInputs.buffers[addr], collect)
	return addr
}

func watchBufferForTest(buf []byte, collect chan<- struct{}) {
	runtime.SetFinalizer(&buf[0], func(*byte) { collect <- struct{}{} })
}

// CheckEnclosingImportForTest verifies that run restores the enclosing scope and its data.
func CheckEnclosingImportForTest(run func()) {
	var outer Inputs
	previous := outer.BeginImport()
	defer EndImport(previous)
	defer outer.Release()
	unrelated := reallocImport(0, 0, 4, 96)
	Store(unrelated, uint32(42))
	run()
	if importInputs != &outer || len(outer.buffers) != 1 || Load[uint32](unrelated) != 42 {
		panic("generated import disturbed its enclosing scope")
	}
}

// CheckImportCleanupForTest simulates a panic halfway through lifting imported results.
func CheckImportCleanupForTest() {
	CheckEnclosingImportForTest(func() {
		var inputs Inputs
		expectWirePanic("canonical ABI sequence exceeds memory32", func() {
			defer inputs.Release()
			lowerImportForTest(&inputs)
			for addr := range inputs.buffers {
				LoadSequence(addr, 4, Load[uint32])
			}
		})
		if len(inputs.buffers) != 0 {
			panic("panicked import leaked inputs")
		}
	})
}

//go:nosplit
func lowerImportForTest(inputs *Inputs) {
	defer EndImport(inputs.BeginImport())
	for range 2 {
		addr := reallocImport(0, 0, 4, 96)
		Store(addr, uint32(math.MaxUint32))
		Store(addr+4, uint32(2))
	}
}
