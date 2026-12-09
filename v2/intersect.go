package interval

import "errors"

// IntersectBounds returns the intersection with the given bounds using the
// receiver's ordering. A canonical empty receiver returns Empty with no error
// without validating the bounds. Otherwise reversed finite bounds return
// ErrReversed, and an empty intersection returns Empty with no error.
// Equivalent endpoints on the same side retain the receiver's value and are
// inclusive only if both bounds are inclusive.
func (i Interval[T]) IntersectBounds(lower, upper Bound[T]) (Interval[T], error) {
	if i.IsCanonicalEmpty() {
		return Empty[T](), nil
	}
	limit, err := New(lower, upper, i.compare)
	if err != nil || limit.IsCanonicalEmpty() {
		return limit, err
	}
	lower = tighterBound(i.lower, lower, i.compare, true)
	upper = tighterBound(i.upper, upper, i.compare, false)
	intersection, err := New(lower, upper, i.compare)
	if errors.Is(err, ErrReversed) {
		return intersection, nil
	}
	return intersection, err
}

func tighterBound[T any](current, limit Bound[T], compare func(T, T) int, lower bool) Bound[T] {
	if limit.IsUnbounded() {
		return current
	}
	if current.IsUnbounded() {
		return limit
	}
	order := compare(current.value, limit.value)
	if (lower && order < 0) || (!lower && order > 0) {
		return limit
	}
	if order == 0 && !limit.IsInclusive() {
		return Exclusive(current.value)
	}
	return current
}
