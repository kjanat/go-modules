package cm

// MapResultPointer is the build-neutral constraint for pointers to map-bearing
// results. It also accepts ordinary results with the same methods.
type MapResultPointer[R, OK, Err any] interface {
	*R
	SetOK(OK)
	SetErr(Err)
	OK() *OK
	Err() *Err
}

// MapOK constructs a map-bearing result with its success case set.
func MapOK[R, OK any, P interface {
	*R
	SetOK(OK)
}](value OK) (result R) {
	P(&result).SetOK(value)
	return result
}

// MapErr constructs a map-bearing result with its error case set.
func MapErr[R, Err any, P interface {
	*R
	SetErr(Err)
}](value Err) (result R) {
	P(&result).SetErr(value)
	return result
}
