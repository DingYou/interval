package interval

import (
	"cmp"
	"strconv"
	"testing"
)

type benchmarkRecord struct {
	key   int
	label string
}

// Keep the last result observable without timing a global write on each iteration.
var (
	benchmarkIntInterval    Interval[int]
	benchmarkStringInterval Interval[string]
	benchmarkRecordInterval Interval[benchmarkRecord]
	benchmarkIntBounds      [2]Bound[int]
	benchmarkStringBounds   [2]Bound[string]
	benchmarkIntPoint       int
)

func BenchmarkNewInt(b *testing.B) {
	lower, upper := Inclusive(1), Exclusive(10)
	var result Interval[int]
	var err error
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		result, err = New(lower, upper, cmp.Compare[int])
		if err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	benchmarkIntInterval = result
}

func BenchmarkNewCustom(b *testing.B) {
	lower := Inclusive(benchmarkRecord{key: 1, label: "alpha,beta"})
	upper := Exclusive(benchmarkRecord{key: 10, label: "zulu"})
	compare := func(a, b benchmarkRecord) int { return cmp.Compare(a.key, b.key) }
	var result Interval[benchmarkRecord]
	var err error
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		result, err = New(lower, upper, compare)
		if err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	benchmarkRecordInterval = result
}

func BenchmarkOrderedInt(b *testing.B) {
	lower, upper := Inclusive(1), Exclusive(10)
	var result Interval[int]
	var err error
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		result, err = Ordered(lower, upper)
		if err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	benchmarkIntInterval = result
}

func BenchmarkOrderedString(b *testing.B) {
	lower, upper := Inclusive("alpha,beta"), Exclusive("zulu")
	var result Interval[string]
	var err error
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		result, err = Ordered(lower, upper)
		if err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	benchmarkStringInterval = result
}

func BenchmarkParseInt(b *testing.B) {
	var result Interval[int]
	var err error
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		result, err = Parse("[1,10)", strconv.Atoi, cmp.Compare[int])
		if err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	benchmarkIntInterval = result
}

func BenchmarkParseString(b *testing.B) {
	decode := func(s string) (string, error) { return s, nil }
	var result Interval[string]
	var err error
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		result, err = Parse(`["alpha,beta",zulu)`, decode, cmp.Compare[string])
		if err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	benchmarkStringInterval = result
}

func BenchmarkParseBoundsInt(b *testing.B) {
	var lower, upper Bound[int]
	var ok bool
	var err error
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		lower, upper, ok, err = ParseBounds("[1,10)", strconv.Atoi)
		if err != nil || !ok {
			b.Fatalf("ParseBounds returned ok = %v, err = %v", ok, err)
		}
	}
	b.StopTimer()
	benchmarkIntBounds = [2]Bound[int]{lower, upper}
}

func BenchmarkParseBoundsString(b *testing.B) {
	decode := func(s string) (string, error) { return s, nil }
	var lower, upper Bound[string]
	var ok bool
	var err error
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		lower, upper, ok, err = ParseBounds(`["alpha,beta",zulu)`, decode)
		if err != nil || !ok {
			b.Fatalf("ParseBounds returned ok = %v, err = %v", ok, err)
		}
	}
	b.StopTimer()
	benchmarkStringBounds = [2]Bound[string]{lower, upper}
}

func BenchmarkIntersectBounds(b *testing.B) {
	i, err := Ordered(Inclusive(1), Exclusive(10))
	if err != nil {
		b.Fatal(err)
	}
	lower, upper := Inclusive(3), Inclusive(8)
	var result Interval[int]
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		result, err = i.IntersectBounds(lower, upper)
		if err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	benchmarkIntInterval = result
}

func BenchmarkClosedPoint(b *testing.B) {
	i, err := Ordered(Inclusive(3), Inclusive(3))
	if err != nil {
		b.Fatal(err)
	}
	var point int
	var ok bool
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		point, ok = i.ClosedPoint()
		if !ok {
			b.Fatal("ClosedPoint returned false for a closed point")
		}
	}
	b.StopTimer()
	benchmarkIntPoint = point
}

func BenchmarkIsFullyUnbounded(b *testing.B) {
	full, err := Ordered(Unbounded[int](), Unbounded[int]())
	if err != nil {
		b.Fatal(err)
	}
	partial, err := Ordered(Inclusive(1), Unbounded[int]())
	if err != nil {
		b.Fatal(err)
	}
	intervals := [2]Interval[int]{full, partial}
	count := 0
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		if intervals[n&1].IsFullyUnbounded() {
			count++
		}
	}
	b.StopTimer()
	if want := b.N/2 + b.N%2; count != want {
		b.Fatalf("counted %d fully unbounded intervals, want %d", count, want)
	}
}
