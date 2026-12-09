package interval

import (
	"cmp"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"testing"
	"time"
)

func TestParseBoundsInt64Precision(t *testing.T) {
	decode := func(s string) (int64, error) { return strconv.ParseInt(s, 10, 64) }
	for _, tc := range []struct {
		text           string
		want, neighbor int64
	}{
		{"9007199254740992", 9007199254740992, 9007199254740993},
		{"9007199254740993", 9007199254740993, 9007199254740992},
		{"9007199254740994", 9007199254740994, 9007199254740993},
		{"-9223372036854775808", math.MinInt64, math.MinInt64 + 1},
		{"9223372036854775807", math.MaxInt64, math.MaxInt64 - 1},
	} {
		t.Run(tc.text, func(t *testing.T) {
			checkIntegerPoint(t, tc.text, tc.want, tc.neighbor, decode)
		})
	}
}

func TestParseBoundsUint64Precision(t *testing.T) {
	decode := func(s string) (uint64, error) { return strconv.ParseUint(s, 10, 64) }
	for _, tc := range []struct {
		text           string
		want, neighbor uint64
	}{
		{"9007199254740992", 9007199254740992, 9007199254740993},
		{"9007199254740993", 9007199254740993, 9007199254740992},
		{"9007199254740994", 9007199254740994, 9007199254740993},
		{"18446744073709551615", math.MaxUint64, math.MaxUint64 - 1},
	} {
		t.Run(tc.text, func(t *testing.T) {
			checkIntegerPoint(t, tc.text, tc.want, tc.neighbor, decode)
		})
	}
}

func checkIntegerPoint[T cmp.Ordered](t *testing.T, text string, want, neighbor T, decode func(string) (T, error)) {
	t.Helper()
	lower, upper, ok, err := ParseBounds("["+text+","+text+"]", decode)
	if err != nil || !ok || lower != Inclusive(want) || upper != Inclusive(want) {
		t.Fatalf("ParseBounds = (%v, %v, %v, %v), want two inclusive bounds at %v", lower, upper, ok, err, want)
	}
	i, err := Ordered(lower, upper)
	if err != nil {
		t.Fatal(err)
	}
	if point, ok := i.ClosedPoint(); !ok || point != want || !i.Contains(want) || i.Contains(neighbor) {
		t.Fatalf("%s has ClosedPoint (%v, %v), want only %v and no %v", i, point, ok, want, neighbor)
	}
}

func TestIntersectFloatSpecialValues(t *testing.T) {
	nan, negativeInf, positiveInf := math.NaN(), math.Inf(-1), math.Inf(1)
	i, err := Ordered(Inclusive(nan), Inclusive(positiveInf))
	if err != nil {
		t.Fatal(err)
	}
	point, err := i.IntersectBounds(Inclusive(nan), Inclusive(nan))
	if err != nil {
		t.Fatal(err)
	}
	if value, ok := point.ClosedPoint(); !ok || !math.IsNaN(value) || !point.Contains(nan) || point.Contains(negativeInf) {
		t.Errorf("NaN intersection = %s, want a closed NaN point", point)
	}
	finiteBounds, err := i.IntersectBounds(Inclusive(negativeInf), Inclusive(positiveInf))
	if err != nil {
		t.Fatal(err)
	}
	if finiteBounds.IsFullyUnbounded() || finiteBounds.Contains(nan) || !finiteBounds.Contains(negativeInf) || !finiteBounds.Contains(positiveInf) {
		t.Errorf("intersection = %s, want an interval bounded by -Inf and +Inf", finiteBounds)
	}
}

func TestIntersectFloatSignedZero(t *testing.T) {
	negativeZero := math.Copysign(0, -1)
	i, err := Ordered(Inclusive(negativeZero), Inclusive(0.0))
	if err != nil {
		t.Fatal(err)
	}
	point, err := i.IntersectBounds(Inclusive(0.0), Inclusive(negativeZero))
	if err != nil {
		t.Fatal(err)
	}
	lower, upper, ok := point.Bounds()
	lo, loOK := lower.Value()
	hi, hiOK := upper.Value()
	if !ok || !loOK || !hiOK || !math.Signbit(lo) || math.Signbit(hi) {
		t.Errorf("intersection bounds = (%v, %v, %v), want original [-0,+0]", lower, upper, ok)
	}
	if value, ok := point.ClosedPoint(); !ok || value != 0 || !math.Signbit(value) {
		t.Errorf("ClosedPoint = (%v, %v), want (-0, true)", value, ok)
	}
}

func TestIntersectEquivalentTimes(t *testing.T) {
	utc := time.Date(2026, time.November, 15, 3, 0, 0, 0, time.UTC)
	local := utc.In(time.FixedZone("UTC+08", 8*60*60))
	i, err := Time(Inclusive(local), Inclusive(utc.Add(time.Hour)))
	if err != nil {
		t.Fatal(err)
	}
	point, err := i.IntersectBounds(Inclusive(utc), Inclusive(utc))
	if err != nil {
		t.Fatal(err)
	}
	if value, ok := point.ClosedPoint(); !ok || value != local {
		t.Errorf("ClosedPoint = (%v, %v), want the original endpoint %v", value, ok, local)
	}
}

func TestIntersectBigInt(t *testing.T) {
	decode := func(s string) (*big.Int, error) {
		value, ok := new(big.Int).SetString(s, 10)
		if !ok {
			return nil, fmt.Errorf("invalid integer %q", s)
		}
		return value, nil
	}
	checkBigPoint(t, "[18446744073709551615,18446744073709551617]", "18446744073709551616", decode, (*big.Int).Cmp, (*big.Int).String)
}

func TestIntersectBigRat(t *testing.T) {
	decode := func(s string) (*big.Rat, error) {
		value, ok := new(big.Rat).SetString(s)
		if !ok {
			return nil, fmt.Errorf("invalid rational %q", s)
		}
		return value, nil
	}
	const upper = "1000000000000000000000000000002/1000000000000000000000000000000"
	const point = "1000000000000000000000000000001/1000000000000000000000000000000"
	checkBigPoint(t, "[1,"+upper+"]", point, decode, (*big.Rat).Cmp, (*big.Rat).RatString)
}

func checkBigPoint[T any](t *testing.T, text, want string, decode func(string) (T, error), compare func(T, T) int, format func(T) string) {
	t.Helper()
	i, err := Parse(text, decode, compare)
	if err != nil {
		t.Fatal(err)
	}
	lower, upper, ok, err := ParseBounds("["+want+","+want+"]", decode)
	if err != nil || !ok {
		t.Fatalf("point bounds: ok = %v, err = %v", ok, err)
	}
	clipped, err := i.IntersectBounds(lower, upper)
	if err != nil {
		t.Fatal(err)
	}
	if value, ok := clipped.ClosedPoint(); !ok || format(value) != want || !i.Contains(value) {
		t.Errorf("intersection = %s, want the closed point %s", clipped.Format(format), want)
	}
}
