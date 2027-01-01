package pkg

// Set is a set of elements.
type Set[E comparable] map[E]struct{}

// A Set2[E] is a set of elements of type E.
type Set2[E comparable] map[E]struct{}

// Pair[K, V] holds a key and a value.
type Pair[K comparable, V any] struct {
	Key   K
	Value V
}

// The List[T] is a list of elements of type T.
type List[T any] struct {
	Elems []T
}

// Whatever //@ diag(`comment on exported type`)
type Invalid[T any] struct{}
