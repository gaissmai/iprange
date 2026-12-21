package iprange_test

import (
	"math"
	"math/big"
	"net/netip"
	"slices"
	"strings"
	"testing"

	"github.com/gaissmai/iprange"
)

func TestParse(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in   string
		want string // String of the result
	}{
		{"10.0.0.0/8", "10.0.0.0/8"},
		{"10.0.0.5/8", "10.0.0.0/8"},           // host bits masked
		{"2001:db8::1/32", "2001:db8::/32"},    // host bits masked
		{"1.2.3.4", "1.2.3.4/32"},              // single address
		{"1.2.3.4-1.2.3.4", "1.2.3.4/32"},      // single address as range
		{"10.0.0.0-10.0.0.255", "10.0.0.0/24"}, // range of a prefix
		{"10.0.0.1-10.0.0.255", "10.0.0.1-10.0.0.255"},
		{"::ffff:1.2.3.4", "::ffff:1.2.3.4/128"}, // IPv4-mapped is IPv6
		{"::/0", "::/0"},
		{"0.0.0.0-255.255.255.255", "0.0.0.0/0"},
	}
	for _, tt := range tests {
		r, err := iprange.Parse(tt.in)
		if err != nil {
			t.Errorf("Parse(%q): unexpected error %v", tt.in, err)
			continue
		}
		if got := r.String(); got != tt.want {
			t.Errorf("Parse(%q) = %s, want %s", tt.in, got, tt.want)
		}
	}
}

func TestParseErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in, want string // want is a substring of the error
	}{
		{"", "empty string"},
		{"1.2.3.4-1.2.3.3", "last address less than first"},
		{"1.2.3.4-::1", "different families"},
		{"1.2.3.4-::ffff:1.2.3.5", "different families"},
		{"fe80::1%eth0", "zone"},
		{"fe80::1-fe80::2%eth0", "zone"},
		{"1.2.3.4-", "ParseAddr"},
		{"10.0.0.0/33", "ParsePrefix"},
	}
	for _, tt := range tests {
		r, err := iprange.Parse(tt.in)
		if err == nil {
			t.Errorf("Parse(%q) = %v, want error", tt.in, r)
			continue
		}
		if r.IsValid() {
			t.Errorf("Parse(%q) returned valid %v with error", tt.in, r)
		}
		msg := err.Error()
		if !strings.HasPrefix(msg, "iprange: ") || !strings.Contains(msg, tt.want) {
			t.Errorf("Parse(%q) error %q, want prefix %q and %q", tt.in, msg, "iprange: ", tt.want)
		}
	}
}

func TestMustParsePanics(t *testing.T) {
	t.Parallel()
	defer func() {
		if recover() == nil {
			t.Error("MustParse of invalid input didn't panic")
		}
	}()
	iprange.MustParse("invalid")
}

func TestNewErrorPrefix(t *testing.T) {
	t.Parallel()
	_, err := iprange.New(mustParseAddr("1.2.3.5"), mustParseAddr("1.2.3.4"))
	if err == nil || !strings.HasPrefix(err.Error(), "iprange: ") {
		t.Errorf("New error %v, want prefix %q", err, "iprange: ")
	}
}

func TestFromAddr(t *testing.T) {
	t.Parallel()
	r := iprange.FromAddr(mustParseAddr("fe80::1%eth0"))
	if want := iprange.MustParse("fe80::1"); r != want {
		t.Errorf("FromAddr drops zone: got %v, want %v", r, want)
	}
	if !r.IsSingleIP() {
		t.Errorf("FromAddr(%v).IsSingleIP() = false", r)
	}
	if r := iprange.FromAddr(netip.Addr{}); r.IsValid() {
		t.Errorf("FromAddr(invalid) = %v, want invalid", r)
	}
}

func TestZeroValue(t *testing.T) {
	t.Parallel()
	var z iprange.IPRange
	r := iprange.MustParse("10.0.0.0/8")

	switch {
	case z.IsValid(), z.Is4(), z.Is6(), z.IsSingleIP():
		t.Error("zero value: IsValid, Is4, Is6 or IsSingleIP is true")
	case z.First().IsValid(), z.Last().IsValid():
		t.Error("zero value: First or Last is valid")
	case z.String() != "invalid IPRange":
		t.Errorf("zero value: String() = %q", z.String())
	case z.Size() != 0, z.Bits() != -1:
		t.Errorf("zero value: Size() = %v, Bits() = %v", z.Size(), z.Bits())
	case z.Contains(netip.Addr{}), z.Contains(mustParseAddr("10.0.0.1")):
		t.Error("zero value: Contains is true")
	case z.Covers(iprange.IPRange{}), z.Covers(r), r.Covers(z):
		t.Error("zero value: Covers is true")
	case z.Overlaps(iprange.IPRange{}), z.Overlaps(r), r.Overlaps(z):
		t.Error("zero value: Overlaps is true")
	case z.Compare(iprange.IPRange{}) != 0, z.Compare(r) != -1, r.Compare(z) != 1:
		t.Error("zero value: wrong Compare")
	case z.Remove(nil) != nil, len(slices.Collect(z.Prefixes())) != 0:
		t.Error("zero value: Remove or Prefixes not empty")
	}
	if _, ok := z.Prefix(); ok {
		t.Error("zero value: Prefix ok")
	}
	if _, ok := z.Intersect(iprange.IPRange{}); ok {
		t.Error("zero value: Intersect ok")
	}
	if b, _ := z.MarshalText(); len(b) != 0 {
		t.Errorf("zero value: MarshalText = %q", b)
	}
	if b, _ := z.MarshalBinary(); len(b) != 0 {
		t.Errorf("zero value: MarshalBinary = %v", b)
	}
	if _, lo, hi := z.Bounds(); !less128(hi, lo) {
		t.Errorf("zero value: Bounds lo %v <= hi %v", lo, hi)
	}
}

func TestFamilies(t *testing.T) {
	t.Parallel()
	v4 := iprange.MustParse("1.2.3.0/24")
	v6 := iprange.MustParse("::ffff:1.2.3.0/120")

	if !v4.Is4() || v4.Is6() || v6.Is4() || !v6.Is6() {
		t.Error("Is4/Is6 wrong")
	}
	a4, a6 := mustParseAddr("1.2.3.4"), mustParseAddr("::ffff:1.2.3.4")
	if !v4.Contains(a4) || v4.Contains(a6) || v6.Contains(a4) || !v6.Contains(a6) {
		t.Error("Contains mixes families")
	}
	if v4.Overlaps(v6) || v4.Covers(v6) || v6.Covers(v4) {
		t.Error("Overlaps/Covers mix families")
	}
	if got := iprange.Merge([]iprange.IPRange{v6, v4}); !slices.Equal(got, []iprange.IPRange{v4, v6}) {
		t.Errorf("Merge mixed families = %v", got)
	}
	if d4, _, _ := v4.Bounds(); d4 != 0 {
		t.Errorf("IPv4 domain %d, want 0", d4)
	}
	if d6, _, _ := v6.Bounds(); d6 != 1 {
		t.Errorf("IPv6 domain %d, want 1", d6)
	}
}

func TestContains(t *testing.T) {
	t.Parallel()
	r := iprange.MustParse("fe80::1-fe80::9")
	tests := []struct {
		addr netip.Addr
		want bool
	}{
		{mustParseAddr("fe80::1"), true},
		{mustParseAddr("fe80::5"), true},
		{mustParseAddr("fe80::9"), true},
		{mustParseAddr("fe80::"), false},
		{mustParseAddr("fe80::a"), false},
		{mustParseAddr("fe80::5%eth0"), false}, // zone, as netip.Prefix.Contains
		{netip.Addr{}, false},
	}
	for _, tt := range tests {
		if got := r.Contains(tt.addr); got != tt.want {
			t.Errorf("%v.Contains(%v) = %v, want %v", r, tt.addr, got, tt.want)
		}
	}
}

func TestRelations(t *testing.T) {
	t.Parallel()
	tests := []struct {
		a, b            string
		covers, overlap bool
		inter           string // "" for no intersection
	}{
		{"10.0.0.0/8", "10.1.0.0/16", true, true, "10.1.0.0/16"},
		{"10.1.0.0/16", "10.0.0.0/8", false, true, "10.1.0.0/16"},
		{"10.0.0.0/8", "10.0.0.0/8", true, true, "10.0.0.0/8"},
		{"1.0.0.0-1.0.0.10", "1.0.0.10-1.0.0.20", false, true, "1.0.0.10/32"},
		{"1.0.0.5-1.0.0.20", "1.0.0.0-1.0.0.10", false, true, "1.0.0.5-1.0.0.10"},
		{"1.0.0.0-1.0.0.9", "1.0.0.10-1.0.0.20", false, false, ""}, // adjacent
		{"1.0.0.0/8", "2.0.0.0/8", false, false, ""},
	}
	for _, tt := range tests {
		a, b := iprange.MustParse(tt.a), iprange.MustParse(tt.b)
		if got := a.Covers(b); got != tt.covers {
			t.Errorf("%v.Covers(%v) = %v, want %v", a, b, got, tt.covers)
		}
		if got := a.Overlaps(b); got != tt.overlap {
			t.Errorf("%v.Overlaps(%v) = %v, want %v", a, b, got, tt.overlap)
		}
		got, ok := a.Intersect(b)
		switch {
		case tt.inter == "" && ok:
			t.Errorf("%v.Intersect(%v) = %v, want none", a, b, got)
		case tt.inter != "" && (!ok || got != iprange.MustParse(tt.inter)):
			t.Errorf("%v.Intersect(%v) = %v, %v, want %s", a, b, got, ok, tt.inter)
		}
	}
}

func TestCompare(t *testing.T) {
	t.Parallel()
	// sorted: first ascending, last descending, IPv4 before IPv6
	sorted := []iprange.IPRange{
		{},
		iprange.MustParse("0.0.0.0/0"),
		iprange.MustParse("10.0.0.0/8"),
		iprange.MustParse("10.0.0.0/16"),
		iprange.MustParse("10.0.0.1-10.0.0.9"),
		iprange.MustParse("10.0.0.1"),
		iprange.MustParse("11.0.0.0/8"),
		iprange.MustParse("::/0"),
		iprange.MustParse("::ffff:0.0.0.0/96"),
		iprange.MustParse("2001:db8::/32"),
	}
	for i, a := range sorted {
		for j, b := range sorted {
			want := 0
			switch {
			case i < j:
				want = -1
			case i > j:
				want = 1
			}
			if got := a.Compare(b); got != want {
				t.Errorf("%v.Compare(%v) = %d, want %d", a, b, got, want)
			}
		}
	}

	shuffled := slices.Clone(sorted)
	slices.Reverse(shuffled)
	slices.SortFunc(shuffled, iprange.IPRange.Compare)
	if !slices.Equal(shuffled, sorted) {
		t.Errorf("SortFunc with Compare = %v", shuffled)
	}
}

func TestSizeBits(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in   string
		size float64
		bits float64
	}{
		{"1.2.3.4", 1, 32},
		{"10.0.0.0/24", 256, 24},
		{"10.0.0.0-10.0.2.255", 768, 32 - math.Log2(768)},
		{"0.0.0.0/0", 1 << 32, 0},
		{"::1", 1, 128},
		{"2001:db8::/64", 1 << 64, 64},
		{"::/1", math.Ldexp(1, 127), 1},
		{"::/0", math.Ldexp(1, 128), 0},
		{"::-::ffff", 1 << 16, 112},
	}
	for _, tt := range tests {
		r := iprange.MustParse(tt.in)
		if got := r.Size(); got != tt.size {
			t.Errorf("%v.Size() = %v, want %v", r, got, tt.size)
		}
		if got := r.Bits(); got != tt.bits {
			t.Errorf("%v.Bits() = %v, want %v", r, got, tt.bits)
		}
	}

	// Bits is the prefix length for every prefix
	for _, s := range []string{"0.0.0.0/0", "10.0.0.0/13", "1.2.3.4/32", "::/0", "2001:db8::/47", "::/128"} {
		p := mustParsePrefix(s)
		if got := iprange.FromPrefix(p).Bits(); got != float64(p.Bits()) {
			t.Errorf("FromPrefix(%v).Bits() = %v, want %d", p, got, p.Bits())
		}
	}
}

// TestSizeRounding checks the correct rounding of counts above 2^53
// against math/big, which rounds to nearest even.
func TestSizeRounding(t *testing.T) {
	t.Parallel()
	tests := []string{
		"::-::1f:ffff:ffff:ffff", // 2^53, exact
		"::-::20:0:0:0",          // 2^53+1, tie, rounds down to even
		"::-::20:0:0:1",          // 2^53+2, exact
		"::-::20:0:0:2",          // 2^53+3, tie, rounds up to even
		"::-ffff:ffff:ffff:ffff:ffff:ffff:ffff:fffe",  // 2^128-1
		"::1-ffff:ffff:ffff:ffff:ffff:ffff:ffff:ffff", // 2^128-1
		"::-::1:0:0:0:0",        // 2^64+1, 1 below the sticky bit
		"::-8000:0:0:8:0:0:0:0", // dropped bits only in lo
		"::-20:0:0:1::",         // (2^53+1)*2^64 + 1, rounding hi and lo separately fails
		"1:2:3:4:5:6:7:8-8:7:6:5:4:3:2:1",
		"::ffff:0:0-ffff::",
	}
	for _, s := range tests {
		r := iprange.MustParse(s)
		if got, want := r.Size(), bigSize(r); got != want {
			t.Errorf("%v.Size() = %v, want %v", r, got, want)
		}
	}
}

func TestBounds(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in     string
		dom    uint8
		lo, hi iprange.Uint128
	}{
		{"0.0.0.0/0", 0, iprange.Uint128{0, 0}, iprange.Uint128{0, 0xffff_ffff}},
		{"10.0.0.1-10.0.0.9", 0, iprange.Uint128{0, 0x0a00_0001}, iprange.Uint128{0, 0x0a00_0009}},
		{"::/0", 1, iprange.Uint128{0, 0}, iprange.Uint128{math.MaxUint64, math.MaxUint64}},
		{"2001:db8::/64", 1, iprange.Uint128{0x2001_0db8_0000_0000, 0}, iprange.Uint128{0x2001_0db8_0000_0000, math.MaxUint64}},
		{"::ffff:1.2.3.4", 1, iprange.Uint128{0, 0xffff_0102_0304}, iprange.Uint128{0, 0xffff_0102_0304}},
	}
	for _, tt := range tests {
		dom, lo, hi := iprange.MustParse(tt.in).Bounds()
		if dom != tt.dom || lo != tt.lo || hi != tt.hi {
			t.Errorf("Bounds(%s) = %d, %x, %x, want %d, %x, %x", tt.in, dom, lo, hi, tt.dom, tt.lo, tt.hi)
		}
	}
}

func TestIsSingleIP(t *testing.T) {
	t.Parallel()
	for s, want := range map[string]bool{
		"1.2.3.4":           true,
		"1.2.3.4/32":        true,
		"::/128":            true,
		"1.2.3.4-1.2.3.5":   false,
		"10.0.0.0/31":       false,
		"::ffff:1.2.3.4":    true,
		"2001:db8::/127":    false,
		"2001:db8::1/128":   true,
		"255.255.255.255":   true,
		"0.0.0.0-0.0.0.0":   true,
		"0.0.0.0-0.0.0.1":   false,
		"::-::":             true,
		"::/0":              false,
		"fe80::1-fe80::1":   true,
		"fe80::1-fe80::2":   false,
		"10.0.0.0/8":        false,
		"10.0.0.9-10.0.0.9": true,
	} {
		if got := iprange.MustParse(s).IsSingleIP(); got != want {
			t.Errorf("%s.IsSingleIP() = %v, want %v", s, got, want)
		}
	}
}

func TestAllocs(t *testing.T) {
	r := iprange.MustParse("10.0.0.1-10.0.0.9")
	tests := []struct {
		name string
		max  float64
		f    func()
	}{
		{"Parse", 0, func() { _, _ = iprange.Parse("10.0.0.1-10.0.0.9") }},
		{"String", 1, func() { _ = r.String() }},
		{"AppendTo", 0, func() { var b [64]byte; _ = r.AppendTo(b[:0]) }},
		{"Size", 0, func() { _ = r.Size() }},
		{"Bounds", 0, func() { _, _, _ = r.Bounds() }},
		{"MarshalBinary", 1, func() { _, _ = r.MarshalBinary() }},
		{"MarshalBinary zero value", 0, func() { _, _ = iprange.IPRange{}.MarshalBinary() }},
	}
	for _, tt := range tests {
		if got := testing.AllocsPerRun(100, tt.f); got > tt.max {
			t.Errorf("%s: %v allocs, want <= %v", tt.name, got, tt.max)
		}
	}
}

// TestMarshalBinaryCap checks that MarshalBinary allocates exactly the
// length of the binary form.
func TestMarshalBinaryCap(t *testing.T) {
	for _, tt := range []struct {
		r    iprange.IPRange
		want int
	}{
		{iprange.MustParse("10.0.0.1-10.0.0.9"), 8},
		{iprange.MustParse("2001:db8::/32"), 32},
		{iprange.IPRange{}, 0},
	} {
		b, err := tt.r.MarshalBinary()
		if err != nil || len(b) != tt.want || cap(b) != tt.want {
			t.Errorf("%v.MarshalBinary(): len %d, cap %d, err %v, want len and cap %d",
				tt.r, len(b), cap(b), err, tt.want)
		}
	}
}

// bigSize returns the exact size of r, rounded to float64 by math/big.
func bigSize(r iprange.IPRange) float64 {
	a := new(big.Int).SetBytes(r.First().AsSlice())
	b := new(big.Int).SetBytes(r.Last().AsSlice())
	n := b.Sub(b, a)
	n.Add(n, big.NewInt(1))
	f, _ := new(big.Float).SetInt(n).Float64()
	return f
}

func less128(a, b iprange.Uint128) bool {
	return a.Hi < b.Hi || a.Hi == b.Hi && a.Lo < b.Lo
}

// TestBitsFloorIPv4 checks that math.Floor(Bits) is the length of the
// smallest prefix holding as many addresses, for counts at, just above
// and just below every power of two.
func TestBitsFloorIPv4(t *testing.T) {
	t.Parallel()
	first := mustParseAddr("0.0.0.0")
	for k := range 33 {
		for _, d := range []int64{-1, 0, 1} {
			n := int64(1)<<k + d
			if n < 1 || n > 1<<32 {
				continue
			}
			last := netip.AddrFrom4([4]byte{byte((n - 1) >> 24), byte((n - 1) >> 16), byte((n - 1) >> 8), byte(n - 1)})
			r, err := iprange.New(first, last)
			if err != nil {
				t.Fatal(err)
			}

			// smallest prefix length l with 2^(32-l) >= n
			want := 32
			for int64(1)<<(32-want) < n {
				want--
			}
			if got := math.Floor(r.Bits()); got != float64(want) {
				t.Errorf("%v: Floor(Bits()) = %v, want %d", r, got, want)
			}
		}
	}
}
