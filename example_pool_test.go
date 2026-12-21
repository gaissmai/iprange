package iprange_test

import (
	"fmt"
	"net/netip"

	"github.com/gaissmai/iprange"
)

// nextFree returns the first free block of prefix length bits in the
// free ranges, or false if no free range holds one.
func nextFree(free []iprange.IPRange, bits int) (netip.Prefix, bool) {
	for _, r := range free {
		for p := range r.Prefixes() {
			// a prefix of the decomposition is aligned to its own size,
			// so its first block of a longer length starts at its address
			if p.Bits() <= bits {
				return netip.PrefixFrom(p.Addr(), bits), true
			}
		}
	}
	return netip.Prefix{}, false
}

// Example_pool finds the free address space in a pool and allocates the
// next free /26 from it, as an IPAM does.
func Example_pool() {
	pool := iprange.MustParse("10.0.0.0/22")
	used := []iprange.IPRange{
		iprange.MustParse("10.0.0.0/25"),
		iprange.MustParse("10.0.0.128-10.0.0.150"),
		iprange.MustParse("10.0.1.0/24"),
		iprange.MustParse("10.0.2.64/26"),
	}

	free := pool.Remove(used)
	fmt.Println("free:", free)

	total := 0.0
	for _, r := range free {
		total += r.Size()
	}
	fmt.Println("free addresses:", total, "of", pool.Size())

	// the gap 10.0.0.151-10.0.0.255 is no /26, but its aligned tail
	// 10.0.0.192/26 is, and it comes first
	p, ok := nextFree(free, 26)
	fmt.Println("next /26:", p, ok)

	// allocate it: the free space shrinks
	free = pool.Remove(append(used, iprange.FromPrefix(p)))
	fmt.Println("free:", free)

	// Output:
	// free: [10.0.0.151-10.0.0.255 10.0.2.0/26 10.0.2.128-10.0.3.255]
	// free addresses: 553 of 1024
	// next /26: 10.0.0.192/26 true
	// free: [10.0.0.151-10.0.0.191 10.0.2.0/26 10.0.2.128-10.0.3.255]
}
