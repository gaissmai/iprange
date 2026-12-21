package iprange_test

import (
	"fmt"
	"net/netip"
	"slices"

	"github.com/gaissmai/iprange"
)

// Example_dualStack shows how IPv4 and IPv6 ranges live side by side.
//
// IPv4-mapped IPv6 addresses like ::ffff:192.0.2.1 are IPv6, as in
// net/netip. A dual-stack listener reports IPv4 clients in this form, so
// unmap such an address before matching it against IPv4 ranges.
func Example_dualStack() {
	acl := []iprange.IPRange{
		iprange.MustParse("2001:db8::/32"),
		iprange.MustParse("192.0.2.0/24"),
		iprange.MustParse("192.0.3.0/24"), // adjacent to 192.0.2.0/24
	}

	// a range has one family
	_, err := iprange.Parse("192.0.2.0-::ffff:192.0.2.255")
	fmt.Println(err)

	// a mapped address matches no IPv4 range, unless unmapped
	client := netip.MustParseAddr("::ffff:192.0.2.1")
	fmt.Println(acl[1].Contains(client), acl[1].Contains(client.Unmap()))

	// Compare sorts IPv4 before IPv6
	slices.SortFunc(acl, iprange.IPRange.Compare)
	fmt.Println(acl)

	// Merge joins within a family, never across: the adjacent IPv4
	// ranges become one, ::/0 swallows only the IPv6 range
	fmt.Println(iprange.Merge(append(acl, iprange.MustParse("::/0"))))

	// Output:
	// iprange: parsing "192.0.2.0-::ffff:192.0.2.255": addresses of different families
	// false true
	// [192.0.2.0/24 192.0.3.0/24 2001:db8::/32]
	// [192.0.2.0/23 ::/0]
}
