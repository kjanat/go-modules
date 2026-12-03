//go:build wasip1 && wasm && !tinygo && wasm32test

package main

import (
	"runtime"
	"slices"

	"tests/maps/foo/foo/maps"

	"github.com/kjanat/go-modules/cm"
	"github.com/kjanat/go-modules/cm/wasm32"
)

//go:wasmexport check
func check() uint32 {
	wasm32.StressReallocForTest()
	wasm32.CheckWireBoundsForTest()
	maps.CheckPanickedImportForTest()
	assertAllocationsBalanced()
	var result uint32
	for i := range uint32(20) {
		x := maps.NamedRoundtrip(maps.Names(cm.ToMap(map[string]uint32{"x": i + 23})))
		cfg := maps.RecordMap(maps.Config{Labels: cm.ToMap(map[string]string{"l": "longer string"}), Counts: x})
		wantItems := []string{"nested", "string"}
		lists := maps.VariantMap(maps.EntryTags(cm.ToMap(map[uint32]cm.List[string]{3: cm.ToList(wantItems)})))
		tags := lists.Tags()
		if tags == nil {
			panic("missing variant tags")
		}
		items, found := tags.Get(3)
		if !found || !slices.Equal(items.Slice(), wantItems) {
			panic("bad variant")
		}
		wantWide := [3]uint64{1 << 63, 1 << 40, 23}
		wide := maps.VariantMap(maps.EntryWide(wantWide))
		if v := wide.Wide(); v == nil || *v != wantWide {
			panic("bad wide variant")
		}
		opt := maps.OptionMap(cm.Some(cm.ToMap(map[bool]string{true: "in"})))
		if v, _ := opt.Some().Get(4); v != -3 {
			panic(v)
		}
		errMap := maps.ResultMap()
		if err, _ := errMap.Err().Get(-7); err != "out" {
			panic(err)
		}
		var outcome maps.MixedResult
		outcome.SetErr(cm.ToMap(map[int32]string{-7: "out"}))
		got := maps.MixedResultRoundtrip(outcome)
		errs := got.Err()
		if errs == nil {
			panic("missing result map")
		}
		if err, found := errs.Get(-7); !found || err != "out" {
			panic("bad result map")
		}
		outcome.SetOK(wantWide)
		okResult := maps.MixedResultRoundtrip(outcome)
		if v := okResult.OK(); v == nil || *v != wantWide {
			panic("bad wide result")
		}
		nested := maps.Nested(cm.ToMap(map[string]cm.Map[uint8, float64]{"in": cm.ToMap(map[uint8]float64{3: 6.5})}))
		inner, _ := nested.Get(-5)
		if n, _ := inner.Get("out"); n != 6 {
			panic(n)
		}
		words := maps.LegacyStrings(cm.ToList([]string{"nested", "text"}))
		maps.AnonymousParam(cm.ToMap(map[string]uint64{"key": 100}))
		if value, found := maps.AnonymousRet().Get('z'); !found || !value {
			panic("bad anonymous result")
		}
		if got := maps.WideParams(maps.Names(cm.ToMap(map[string]uint32{"x": 11})), 1.5, -7,
			maps.RightsRead|maps.RightsExecute, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12); got != 42 {
			panic("bad wide-params result")
		}
		var emptyMap maps.Same
		if got := maps.SameRoundtrip(emptyMap); cm.Map[string, string](got).Len() != 0 {
			panic("want empty map")
		}
		if none := maps.OptionMap(cm.None[cm.Map[bool, string]]()); none.Some() != nil {
			panic("want none")
		}
		if empty := maps.VariantMap(maps.EntryEmpty()); empty.Tag() != 0 {
			panic("want empty variant")
		}
		if real := maps.VariantMap(maps.EntryReal(-1.25)); real.Real() == nil || *real.Real() != -1.25 {
			panic("bad f32 joined variant")
		}
		if delta := maps.VariantMap(maps.EntryDelta(-5)); delta.Delta() == nil || *delta.Delta() != -5 {
			panic("bad s8 joined variant")
		}
		if access := maps.VariantMap(maps.EntryAccess(maps.RightsRead | maps.RightsExecute)); access.Access() == nil ||
			*access.Access() != maps.RightsRead|maps.RightsExecute {
			panic("bad flags joined variant")
		}
		runtime.GC()
		if !slices.Equal(words.Slice(), []string{"nested", "text"}) {
			panic("non-map import lost lifted strings after GC")
		}
		if label, _ := cfg.Labels.Get("l"); label != "longer string" {
			panic("bad record string after GC")
		}
		items, found = lists.Tags().Get(3)
		if !found || !slices.Equal(items.Slice(), wantItems) {
			panic("bad nested strings after GC")
		}
		if value, _ := opt.Some().Get(4); value != -3 {
			panic("bad option payload after GC")
		}
		if err, _ := errMap.Err().Get(-7); err != "out" {
			panic("bad result payload after GC")
		}
		if err, _ := got.Err().Get(-7); err != "out" {
			panic("bad mixed result payload after GC")
		}
		inner, _ = nested.Get(-5)
		if value, _ := inner.Get("out"); value != 6 {
			panic("bad nested map after GC")
		}
		assertAllocationsBalanced()
		result, found = cfg.Counts.Get("x")
		if !found || result != i+23 {
			panic("bad count after GC")
		}
	}
	return result
}
func main() {}

func assertAllocationsBalanced() {
	in, out, inBytes, outBytes := wasm32.AllocationSnapshotForTest()
	if in != 0 || out != 0 || inBytes != 0 || outBytes != 0 || !maps.AllocationsBalanced() {
		panic("canonical allocation tables did not return to baseline")
	}
}
