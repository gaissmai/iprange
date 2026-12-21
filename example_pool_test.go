package iprange_test

import (
	"fmt"
	"net/netip"

	"github.com/gaissmai/iprange"
)

// nextFree returns the first free block of prefix length bits in the
// free ranges, and the prefix of the free space it is cut from; ok is
// false if no free range holds such a block.
//
// Prefixes splits a free range into the largest prefixes possible, so a
// prefix p of the decomposition can be larger than the block wanted, a
// /25 when a /26 is asked. The block is then the first /26 in p: it
// starts at the address of p and has the longer length. Only if p has
// the length asked for, the block is p itself.
//
// The start of p is a valid start for the block: a prefix of the
// decomposition starts at a multiple of its own size, and so at a
// multiple of the size of every smaller block.
func nextFree(free []iprange.IPRange, bits int) (block, from netip.Prefix, ok bool) {
	for _, r := range free {
		for p := range r.Prefixes() {
			if p.Bits() <= bits {
				return netip.PrefixFrom(p.Addr(), bits), p, true
			}
		}
	}
	return netip.Prefix{}, netip.Prefix{}, false
}

// Example_pool finds the free address space in a pool and allocates /26
// blocks from it, one after the other, as an IPAM does.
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

	// The first two blocks are prefixes of the decomposition as they are:
	// 10.0.0.151-10.0.0.255 is no /26, but its aligned tail 10.0.0.192/26
	// is, and 10.0.2.0/26 is free as a whole. The third block is cut from
	// the larger prefix 10.0.2.128/25: its first /26.
	for range 3 {
		block, from, ok := nextFree(free, 26)
		if !ok {
			fmt.Println("pool exhausted")
			return
		}
		fmt.Println("allocate", block, "from", from)

		// the block is used now, the free space shrinks
		used = append(used, iprange.FromPrefix(block))
		free = pool.Remove(used)
	}
	fmt.Println("free:", free)

	// Output:
	// free: [10.0.0.151-10.0.0.255 10.0.2.0/26 10.0.2.128-10.0.3.255]
	// free addresses: 553 of 1024
	// allocate 10.0.0.192/26 from 10.0.0.192/26
	// allocate 10.0.2.0/26 from 10.0.2.0/26
	// allocate 10.0.2.128/26 from 10.0.2.128/25
	// free: [10.0.0.151-10.0.0.191 10.0.2.192-10.0.3.255]
}
