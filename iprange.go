package iprange

import (
	"encoding/binary"
	"errors"
	"fmt"
	"iter"
	"math"
	"math/bits"
	"net/netip"
	"strings"

	"github.com/gaissmai/extnetip"
)

// IPRange is an inclusive range of IP addresses of one address family,
// from First to Last.
//
// IPRange is a small value type like [netip.Prefix]: it is comparable,
// it can be used as a map key, and it doesn't allocate.
//
// The zero value is not a valid range. IsValid reports false for it,
// String returns "invalid IPRange", and all methods treat it as empty.
//
// Examples of ranges in their text form, see [Parse]:
//
//	10.0.0.3-10.0.17.134        arbitrary range
//	2001:db8::1-2001:db8::f6    arbitrary IPv6 range
//	192.168.0.0/24              range of a CIDR prefix
//	::1/128                     single address
type IPRange struct {
	first netip.Addr
	last  netip.Addr
}

// Parse parses s as an IPRange. s is one of:
//
//   - a CIDR prefix: "192.168.0.0/24", "2001:db8::/32"
//   - a range of two addresses: "192.168.2.3-192.168.7.255"
//   - a single address: "4.4.4.4", "::1"
//
// Host bits of a prefix are masked: "10.0.0.5/8" is the range of 10.0.0.0/8.
// A range must not span address families, must not have a zone, and its
// last address must not be less than the first.
//
// IPv4-mapped IPv6 addresses like "::ffff:1.2.3.4" are IPv6 addresses,
// as in [net/netip].
func Parse(s string) (IPRange, error) {
	r, err := parse(s)
	if err != nil {
		return IPRange{}, fmt.Errorf("iprange: parsing %q: %w", s, err)
	}
	return r, nil
}

func parse(s string) (IPRange, error) {
	if s == "" {
		return IPRange{}, errors.New("empty string")
	}

	// a CIDR prefix, netip rejects zones in a prefix
	if strings.Contains(s, "/") {
		p, err := netip.ParsePrefix(s)
		if err != nil {
			return IPRange{}, err
		}
		return FromPrefix(p), nil
	}

	// a range of two addresses
	if a, b, found := strings.Cut(s, "-"); found {
		first, err := netip.ParseAddr(a)
		if err != nil {
			return IPRange{}, err
		}
		last, err := netip.ParseAddr(b)
		if err != nil {
			return IPRange{}, err
		}
		return newRange(first, last)
	}

	// a single address
	addr, err := netip.ParseAddr(s)
	if err != nil {
		return IPRange{}, err
	}
	return newRange(addr, addr)
}

// MustParse calls [Parse] and panics on error.
// It is intended for tests and fixed configuration.
func MustParse(s string) IPRange {
	r, err := Parse(s)
	if err != nil {
		panic(err)
	}
	return r
}

// New returns the range from first to last.
//
// It returns an error if an address is invalid or has a zone, if the
// addresses are of different families, or if last is less than first.
// IPv4 and IPv4-mapped IPv6 addresses are of different families.
func New(first, last netip.Addr) (IPRange, error) {
	r, err := newRange(first, last)
	if err != nil {
		return IPRange{}, fmt.Errorf("iprange: %w", err)
	}
	return r, nil
}

func newRange(first, last netip.Addr) (IPRange, error) {
	switch {
	case !first.IsValid() || !last.IsValid():
		return IPRange{}, errors.New("invalid address")
	case first.Is4() != last.Is4():
		return IPRange{}, errors.New("addresses of different families")
	case first.Zone() != "" || last.Zone() != "":
		return IPRange{}, errors.New("address with zone")
	case last.Less(first):
		return IPRange{}, errors.New("last address less than first")
	}
	return IPRange{first, last}, nil
}

// FromPrefix returns the range of the addresses in p.
// Host bits of p are masked, as by [netip.Prefix.Masked].
// If p is invalid, FromPrefix returns the zero value.
func FromPrefix(p netip.Prefix) IPRange {
	// Range masks the host bits, and returns zero addresses, the zero
	// value of IPRange, for an invalid prefix
	first, last := extnetip.Range(p)
	return IPRange{first, last}
}

// FromAddr returns the range of the single address a.
// The zone of a is dropped. If a is invalid, FromAddr returns the zero value.
//
// FromAddr is the cheap way to look up an address in a collection of ranges,
// e.g. in an interval tree, see [IPRange.Bounds].
func FromAddr(a netip.Addr) IPRange {
	if !a.IsValid() {
		return IPRange{}
	}
	a = a.WithZone("")
	return IPRange{a, a}
}

// IsValid reports whether r is a valid range, i.e. not the zero value.
func (r IPRange) IsValid() bool {
	return r.first.IsValid()
}

// First returns the first address of r, or the zero [netip.Addr] if r is invalid.
func (r IPRange) First() netip.Addr { return r.first }

// Last returns the last address of r, or the zero [netip.Addr] if r is invalid.
func (r IPRange) Last() netip.Addr { return r.last }

// Is4 reports whether r is a range of IPv4 addresses.
func (r IPRange) Is4() bool { return r.first.Is4() }

// Is6 reports whether r is a range of IPv6 addresses,
// including IPv4-mapped IPv6 addresses.
func (r IPRange) Is6() bool { return r.first.Is6() }

// IsSingleIP reports whether r contains exactly one address.
func (r IPRange) IsSingleIP() bool {
	return r.IsValid() && r.first == r.last
}

// Prefix returns r as a [netip.Prefix] and true if r is exactly the range
// of a CIDR prefix. Otherwise it returns the zero prefix and false.
func (r IPRange) Prefix() (netip.Prefix, bool) {
	return extnetip.Prefix(r.first, r.last)
}

// Prefixes returns an iterator over the minimal set of CIDR prefixes
// that cover exactly the range r, in ascending order.
// It yields nothing if r is invalid.
func (r IPRange) Prefixes() iter.Seq[netip.Prefix] {
	return extnetip.All(r.first, r.last)
}

// Size returns the number of addresses in r, or 0 if r is invalid.
//
// The number of addresses in an IPv6 range needs up to 129 bits, the full
// IPv6 space has 2^128 addresses. Size therefore returns a float64. It is
// exact for every count up to 2^53, so for every IPv4 range, and for every
// power of two, so for the range of every prefix, ::/0 included. Other
// counts above 2^53 are rounded to the nearest float64, the relative error
// is below 2^-53.
//
// Sums, ratios and comparisons of sizes work as expected, e.g. the
// utilization of a pool:
//
//	used / pool.Size()
func (r IPRange) Size() float64 {
	if !r.IsValid() {
		return 0
	}

	if r.first.Is4() {
		a, b := r.first.As4(), r.last.As4()
		n := uint64(be32(b)) - uint64(be32(a)) + 1
		return float64(n)
	}

	aHi, aLo := split16(r.first.As16())
	bHi, bLo := split16(r.last.As16())

	// n = b - a + 1, in 128 bits
	lo, borrow := bits.Sub64(bLo, aLo, 0)
	hi, _ := bits.Sub64(bHi, aHi, borrow)
	lo, carry := bits.Add64(lo, 1, 0)
	hi, carry = bits.Add64(hi, 0, carry)

	if carry != 0 {
		// ::/0, the count 2^128 overflows 128 bits
		return pow2(128)
	}

	return u128ToFloat(hi, lo)
}

// Bits returns the prefix length of r, generalized to arbitrary ranges:
// the bit length of the address family minus the base 2 logarithm of
// [IPRange.Size],
//
//	32 - log2(r.Size())    for IPv4
//	128 - log2(r.Size())   for IPv6
//
// For the range of a prefix Bits is exactly the length of that prefix,
// e.g. 24 for 10.0.0.0/24, 32 for a single IPv4 address and 0 for ::/0.
// For other ranges it is a fraction between the lengths of the next
// larger and the next smaller prefix size:
//
//	10.0.0.0-10.0.2.255   768 addresses   Bits 22.415...
//
// math.Floor(r.Bits()) is the length of the smallest prefix that is big
// enough to hold as many addresses as r, here a /22 with 1024 addresses.
// Whether r fits into one such prefix depends on its alignment, see
// [IPRange.Prefixes]. This holds for every IPv4 range. For IPv6 it is
// limited by the precision of float64: a count just above a large power
// of two, e.g. 2^50+1, is not distinguishable from it, and Bits returns
// the integer of that power, 78, one prefix length too long.
//
// Bits returns -1 if r is invalid, as [netip.Prefix.Bits].
func (r IPRange) Bits() float64 {
	if !r.IsValid() {
		return -1
	}
	return float64(r.first.BitLen()) - math.Log2(r.Size())
}

// Contains reports whether r contains the address a.
//
// As for [netip.Prefix.Contains], an IPv4 address doesn't match an IPv6
// range and vice versa, IPv4-mapped IPv6 addresses included, and an address
// with a zone or an invalid address matches no range.
func (r IPRange) Contains(a netip.Addr) bool {
	return r.IsValid() && a.Zone() == "" &&
		r.first.Compare(a) <= 0 && r.last.Compare(a) >= 0
}

// Covers reports whether r contains all addresses of o.
// It reports false if r or o is invalid.
func (r IPRange) Covers(o IPRange) bool {
	return r.IsValid() && o.IsValid() &&
		r.first.Compare(o.first) <= 0 && r.last.Compare(o.last) >= 0
}

// Overlaps reports whether r and o have at least one address in common.
// It reports false if r or o is invalid.
func (r IPRange) Overlaps(o IPRange) bool {
	return r.IsValid() && o.IsValid() &&
		r.first.Compare(o.last) <= 0 && r.last.Compare(o.first) >= 0
}

// Compare returns an integer comparing r and o: -1 if r sorts before o,
// +1 if r sorts after o, and 0 if they are equal.
//
// Ranges sort by their first address ascending, then by their last address
// descending: a range sorts before the ranges it covers. IPv4 ranges sort
// before IPv6 ranges, the zero value sorts before all valid ranges.
//
// Use it with [slices.SortFunc]:
//
//	slices.SortFunc(rs, iprange.IPRange.Compare)
func (r IPRange) Compare(o IPRange) int {
	if c := r.first.Compare(o.first); c != 0 {
		return c
	}
	return o.last.Compare(r.last)
}

// Uint128 is the type of the bounds returned by [IPRange.Bounds].
// It is an alias of an unnamed struct, so it is identical to the bounds
// type of github.com/gaissmai/interval without importing it.
type Uint128 = struct{ Hi, Lo uint64 }

// Bounds returns r as an interval for github.com/gaissmai/interval:
// IPv4 ranges in domain 0, IPv6 ranges in domain 1, and the first and
// last address as unsigned 128 bit integers.
//
// The bounds of the zero value are invalid, lo > hi: an interval tree
// rejects it as an item and finds nothing for it as a query.
func (r IPRange) Bounds() (dom uint8, lo, hi Uint128) {
	switch {
	case r.first.Is4():
		a, b := r.first.As4(), r.last.As4()
		return 0, Uint128{0, uint64(be32(a))}, Uint128{0, uint64(be32(b))}
	case r.first.Is6():
		aHi, aLo := split16(r.first.As16())
		bHi, bLo := split16(r.last.As16())
		return 1, Uint128{aHi, aLo}, Uint128{bHi, bLo}
	default:
		return 0, Uint128{0, 1}, Uint128{0, 0}
	}
}

// be32 returns the big-endian value of a 4-byte address.
func be32(a [4]byte) uint32 {
	return binary.BigEndian.Uint32(a[:])
}

// split16 returns the big-endian value of a 16-byte address as two halves.
func split16(a [16]byte) (hi, lo uint64) {
	return binary.BigEndian.Uint64(a[:8]), binary.BigEndian.Uint64(a[8:])
}

// u128ToFloat returns hi*2^64 + lo rounded to the nearest float64.
//
// A direct float64(hi)*2^64 + float64(lo) rounds twice and may be off by
// one ulp. Instead take the 64 most significant bits, fold the dropped bits
// into the lowest bit as a sticky bit, and round only once: the sticky bit
// marks a dropped remainder, so ties are resolved correctly.
func u128ToFloat(hi, lo uint64) float64 {
	if hi == 0 {
		return float64(lo)
	}
	s := uint(bits.Len64(hi)) // significant bits in hi, 1..64
	m := hi<<(64-s) | lo>>s   // the top 64 bits; lo>>64 is 0 in Go
	if lo<<(64-s) != 0 {      // the s dropped bits of lo
		m |= 1
	}
	return float64(m) * pow2(s)
}

// pow2 returns 2^e for 0 <= e <= 1023, built from the bits of a float64:
// exact and much cheaper than math.Ldexp.
func pow2(e uint) float64 {
	return math.Float64frombits(uint64(1023+e) << 52)
}
