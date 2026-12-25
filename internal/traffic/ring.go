package traffic

import "iter"

type ring[T any] struct {
	items []T
	next  int
	full  bool
}

func newRing[T any](size int) ring[T] {
	return ring[T]{items: make([]T, size)}
}

func (r *ring[T]) push(v T) {
	r.items[r.next] = v
	r.next = (r.next + 1) % len(r.items)
	r.full = r.full || r.next == 0
}

func (r *ring[T]) newest() iter.Seq[T] {
	return func(yield func(T) bool) {
		size := r.next
		if r.full {
			size = len(r.items)
		}
		for i := 1; i <= size; i++ {
			if !yield(r.items[(r.next-i+len(r.items))%len(r.items)]) {
				return
			}
		}
	}
}
