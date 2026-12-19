package iprange_test

import (
	"bytes"
	"cmp"
	"math"
	"net/netip"
	"slices"
	"testing"

	"github.com/gaissmai/iprange"
)

// The fuzz tests check the package against a naive model.
//
// The ranges are built from small pools of addresses at the edges that
// matter: the start and end of each address space, the boundary between
// IPv4-mapped and native IPv6, prefix boundaries, and pairs of adjacent
// addresses. Random addresses would almost never touch or overlap.
//
// The model of a set of ranges is a list of elementary segments: all
// first addresses and all successors of last addresses split the address
// space into segments that are completely inside or completely outside
// of every range. A set operation then only asks per segment whether its
// start is in the ranges, and joins consecutive segments of the result.

var pool4 = mustAddrs(
	"0.0.0.0", "0.0.0.1", "0.0.0.2", "0.0.0.3",
	"9.255.255.255", "10.0.0.0", "10.0.0.1", "10.0.0.255",
	"10.0.1.0", "10.255.255.255", "11.0.0.0", "127.255.255.255",
	"128.0.0.0", "255.255.255.253", "255.255.255.254", "255.255.255.255",
)

var pool6 = mustAddrs(
	"::", "::1", "::2", "::ffff:0.0.0.0",
	"::ffff:255.255.255.255", "1::", "2001:db8::", "2001:db8::1",
	"2001:db8::ffff", "2001:db8::1:0", "2001:db8:0:1::", "7fff:ffff:ffff:ffff:ffff:ffff:ffff:ffff",
	"8000::", "20:0:0:1::", "ffff:ffff:ffff:ffff:ffff:ffff:ffff:fffe", "ffff:ffff:ffff:ffff:ffff:ffff:ffff:ffff",
)

func mustAddrs(ss ...string) []netip.Addr {
	as := make([]netip.Addr, len(ss))
	for i, s := range ss {
		as[i] = netip.MustParseAddr(s)
	}
	return as
}

// decodeRanges builds up to 16 ranges from data, 3 bytes per range:
// flags, index of the first and index of the last address.
func decodeRanges(data []byte) []iprange.IPRange {
	var rs []iprange.IPRange
	for len(data) >= 3 && len(rs) < 16 {
		flags, i, j := data[0], data[1], data[2]
		data = data[3:]

		if flags&0x0f == 0x0f {
			// sometimes the zero value
			rs = append(rs, iprange.IPRange{})
			continue
		}

		pool := pool4
		if flags&1 == 1 {
			pool = pool6
		}
		a, b := pool[int(i)%len(pool)], pool[int(j)%len(pool)]
		if b.Less(a) {
			a, b = b, a
		}
		r, err := iprange.New(a, b)
		if err != nil {
			panic(err)
		}
		rs = append(rs, r)
	}
	return rs
}

// segments returns the starts of the elementary segments of rs, sorted,
// for both families. A segment reaches up to the next start minus one,
// or to the end of its family.
func segments(rs ...iprange.IPRange) []netip.Addr {
	starts := []netip.Addr{pool4[0], pool6[0]}
	for _, r := range rs {
		if !r.IsValid() {
			continue
		}
		starts = append(starts, r.First())
		if n := r.Last().Next(); n.IsValid() {
			starts = append(starts, n)
		}
	}
	slices.SortFunc(starts, netip.Addr.Compare)
	return slices.Compact(starts)
}

// modelSet returns the minimal sorted ranges of the addresses for which
// in reports true, evaluated per segment of rs.
func modelSet(in func(netip.Addr) bool, rs ...iprange.IPRange) []iprange.IPRange {
	starts := segments(rs...)

	var out []iprange.IPRange
	for i, s := range starts {
		if !in(s) {
			continue
		}

		// end of the segment
		var end netip.Addr
		switch {
		case i+1 < len(starts) && starts[i+1].Is4() == s.Is4():
			end = starts[i+1].Prev()
		case s.Is4():
			end = pool4[len(pool4)-1]
		default:
			end = pool6[len(pool6)-1]
		}

		// join with the previous segment if adjacent
		if n := len(out); n > 0 && out[n-1].Last().Next() == s {
			out[n-1], _ = iprange.New(out[n-1].First(), end)
			continue
		}
		r, _ := iprange.New(s, end)
		out = append(out, r)
	}
	return out
}

func inAny(rs []iprange.IPRange) func(netip.Addr) bool {
	return func(a netip.Addr) bool {
		for _, r := range rs {
			if r.IsValid() && r.First().Compare(a) <= 0 && a.Compare(r.Last()) <= 0 {
				return true
			}
		}
		return false
	}
}

func FuzzModel(f *testing.F) {
	f.Add([]byte{0, 4, 7, 0, 5, 9, 0, 0, 15})
	f.Add([]byte{1, 0, 15, 1, 6, 8, 1, 3, 4, 0, 0, 15})
	f.Add([]byte{0, 0, 15, 1, 0, 15, 15, 0, 0})
	f.Add([]byte{0, 4, 5, 0, 6, 6, 0, 7, 8, 0, 1, 2})
	f.Add([]byte{1, 13, 14, 1, 12, 15, 1, 0, 2, 1, 1, 1})

	f.Fuzz(func(t *testing.T, data []byte) {
		rs := decodeRanges(data)
		if len(rs) == 0 {
			return
		}
		r, rest := rs[0], rs[1:]

		// Merge is the union
		if got, want := iprange.Merge(rs), modelSet(inAny(rs), rs...); !slices.Equal(got, want) {
			t.Fatalf("Merge(%v)\n got  %v\n want %v", rs, got, want)
		}

		// Remove is r minus the union of rest
		inR, inRest := inAny([]iprange.IPRange{r}), inAny(rest)
		minus := func(a netip.Addr) bool { return inR(a) && !inRest(a) }
		if got, want := r.Remove(rest), modelSet(minus, rs...); !slices.Equal(got, want) {
			t.Fatalf("%v.Remove(%v)\n got  %v\n want %v", r, rest, got, want)
		}

		for _, o := range rest {
			checkPair(t, r, o)
		}
		for _, o := range rs {
			checkSingle(t, o)
		}
	})
}

// checkPair checks the relations of r and o against the model.
func checkPair(t *testing.T, r, o iprange.IPRange) {
	t.Helper()
	inR, inO := inAny([]iprange.IPRange{r}), inAny([]iprange.IPRange{o})

	inter := modelSet(func(a netip.Addr) bool { return inR(a) && inO(a) }, r, o)
	got, ok := r.Intersect(o)
	switch {
	case len(inter) > 1:
		t.Fatalf("model: intersection of two ranges in %d pieces", len(inter))
	case ok != (len(inter) == 1), ok && got != inter[0]:
		t.Fatalf("%v.Intersect(%v) = %v, %v, want %v", r, o, got, ok, inter)
	}

	if got := r.Overlaps(o); got != (len(inter) == 1) {
		t.Fatalf("%v.Overlaps(%v) = %v", r, o, got)
	}
	if got, want := r.Covers(o), o.IsValid() && len(o.Remove([]iprange.IPRange{r})) == 0; got != want {
		t.Fatalf("%v.Covers(%v) = %v, want %v", r, o, got, want)
	}
	if got := r.Contains(o.First()); got != (o.IsValid() && inR(o.First())) {
		t.Fatalf("%v.Contains(%v) = %v", r, o.First(), got)
	}

	// Compare is consistent with the bounds: domain, lo ascending, hi descending
	if got, want := r.Compare(o), cmpBounds(r, o); r.IsValid() && o.IsValid() && got != want {
		t.Fatalf("%v.Compare(%v) = %d, by bounds %d", r, o, got, want)
	}
	if r.Compare(o) != -o.Compare(r) {
		t.Fatalf("Compare(%v, %v) not antisymmetric", r, o)
	}
}

// checkSingle checks the properties of a single range.
func checkSingle(t *testing.T, r iprange.IPRange) {
	t.Helper()
	if !r.IsValid() {
		return
	}

	if got, want := r.Size(), bigSize(r); got != want {
		t.Fatalf("%v.Size() = %v, want %v", r, got, want)
	}
	if got, want := r.Bits(), float64(r.First().BitLen())-math.Log2(bigSize(r)); got != want {
		t.Fatalf("%v.Bits() = %v, want %v", r, got, want)
	}
	if p, ok := r.Prefix(); ok && r.Bits() != float64(p.Bits()) {
		t.Fatalf("%v.Bits() = %v, prefix length %d", r, r.Bits(), p.Bits())
	}

	// the prefixes cover r exactly: adjacent, ascending, from first to last
	next := r.First()
	for p := range r.Prefixes() {
		pr := iprange.FromPrefix(p)
		if pr.First() != next || !r.Covers(pr) {
			t.Fatalf("%v.Prefixes(): %v doesn't continue at %v", r, p, next)
		}
		next = pr.Last().Next()
	}
	if next != r.Last().Next() {
		t.Fatalf("%v.Prefixes() end before %v", r, next)
	}

	if r.IsSingleIP() != (r.Size() == 1) {
		t.Fatalf("%v.IsSingleIP() = %v", r, r.IsSingleIP())
	}

	checkRoundtrips(t, r)
}

func checkRoundtrips(t *testing.T, r iprange.IPRange) {
	t.Helper()
	if got, err := iprange.Parse(r.String()); err != nil || got != r {
		t.Fatalf("Parse(%q) = %v, %v", r.String(), got, err)
	}

	text, _ := r.MarshalText()
	var rt iprange.IPRange
	if err := rt.UnmarshalText(text); err != nil || rt != r {
		t.Fatalf("UnmarshalText(%q) = %v, %v, want %v", text, rt, err, r)
	}

	bin, _ := r.MarshalBinary()
	var rb iprange.IPRange
	if err := rb.UnmarshalBinary(bin); err != nil || rb != r {
		t.Fatalf("UnmarshalBinary(%x) = %v, %v, want %v", bin, rb, err, r)
	}

	if b, _ := r.AppendText([]byte("x")); !bytes.Equal(b, append([]byte("x"), text...)) {
		t.Fatalf("AppendText = %q", b)
	}
	if b, _ := r.AppendBinary([]byte("x")); !bytes.Equal(b, append([]byte("x"), bin...)) {
		t.Fatalf("AppendBinary = %x", b)
	}
}

func cmpBounds(a, b iprange.IPRange) int {
	ad, alo, ahi := a.Bounds()
	bd, blo, bhi := b.Bounds()
	if c := cmp.Compare(ad, bd); c != 0 {
		return c
	}
	if c := cmp128(alo, blo); c != 0 {
		return c
	}
	return cmp128(bhi, ahi)
}

func cmp128(a, b iprange.Uint128) int {
	if c := cmp.Compare(a.Hi, b.Hi); c != 0 {
		return c
	}
	return cmp.Compare(a.Lo, b.Lo)
}

// FuzzParse checks that Parse never panics, and that everything it
// accepts survives the text and binary roundtrips.
func FuzzParse(f *testing.F) {
	for _, s := range []string{
		"", "1.2.3.4", "10.0.0.5/8", "1.2.3.4-1.2.3.9", "::/0", "::ffff:1.2.3.4",
		"fe80::1%eth0", "1.2.3.4-::1", "2001:db8::1-2001:db8::f6", "-", "/", "1.2.3.4--1.2.3.5",
	} {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, s string) {
		r, err := iprange.Parse(s)
		if err != nil {
			if r.IsValid() {
				t.Fatalf("Parse(%q) returned valid %v with error %v", s, r, err)
			}
			return
		}
		if !r.IsValid() {
			t.Fatalf("Parse(%q) returned invalid range without error", s)
		}
		checkRoundtrips(t, r)
	})
}

// FuzzUnmarshalBinary checks that arbitrary binary data never panics and
// that every accepted value is valid and survives the roundtrip.
func FuzzUnmarshalBinary(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{1, 2, 3, 4, 1, 2, 3, 5})
	f.Add([]byte{1, 2, 3, 5, 1, 2, 3, 4})
	f.Add(make([]byte, 32))

	f.Fuzz(func(t *testing.T, data []byte) {
		r := iprange.MustParse("::/0") // must be overwritten
		if err := r.UnmarshalBinary(data); err != nil {
			if r.IsValid() {
				t.Fatalf("UnmarshalBinary(%x) left %v with error %v", data, r, err)
			}
			return
		}
		if len(data) == 0 {
			if r.IsValid() {
				t.Fatalf("UnmarshalBinary(empty) = %v", r)
			}
			return
		}
		if b, _ := r.MarshalBinary(); !bytes.Equal(b, data) {
			t.Fatalf("MarshalBinary(UnmarshalBinary(%x)) = %x", data, b)
		}
	})
}
