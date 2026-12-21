package iprange_test

import (
	"math/rand/v2"
	"net/netip"
	"strconv"
	"testing"

	"github.com/gaissmai/iprange"
)

var (
	sink   iprange.IPRange
	sinkRs []iprange.IPRange
	sinkS  string
	sinkF  float64
	sinkB  []byte
)

func BenchmarkParse(b *testing.B) {
	for _, s := range []string{
		"10.0.0.0/8",
		"10.0.0.1-10.0.0.99",
		"2001:db8::/32",
		"2001:db8::1-2001:db8::f6",
	} {
		b.Run(s, func(b *testing.B) {
			for b.Loop() {
				sink, _ = iprange.Parse(s)
			}
		})
	}
}

func BenchmarkString(b *testing.B) {
	for _, s := range []string{
		"10.0.0.0/8",
		"10.0.0.1-10.0.0.99",
		"2001:db8::/32",
		"2001:db8::1-2001:db8::f6",
	} {
		r := iprange.MustParse(s)
		b.Run(s, func(b *testing.B) {
			for b.Loop() {
				sinkS = r.String()
			}
		})
	}
}

func BenchmarkMarshalBinary(b *testing.B) {
	for _, s := range []string{
		"10.0.0.1-10.0.0.99",
		"2001:db8::1-2001:db8::f6",
	} {
		r := iprange.MustParse(s)
		b.Run(s, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				sinkB, _ = r.MarshalBinary()
			}
		})
	}
}

func BenchmarkSize(b *testing.B) {
	for _, s := range []string{
		"10.0.0.1-10.0.0.99",
		"2001:db8::1-2001:db8:ffff::f6",
	} {
		r := iprange.MustParse(s)
		b.Run(s, func(b *testing.B) {
			for b.Loop() {
				sinkF = r.Size()
			}
		})
	}
}

// randomRanges returns n random IPv4 ranges with a fixed seed, most of
// them small, so that they overlap only sometimes.
func randomRanges(n int) []iprange.IPRange {
	prng := rand.New(rand.NewPCG(42, 42))
	rs := make([]iprange.IPRange, n)
	for i := range rs {
		a := prng.Uint32()
		b := a + prng.Uint32N(1<<16)
		if b < a {
			b = ^uint32(0)
		}
		r, _ := iprange.New(addr4(a), addr4(b))
		rs[i] = r
	}
	return rs
}

func addr4(u uint32) netip.Addr {
	return netip.AddrFrom4([4]byte{byte(u >> 24), byte(u >> 16), byte(u >> 8), byte(u)})
}

func BenchmarkMerge(b *testing.B) {
	for _, n := range []int{10, 1_000, 100_000} {
		rs := randomRanges(n)
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			for b.Loop() {
				sinkRs = iprange.Merge(rs)
			}
		})
	}
}

// BenchmarkMergeSorted merges input that is already sorted and disjoint,
// as from a curated list.
func BenchmarkMergeSorted(b *testing.B) {
	for _, n := range []int{10, 1_000, 100_000} {
		rs := iprange.Merge(randomRanges(n))
		b.Run(strconv.Itoa(len(rs)), func(b *testing.B) {
			for b.Loop() {
				sinkRs = iprange.Merge(rs)
			}
		})
	}
}

func BenchmarkRemove(b *testing.B) {
	all := iprange.MustParse("0.0.0.0/0")
	for _, n := range []int{10, 1_000, 100_000} {
		rs := randomRanges(n)
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			for b.Loop() {
				sinkRs = all.Remove(rs)
			}
		})
	}
}

func BenchmarkPrefixes(b *testing.B) {
	r := iprange.MustParse("10.0.0.1-10.255.255.254")
	for b.Loop() {
		for p := range r.Prefixes() {
			_ = p
		}
	}
}
