package interval

import (
	"cmp"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestParseBounds(t *testing.T) {
	unbound := Unbounded[int]()
	for _, tc := range []struct {
		text         string
		lower, upper Bound[int]
		ok           bool
		interval     string
		intervalErr  error
	}{
		{"[1,3]", Inclusive(1), Inclusive(3), true, "[1,3]", nil},
		{"(1,3]", Exclusive(1), Inclusive(3), true, "(1,3]", nil},
		{"\u2003[ 1 , 3 )\t", Inclusive(1), Exclusive(3), true, "[1,3)", nil},
		{"(3,3]", Exclusive(3), Inclusive(3), true, "empty", nil},
		{"[3,1]", Inclusive(3), Inclusive(1), true, "empty", ErrReversed},
		{"(,10]", unbound, Inclusive(10), true, "(,10]", nil},
		{"[1,)", Inclusive(1), unbound, true, "[1,)", nil},
		{"(,)", unbound, unbound, true, "(,)", nil},
		{" empty ", unbound, unbound, false, "empty", nil},
	} {
		t.Run(tc.text, func(t *testing.T) {
			lower, upper, ok, err := ParseBounds(tc.text, strconv.Atoi)
			if err != nil || lower != tc.lower || upper != tc.upper || ok != tc.ok {
				t.Fatalf("ParseBounds = (%v, %v, %v, %v), want (%v, %v, %v, nil)", lower, upper, ok, err, tc.lower, tc.upper, tc.ok)
			}
			i, err := Parse(tc.text, strconv.Atoi, cmp.Compare[int])
			if !errors.Is(err, tc.intervalErr) || i.String() != tc.interval {
				t.Errorf("Parse = (%s, %v), want (%s, %v)", i, err, tc.interval, tc.intervalErr)
			}
		})
	}
}

func TestParseBoundsStrings(t *testing.T) {
	decode := func(s string) (string, error) { return s, nil }
	for _, tc := range []struct {
		text         string
		lower, upper Bound[string]
	}{
		{`["",)`, Inclusive(""), Unbounded[string]()},
		{`("a,b", " [x] "]`, Exclusive("a,b"), Inclusive(" [x] ")},
		{`["a\\b","c\"d")`, Inclusive(`a\b`), Exclusive(`c"d`)},
		{`["empty","你好"]`, Inclusive("empty"), Inclusive("你好")},
		{"[NULL,nil]", Inclusive("NULL"), Inclusive("nil")},
		{"(-inf,+inf)", Exclusive("-inf"), Exclusive("+inf")},
	} {
		t.Run(tc.text, func(t *testing.T) {
			lower, upper, ok, err := ParseBounds(tc.text, decode)
			if err != nil || !ok || lower != tc.lower || upper != tc.upper {
				t.Errorf("ParseBounds = (%v, %v, %v, %v), want (%v, %v, true, nil)", lower, upper, ok, err, tc.lower, tc.upper)
			}
		})
	}
}

func TestParseBoundsErrors(t *testing.T) {
	zero := Unbounded[int]()
	for _, tc := range []struct {
		text   string
		err    error
		prefix string
	}{
		{"", ErrSyntax, ""},
		{"]1,2[", ErrSyntax, ""},
		{"[123]", ErrSyntax, ""},
		{"[1,2,3]", ErrSyntax, ""},
		{`["1,2]`, ErrSyntax, ""},
		{"[,2]", ErrSyntax, "interval: lower endpoint: "},
		{"[1,]", ErrSyntax, "interval: upper endpoint: "},
		{"[1,(2)]", ErrSyntax, "interval: upper endpoint: "},
		{`["\q",2]`, ErrSyntax, "interval: lower endpoint: "},
		{"[bad,2]", strconv.ErrSyntax, "interval: lower endpoint: "},
		{"[1,bad]", strconv.ErrSyntax, "interval: upper endpoint: "},
	} {
		t.Run(tc.text, func(t *testing.T) {
			lower, upper, ok, err := ParseBounds(tc.text, strconv.Atoi)
			if lower != zero || upper != zero || ok || !errors.Is(err, tc.err) {
				t.Fatalf("ParseBounds = (%v, %v, %v, %v), want zero bounds, false, and %v", lower, upper, ok, err, tc.err)
			}
			if tc.prefix == "" && err != tc.err || tc.prefix != "" && !strings.HasPrefix(err.Error(), tc.prefix) {
				t.Errorf("ParseBounds error %q, want prefix %q or the unwrapped syntax error for an empty prefix", err, tc.prefix)
			}
			if tc.err == strconv.ErrSyntax {
				var numeric *strconv.NumError
				if !errors.As(err, &numeric) || numeric.Num != "bad" {
					t.Errorf("ParseBounds error %v does not expose the decoder error", err)
				}
			}
			i, parseErr := Parse(tc.text, strconv.Atoi, cmp.Compare[int])
			if !i.IsCanonicalEmpty() || !errors.Is(parseErr, tc.err) || parseErr.Error() != err.Error() {
				t.Errorf("Parse = (%s, %v), want (empty, %v)", i, parseErr, err)
			}
		})
	}
}

func TestParseNilArguments(t *testing.T) {
	zero := Unbounded[int]()
	for _, text := range []string{"empty", "[1,2]", "["} {
		t.Run(text, func(t *testing.T) {
			lower, upper, ok, err := ParseBounds[int](text, nil)
			if lower != zero || upper != zero || ok || !errors.Is(err, ErrNilDecode) {
				t.Errorf("ParseBounds = (%v, %v, %v, %v), want zero bounds, false, and ErrNilDecode", lower, upper, ok, err)
			}
			i, err := Parse[int](text, nil, cmp.Compare[int])
			if !i.IsCanonicalEmpty() || !errors.Is(err, ErrNilDecode) {
				t.Errorf("Parse with nil decoder = (%s, %v), want (empty, ErrNilDecode)", i, err)
			}
			i, err = Parse[int](text, nil, nil)
			if !i.IsCanonicalEmpty() || !errors.Is(err, ErrNilCompare) {
				t.Errorf("Parse with nil decoder and comparator = (%s, %v), want (empty, ErrNilCompare)", i, err)
			}
		})
	}
}

func TestParseBoundsDecodeOrder(t *testing.T) {
	decodeErr := errors.New("decoder rejected endpoint")
	for _, tc := range []struct {
		text  string
		calls []string
		err   error
	}{
		{`["lower", upper)`, []string{"lower", "upper"}, nil},
		{"[bad,upper]", []string{"bad"}, decodeErr},
		{"[lower,bad]", []string{"lower", "bad"}, decodeErr},
		{"(,upper]", []string{"upper"}, nil},
		{"[lower,]", []string{"lower"}, ErrSyntax},
		{"[lower,upper,extra]", nil, ErrSyntax},
		{"empty", nil, nil},
	} {
		t.Run(tc.text, func(t *testing.T) {
			var calls []string
			decode := func(s string) (string, error) {
				calls = append(calls, s)
				if s == "bad" {
					return "", decodeErr
				}
				return s, nil
			}
			if _, _, _, err := ParseBounds(tc.text, decode); !errors.Is(err, tc.err) || !slices.Equal(calls, tc.calls) {
				t.Errorf("ParseBounds error and decode calls = (%v, %v), want (%v, %v)", err, calls, tc.err, tc.calls)
			}
			calls = nil
			if _, err := Parse(tc.text, decode, cmp.Compare[string]); !errors.Is(err, tc.err) || !slices.Equal(calls, tc.calls) {
				t.Errorf("Parse error and decode calls = (%v, %v), want (%v, %v)", err, calls, tc.err, tc.calls)
			}
		})
	}
}

func TestParseTimeNormalization(t *testing.T) {
	const earlier = "2026-11-15T03:00:00Z"
	const later = "2026-11-15T04:00:00Z"
	for _, tc := range []struct {
		text string
		err  error
	}{
		{"[" + later + "," + earlier + "]", ErrReversed},
		{"(" + earlier + "," + earlier + "]", nil},
	} {
		i, err := ParseTime(tc.text)
		if !i.IsCanonicalEmpty() || !errors.Is(err, tc.err) {
			t.Errorf("ParseTime(%q) = (%s, %v), want (empty, %v)", tc.text, i, err, tc.err)
		}
	}
}

func FuzzParseBounds(f *testing.F) {
	for _, text := range []string{
		"", " empty ", "(,)", "[3,1]", "(3,3]", "(,2]", "[1,bad]",
		`["1",2)`, `["\q",2]`, "[9007199254740993,9223372036854775807]", "[1,9223372036854775808]",
	} {
		f.Add(text)
	}
	f.Fuzz(func(t *testing.T, text string) {
		decode := func(s string) (int64, error) { return strconv.ParseInt(s, 10, 64) }
		lower, upper, ok, err := ParseBounds(text, decode)
		got := Empty[int64]()
		if ok {
			if err != nil {
				t.Fatalf("ParseBounds(%q) returned ok with error %v", text, err)
			}
			got, err = New(lower, upper, cmp.Compare[int64])
		} else {
			zero := Unbounded[int64]()
			if lower != zero || upper != zero {
				t.Fatalf("ParseBounds(%q) returned bounds %v, %v with ok=false", text, lower, upper)
			}
			if err == nil && strings.TrimSpace(text) != "empty" {
				t.Fatalf("ParseBounds(%q) reported an implicit empty result", text)
			}
		}

		want, wantErr := Parse(text, decode, cmp.Compare[int64])
		if (err == nil) != (wantErr == nil) || (err != nil && err.Error() != wantErr.Error()) {
			t.Fatalf("%q: ParseBounds then construction returned %v, Parse returned %v", text, err, wantErr)
		}
		for _, sentinel := range []error{ErrSyntax, ErrReversed, strconv.ErrSyntax, strconv.ErrRange} {
			if errors.Is(err, sentinel) != errors.Is(wantErr, sentinel) {
				t.Fatalf("%q: ParseBounds then construction and Parse disagree on errors.Is(%v)", text, sentinel)
			}
		}
		gotLower, gotUpper, gotOK := got.Bounds()
		wantLower, wantUpper, wantOK := want.Bounds()
		if gotOK != wantOK || gotLower != wantLower || gotUpper != wantUpper {
			t.Fatalf("%q: ParseBounds then construction = %s, Parse = %s", text, got, want)
		}
	})
}
