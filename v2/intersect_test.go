package interval

import (
	"cmp"
	"errors"
	"math"
	"strconv"
	"testing"
)

func TestIntersectBounds(t *testing.T) {
	type bounds struct{ lower, upper Bound[int] }
	closed := func(lower, upper int) bounds { return bounds{Inclusive(lower), Inclusive(upper)} }
	unbound := Unbounded[int]()
	for _, tc := range []struct {
		name            string
		receiver, limit bounds
		want            string
		wantErr         error
	}{
		{"limit inside receiver", closed(1, 10), closed(3, 8), "[3,8]", nil},
		{"receiver inside limit", closed(3, 8), closed(1, 10), "[3,8]", nil},
		{"closed contact", closed(1, 5), closed(5, 10), "[5,5]", nil},
		{"open contact", bounds{Inclusive(1), Exclusive(5)}, closed(5, 10), "empty", nil},
		{"equivalent lower", bounds{Exclusive(1), Inclusive(5)}, bounds{Inclusive(1), Exclusive(3)}, "(1,3)", nil},
		{"clip lower", closed(-1, 3), closed(0, 255), "[0,3]", nil},
		{"disjoint", closed(128, 200), closed(-128, 127), "empty", nil},
		{"clip both", closed(-1000, 1000), closed(-128, 127), "[-128,127]", nil},
		{"opposite unbounded ends", bounds{unbound, Inclusive(10)}, bounds{Inclusive(5), unbound}, "[5,10]", nil},
		{"same unbounded end", bounds{unbound, Inclusive(10)}, bounds{unbound, Exclusive(8)}, "(,8)", nil},
		{"full receiver", bounds{unbound, unbound}, closed(1, 10), "[1,10]", nil},
		{"full limit", closed(1, 10), bounds{unbound, unbound}, "[1,10]", nil},
		{"both full", bounds{unbound, unbound}, bounds{unbound, unbound}, "(,)", nil},
		{"reversed limit", closed(1, 10), closed(8, 3), "empty", ErrReversed},
		{"equal open limit", closed(1, 10), bounds{Exclusive(3), Inclusive(3)}, "empty", nil},
		{"discrete gap", closed(1, 10), bounds{Exclusive(1), Exclusive(2)}, "(1,2)", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i := mustInt(t, tc.receiver.lower, tc.receiver.upper)
			got, err := i.IntersectBounds(tc.limit.lower, tc.limit.upper)
			if !errors.Is(err, tc.wantErr) || got.String() != tc.want {
				t.Fatalf("IntersectBounds = (%s, %v), want (%s, %v)", got, err, tc.want, tc.wantErr)
			}
			if lower, upper, ok := i.Bounds(); !ok || lower != tc.receiver.lower || upper != tc.receiver.upper {
				t.Fatal("IntersectBounds changed receiver bounds")
			}
		})
	}
}

func TestIntersectBoundsEmptyReceiver(t *testing.T) {
	var empty Interval[int]
	for _, upper := range []int{10, 0} {
		got, err := empty.IntersectBounds(Inclusive(1), Inclusive(upper))
		if err != nil || !got.IsCanonicalEmpty() {
			t.Errorf("empty.IntersectBounds([1,%d]) = (%s, %v), want (empty, nil)", upper, got, err)
		}
	}
}

func TestIntersectBoundsReverseOrdering(t *testing.T) {
	compare := func(a, b int) int {
		switch {
		case a > b:
			return math.MinInt
		case a < b:
			return math.MaxInt
		default:
			return 0
		}
	}
	i, err := New(Inclusive(10), Inclusive(3), compare)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		lower, upper int
		want         string
		wantErr      error
		probe        int
		wantContains bool
	}{
		{8, 2, "[8,3]", nil, 6, true},
		{12, 5, "[10,5)", nil, 6, true},
		{2, 0, "empty", nil, 6, false},
		{3, 8, "empty", ErrReversed, 6, false},
		{10, 8, "[10,8)", nil, 6, false},
		{10, 8, "[10,8)", nil, 10, true},
		{10, 8, "[10,8)", nil, 8, false},
		{10, 8, "[10,8)", nil, 9, true},
	} {
		got, err := i.IntersectBounds(Inclusive(tc.lower), Exclusive(tc.upper))
		if !errors.Is(err, tc.wantErr) || got.String() != tc.want {
			t.Errorf("IntersectBounds([%d,%d)) = (%s, %v), want (%s, %v)", tc.lower, tc.upper, got, err, tc.want, tc.wantErr)
		}
		if contains := got.Contains(tc.probe); contains != tc.wantContains {
			t.Errorf("%s.Contains(%d) = %v, want %v", got, tc.probe, contains, tc.wantContains)
		}
	}
}

func TestEquivalentEndpointValues(t *testing.T) {
	type endpoint struct {
		key   int
		label []byte
	}
	compare := func(a, b endpoint) int { return cmp.Compare(a.key, b.key) }
	receiverLower := endpoint{1, []byte("receiver lower")}
	receiverUpper := endpoint{5, []byte("receiver upper")}
	limitLower := endpoint{1, []byte("limit lower")}
	limitUpper := endpoint{5, []byte("limit upper")}
	i, err := New(Inclusive(receiverLower), Exclusive(receiverUpper), compare)
	if err != nil {
		t.Fatal(err)
	}
	got, err := i.IntersectBounds(Exclusive(limitLower), Inclusive(limitUpper))
	if err != nil {
		t.Fatal(err)
	}
	checkBounds := func(interval Interval[endpoint], lowerClosed bool) {
		t.Helper()
		lower, upper, ok := interval.Bounds()
		lo, loOK := lower.Value()
		hi, hiOK := upper.Value()
		if !ok || !loOK || !hiOK || lower.IsInclusive() != lowerClosed || upper.IsInclusive() {
			t.Fatalf("unexpected bounds: %v, %v, %v", lower, upper, ok)
		}
		if lo.key != 1 || string(lo.label) != "receiver lower" || hi.key != 5 || string(hi.label) != "receiver upper" {
			t.Fatalf("unexpected endpoint values: %v, %v", lo, hi)
		}
	}
	checkBounds(got, false)
	checkBounds(i, true)

	point, err := New(Inclusive(receiverLower), Inclusive(limitLower), compare)
	if err != nil {
		t.Fatal(err)
	}
	if value, ok := point.ClosedPoint(); !ok || value.key != 1 || string(value.label) != "receiver lower" {
		t.Errorf("ClosedPoint = (%v, %v), want the receiver lower endpoint", value, ok)
	}
}

func TestIntersectBoundsMembership(t *testing.T) {
	endpoints := []Bound[int]{Unbounded[int]()}
	for _, v := range []int{-2, 0, 2} {
		endpoints = append(endpoints, Inclusive(v), Exclusive(v))
	}
	type sample struct {
		interval     Interval[int]
		lower, upper Bound[int]
	}
	var samples []sample
	for _, lower := range endpoints {
		for _, upper := range endpoints {
			i, err := Ordered(lower, upper)
			if errors.Is(err, ErrReversed) {
				continue
			}
			if err != nil {
				t.Fatal(err)
			}
			samples = append(samples, sample{i, lower, upper})
		}
	}
	for _, receiver := range samples {
		for _, limit := range samples {
			got, err := receiver.interval.IntersectBounds(limit.lower, limit.upper)
			if err != nil {
				t.Fatalf("%s intersect %s: %v", receiver.interval, limit.interval, err)
			}
			for v := -3; v <= 3; v++ {
				want := receiver.interval.Contains(v) && limit.interval.Contains(v)
				if contains := got.Contains(v); contains != want {
					t.Fatalf("%s intersect %s = %s, Contains(%d) = %v, want %v", receiver.interval, limit.interval, got, v, contains, want)
				}
			}
		}
	}
}

func TestIntervalPredicates(t *testing.T) {
	for _, tc := range []struct {
		input          string
		point          int
		closedPoint    bool
		fullyUnbounded bool
	}{
		{"[1,1]", 1, true, false},
		{"[1,2]", 0, false, false},
		{"(1,1]", 0, false, false},
		{"[1,1)", 0, false, false},
		{"(1,2]", 0, false, false},
		{"[1,2)", 0, false, false},
		{"(1,2)", 0, false, false},
		{"(,10]", 0, false, false},
		{"[1,)", 0, false, false},
		{"[1,10]", 0, false, false},
		{"(,)", 0, false, true},
		{"empty", 0, false, false},
	} {
		t.Run(tc.input, func(t *testing.T) {
			i, err := Parse(tc.input, strconv.Atoi, cmp.Compare[int])
			if err != nil {
				t.Fatal(err)
			}
			if value, ok := i.ClosedPoint(); value != tc.point || ok != tc.closedPoint {
				t.Errorf("ClosedPoint = (%d, %v), want (%d, %v)", value, ok, tc.point, tc.closedPoint)
			}
			if got := i.IsFullyUnbounded(); got != tc.fullyUnbounded {
				t.Errorf("IsFullyUnbounded = %v, want %v", got, tc.fullyUnbounded)
			}
		})
	}

	i, err := Ordered(Inclusive(math.Inf(-1)), Inclusive(math.Inf(1)))
	if err != nil {
		t.Fatal(err)
	}
	if i.IsFullyUnbounded() {
		t.Error("IsFullyUnbounded = true for finite infinity endpoints")
	}
}

func FuzzIntersectBounds(f *testing.F) {
	f.Add(1, 4, 2, 6, 3, uint8(0xaa))
	f.Add(1, 5, 5, 9, 5, uint8(0xa6))
	f.Add(1, 1, 1, 5, 1, uint8(0xa6))
	f.Add(0, 0, 0, 0, 0, uint8(0))
	f.Add(math.MinInt, math.MaxInt, 0, 0, 0, uint8(0x22))
	f.Fuzz(func(t *testing.T, aLower, aUpper, bLower, bUpper, probe int, kinds uint8) {
		if aLower > aUpper {
			aLower, aUpper = aUpper, aLower
		}
		if bLower > bUpper {
			bLower, bUpper = bUpper, bLower
		}
		// Each pair of bits, starting at the lowest, selects the kind of one bound.
		bound := func(value int, bits uint8) Bound[int] {
			switch bits & 3 {
			case 0:
				return Unbounded[int]()
			case 1:
				return Exclusive(value)
			default:
				return Inclusive(value)
			}
		}
		al, au := bound(aLower, kinds), bound(aUpper, kinds>>2)
		bl, bu := bound(bLower, kinds>>4), bound(bUpper, kinds>>6)
		a, b := mustInt(t, al, au), mustInt(t, bl, bu)
		intersect := func(i Interval[int], lower, upper Bound[int]) Interval[int] {
			t.Helper()
			got, err := i.IntersectBounds(lower, upper)
			if err != nil {
				t.Fatalf("IntersectBounds %s with (%v, %v): %v", i, lower, upper, err)
			}
			return got
		}
		// Use the original bounds so an empty interval still supplies an empty limit.
		ab, ba := intersect(a, bl, bu), intersect(b, al, au)
		aa := intersect(a, al, au)
		sameBounds := func(a, b Interval[int]) bool {
			al, au, aOK := a.Bounds()
			bl, bu, bOK := b.Bounds()
			return aOK == bOK && al == bl && au == bu
		}
		if !sameBounds(aa, a) {
			t.Fatalf("%s intersect itself = %s", a, aa)
		}
		if !sameBounds(ab, ba) {
			t.Fatalf("%s intersect %s gives %s and %s, want equal bounds in either order", a, b, ab, ba)
		}
		if !intersect(a, Inclusive(0), Exclusive(0)).IsCanonicalEmpty() ||
			!intersect(Empty[int](), al, au).IsCanonicalEmpty() {
			t.Fatalf("empty does not absorb %s", a)
		}
		for _, value := range []int{probe, aLower, aUpper, bLower, bUpper} {
			want := a.Contains(value) && b.Contains(value)
			if ab.Contains(value) != want || ba.Contains(value) != want {
				t.Fatalf("%s intersect %s gives %s and %s, want Contains(%d) = %v in either order", a, b, ab, ba, value, want)
			}
		}
	})
}
