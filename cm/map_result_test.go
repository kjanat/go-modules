package cm

import "testing"

func TestPortableMapResult(t *testing.T) {
	type result = MapResult[Map[string, uint32], Map[string, uint32], uint32]
	ok := MapOK[result](ToMap(map[string]uint32{"answer": 42}))
	if values := mapResultOK[result, Map[string, uint32], uint32](&ok); values == nil {
		t.Fatal("missing OK case")
	} else if answer, found := values.Get("answer"); !found || answer != 42 {
		t.Fatalf("answer = %d, found = %v", answer, found)
	}
	err := MapErr[result](uint32(7))
	if code := err.Err(); code == nil || *code != 7 || err.OK() != nil {
		t.Fatal("wrong error case")
	}
}

func mapResultOK[R, OK, Err any, P MapResultPointer[R, OK, Err]](result P) *OK {
	return result.OK()
}
