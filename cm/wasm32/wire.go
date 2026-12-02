//go:build wasip1 && wasm && !tinygo

// Package wasm32 converts between standard Go values and the memory32
// Canonical ABI. It is used by generated bindings. Wire helpers assume valid
// canonical memory, including live in-bounds addresses, the correct layout
// and alignment, and enough space for every load or store.
package wasm32

import (
	"math"
	"sync"
	"unsafe"

	"github.com/kjanat/go-modules/cm"
)

// Arena keeps pointer-free canonical memory and any allocations referenced
// from it alive together.
type Arena struct {
	buffers [][]byte
}

func (a *Arena) Allocate(size, align uint32) uint32 {
	buf, addr := allocate(size, align)
	a.buffers = append(a.buffers, buf)
	return addr
}

func allocate(size, align uint32) ([]byte, uint32) {
	buf := make([]byte, uint64(max(size, 1))+uint64(align)-1)
	base := uintptr(unsafe.Pointer(unsafe.SliceData(buf)))
	addr := (base + uintptr(align) - 1) &^ (uintptr(align) - 1)
	if addr+uintptr(size) > math.MaxUint32 {
		panic("canonical ABI allocation exceeds memory32")
	}
	return buf, uint32(addr)
}

func Load[T any](addr uint32) T         { return *cm.U32ToPointer[T](addr) }
func Store[T any](addr uint32, value T) { *cm.U32ToPointer[T](addr) = value }

// The wasip1 guest has a single Wasm thread. Pin every input-table access
// so the allocator cannot contend with a goroutine that releases input.
// Result retention can allocate normally and has a separate lock that
// cabi_realloc never takes.
var inputAllocations = make(map[uint32][]byte)

// Inputs owns allocations supplied by the canonical ABI while lowering one
// call into Go. Lift copies the data into Go values before releasing the batch.
type Inputs struct {
	buffers map[uint32][]byte
}

var exportInputs Inputs
var importInputs *Inputs

// TakeExportInputs transfers the pending export allocations to the wrapper
// before it lifts any argument. The synchronous Canonical ABI lowers all of
// this export's arguments before entering the wrapper.
func TakeExportInputs() Inputs {
	procPin()
	inputs := exportInputs
	exportInputs = Inputs{}
	procUnpin()
	return inputs
}

// PreserveLegacyExportInputs keeps roots for legacy bindings in a mixed
// world. Those bindings can alias canonical storage in the lifted Go value.
func PreserveLegacyExportInputs() {
	inputs := TakeExportInputs()
	procPin()
	defer procUnpin()
	for addr, buf := range inputs.buffers {
		inputAllocations[addr] = buf
	}
}

// BeginImport records allocations made while a synchronous core import
// lowers its return values. Use it in a nosplit thunk around the raw import.
//
//go:nosplit
func (i *Inputs) BeginImport() *Inputs {
	previous := importInputs
	importInputs = i
	return previous
}

// EndImport restores any enclosing import's allocation scope.
//
//go:nosplit
func EndImport(previous *Inputs) {
	importInputs = previous
}

// Release drops the batch, including inputs the decoder has yet to visit.
func (i *Inputs) Release() { i.buffers = nil }

var resultAllocations = struct {
	sync.Mutex
	arenas map[uint32]*Arena
}{arenas: make(map[uint32]*Arena)}

var runtimeReady bool

func init() { runtimeReady = true }

// The WASI adapter can request its state while the Go runtime is starting.
// Reserve that memory through the runtime's linear-memory allocator.
//
//go:linkname sbrk runtime.sbrk
func sbrk(size uintptr) unsafe.Pointer

//go:linkname procPin runtime.procPin
func procPin() int

//go:linkname procUnpin runtime.procUnpin
func procUnpin()

//go:wasmimport wasi_snapshot_preview1 adapter_monotonic_clock_set_paused
func setMonotonicClockPaused(paused bool)

//go:wasmexport cabi_realloc
func realloc(addr, oldSize, align, size uint32) uint32 {
	if !runtimeReady {
		return reallocStartup(addr, oldSize, align, size)
	}
	return reallocInput(&inputAllocations, addr, oldSize, align, size)
}

//go:wasmexport cabi_export_realloc
func reallocExport(addr, oldSize, align, size uint32) uint32 {
	if !runtimeReady {
		return reallocStartup(addr, oldSize, align, size)
	}
	return reallocInput(&exportInputs.buffers, addr, oldSize, align, size)
}

//go:wasmexport cabi_import_realloc
//go:nosplit
func reallocImport(addr, oldSize, align, size uint32) uint32 {
	if !runtimeReady {
		return reallocStartup(addr, oldSize, align, size)
	}
	if importInputs != nil {
		return reallocInput(&importInputs.buffers, addr, oldSize, align, size)
	}
	return reallocInput(&inputAllocations, addr, oldSize, align, size)
}

//go:nosplit
func reallocInput(buffers *map[uint32][]byte, addr, oldSize, align, size uint32) uint32 {
	// The canonical ABI prohibits reentering the component while realloc
	// runs. Prevent GC assistance and service clock reads in the adapter.
	procPin()
	defer procUnpin()
	setMonotonicClockPaused(true)
	defer setMonotonicClockPaused(false)
	if size == 0 {
		delete(*buffers, addr)
		return 0
	}
	buf, next := allocate(size, align)
	copyReallocation(next, addr, min(oldSize, size))
	delete(*buffers, addr)
	if *buffers == nil {
		*buffers = make(map[uint32][]byte)
	}
	(*buffers)[next] = buf
	return next
}

// The startup region is monotonic and stays reserved for the lifetime of the
// instance. Even before Go's heap is ready, resizing must preserve bytes and
// a zero-size request must return zero.
func reallocStartup(addr, oldSize, align, size uint32) uint32 {
	if size == 0 {
		return 0
	}
	ptr := uintptr(sbrk(uintptr(size) + uintptr(align) - 1))
	if ptr == 0 {
		return 0
	}
	next := uint32((ptr + uintptr(align) - 1) &^ (uintptr(align) - 1))
	copyReallocation(next, addr, min(oldSize, size))
	return next
}

func copyReallocation(next, addr, size uint32) {
	if addr != 0 && size != 0 {
		copy(unsafe.Slice(cm.U32ToPointer[byte](next), size),
			unsafe.Slice(cm.U32ToPointer[byte](addr), size))
	}
}

// ReleaseInput drops the host allocation after it has been decoded.
// Empty and untracked addresses have no allocation to release.
func ReleaseInput(addr uint32) {
	procPin()
	delete(inputAllocations, addr)
	// Older generated bindings release inputs one at a time without taking
	// the pending batch.
	delete(exportInputs.buffers, addr)
	procUnpin()
}

// RetainResult keeps a completed arena alive until the canonical post-return call.
func (a *Arena) RetainResult(addr uint32) {
	resultAllocations.Lock()
	defer resultAllocations.Unlock()
	if _, exists := resultAllocations.arenas[addr]; exists {
		panic("canonical ABI result already retained")
	}
	resultAllocations.arenas[addr] = a
}

// ReleaseResult drops a retained result. Releasing an unknown address is a no-op.
func ReleaseResult(addr uint32) {
	resultAllocations.Lock()
	delete(resultAllocations.arenas, addr)
	resultAllocations.Unlock()
}

func LoadString(addr uint32) string {
	data, size := Load[uint32](addr), Load[uint32](addr+4)
	if size == 0 {
		ReleaseInput(data)
		return ""
	}
	value := string(unsafe.Slice(cm.U32ToPointer[byte](data), size))
	ReleaseInput(data)
	return value
}

func StoreString(a *Arena, addr uint32, value string) {
	if len(value) == 0 {
		Store(addr, uint32(0))
		Store(addr+4, uint32(0))
		return
	}
	size := uint32(len(value))
	data := a.Allocate(size, 1)
	copy(unsafe.Slice(cm.U32ToPointer[byte](data), size), value)
	Store(addr, data)
	Store(addr+4, size)
}

func LoadSequence[T any](addr, stride uint32, load func(uint32) T) []T {
	data, count := Load[uint32](addr), Load[uint32](addr+4)
	if uint64(data)+uint64(count)*uint64(stride) > 1<<32 {
		panic("canonical ABI sequence exceeds memory32")
	}
	values := make([]T, count)
	for i := range values {
		values[i] = load(data + uint32(i)*stride)
	}
	ReleaseInput(data)
	return values
}

func StoreSequence[T any](a *Arena, addr, stride, align uint32, values []T, store func(*Arena, uint32, T)) {
	if len(values) == 0 {
		Store(addr, uint32(0))
		Store(addr+4, uint32(0))
		return
	}
	if uint64(len(values))*uint64(stride) > math.MaxUint32 {
		panic("canonical ABI sequence exceeds memory32")
	}
	data := a.Allocate(uint32(len(values))*stride, align)
	for i, value := range values {
		store(a, data+uint32(i)*stride, value)
	}
	Store(addr, data)
	Store(addr+4, uint32(len(values)))
}

func StoreMap[K comparable, V any, M cm.AnyMap[K, V]](a *Arena, addr, stride, align uint32, value M, store func(*Arena, uint32, cm.Tuple[K, V])) {
	data, count := cm.LowerMap[cm.Tuple[K, V]](value)
	StoreSequence(a, addr, stride, align, unsafe.Slice(data, count), store)
}

func LoadMap[M cm.AnyMap[K, V], K comparable, V any](addr, stride uint32, load func(uint32) cm.Tuple[K, V]) M {
	values := LoadSequence(addr, stride, load)
	return cm.LiftMap[M](unsafe.SliceData(values), len(values))
}
