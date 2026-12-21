package iprange_test

import (
	"fmt"
	"strings"

	"github.com/gaissmai/iprange"
)

// A blocklist as it comes from several feeds: prefixes, ranges and single
// addresses, overlapping and duplicated, with comments and a typo.
const blocklist = `
# feed A
192.0.2.0/25
192.0.2.128-192.0.2.200
192.0.2.7          # already in 192.0.2.0/25
198.51.100.10-198.51.100.20

# feed B
198.51.100.21-198.51.100.40   # adjacent to the range above
2001:db8::/48
2001:db8:0:ff::/64            # covered by 2001:db8::/48
203.0.113.300
`

// Example_blocklist aggregates a blocklist: parse every line, merge the
// ranges, and write the result as the minimal list of CIDR prefixes, as a
// router or firewall configuration needs it.
func Example_blocklist() {
	var rs []iprange.IPRange
	// blocklist starts with a newline, so i is the line number
	for i, line := range strings.Split(blocklist, "\n") {
		line, _, _ = strings.Cut(line, "#")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		r, err := iprange.Parse(line)
		if err != nil {
			fmt.Printf("line %d: %v\n", i, err)
			continue
		}
		rs = append(rs, r)
	}

	merged := iprange.Merge(rs)
	fmt.Println(len(rs), "entries,", len(merged), "ranges:")
	for _, r := range merged {
		fmt.Println(" ", r)
	}

	fmt.Println("as prefixes:")
	for _, r := range merged {
		for p := range r.Prefixes() {
			fmt.Println(" ", p)
		}
	}

	// Output:
	// line 11: iprange: parsing "203.0.113.300": ParseAddr("203.0.113.300"): IPv4 field has value >255
	// 7 entries, 3 ranges:
	//   192.0.2.0-192.0.2.200
	//   198.51.100.10-198.51.100.40
	//   2001:db8::/48
	// as prefixes:
	//   192.0.2.0/25
	//   192.0.2.128/26
	//   192.0.2.192/29
	//   192.0.2.200/32
	//   198.51.100.10/31
	//   198.51.100.12/30
	//   198.51.100.16/28
	//   198.51.100.32/29
	//   198.51.100.40/32
	//   2001:db8::/48
}
