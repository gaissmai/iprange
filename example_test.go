package iprange_test

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"slices"

	"github.com/gaissmai/iprange"
)

func ExampleParse() {
	for _, s := range []string{
		"192.168.1.0/24",
		"192.168.1.7/24", // host bits are masked
		"10.0.0.1-10.0.0.5",
		"10.0.0.0-10.0.0.255",
		"8.8.8.8",
		"2001:db8::1-2001:db8::ff",
		"10.0.0.5-10.0.0.1",
	} {
		r, err := iprange.Parse(s)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Printf("%-26s %s\n", s, r)
	}

	// Output:
	// 192.168.1.0/24             192.168.1.0/24
	// 192.168.1.7/24             192.168.1.0/24
	// 10.0.0.1-10.0.0.5          10.0.0.1-10.0.0.5
	// 10.0.0.0-10.0.0.255        10.0.0.0/24
	// 8.8.8.8                    8.8.8.8/32
	// 2001:db8::1-2001:db8::ff   2001:db8::1-2001:db8::ff
	// iprange: parsing "10.0.0.5-10.0.0.1": last address less than first
}

func ExampleNew() {
	r, err := iprange.New(netip.MustParseAddr("192.168.1.5"), netip.MustParseAddr("192.168.1.10"))
	fmt.Println(r, err)

	_, err = iprange.New(netip.MustParseAddr("192.168.1.5"), netip.MustParseAddr("::1"))
	fmt.Println(err)

	// Output:
	// 192.168.1.5-192.168.1.10 <nil>
	// iprange: addresses of different families
}

func ExampleFromAddr() {
	acl := []iprange.IPRange{
		iprange.MustParse("10.0.0.0/8"),
		iprange.MustParse("192.168.0.10-192.168.0.20"),
	}

	ip := netip.MustParseAddr("192.168.0.15")
	for _, r := range acl {
		if r.Covers(iprange.FromAddr(ip)) {
			fmt.Println(ip, "in", r)
		}
	}

	// Output:
	// 192.168.0.15 in 192.168.0.10-192.168.0.20
}

func ExampleIPRange_Prefixes() {
	r := iprange.MustParse("10.0.0.6-10.0.0.99")
	for p := range r.Prefixes() {
		fmt.Println(p)
	}

	// Output:
	// 10.0.0.6/31
	// 10.0.0.8/29
	// 10.0.0.16/28
	// 10.0.0.32/27
	// 10.0.0.64/27
	// 10.0.0.96/30
}

func ExampleIPRange_Size() {
	pool := iprange.MustParse("10.0.0.0/22")
	leases := []iprange.IPRange{
		iprange.MustParse("10.0.0.10-10.0.0.200"),
		iprange.MustParse("10.0.1.0/24"),
		iprange.MustParse("10.0.0.100-10.0.0.250"), // overlaps
	}

	var used float64
	for _, r := range iprange.Merge(leases) {
		used += r.Size()
	}
	fmt.Printf("%.0f of %.0f addresses used, %.1f%%\n", used, pool.Size(), 100*used/pool.Size())

	v6 := iprange.MustParse("2001:db8::/32")
	fmt.Printf("%v has %g addresses\n", v6, v6.Size())

	// Output:
	// 497 of 1024 addresses used, 48.5%
	// 2001:db8::/32 has 7.922816251426434e+28 addresses
}

func ExampleIPRange_Bits() {
	for _, s := range []string{
		"10.0.0.0/24",
		"10.0.0.0-10.0.2.255",
		"10.0.0.1",
		"2001:db8::/48",
		"2001:db8::-2001:db8:2:ffff:ffff:ffff:ffff:ffff",
	} {
		r := iprange.MustParse(s)
		fmt.Printf("%-48s %.3f\n", r, r.Bits())
	}

	// Output:
	// 10.0.0.0/24                                      24.000
	// 10.0.0.0-10.0.2.255                              22.415
	// 10.0.0.1/32                                      32.000
	// 2001:db8::/48                                    48.000
	// 2001:db8::-2001:db8:2:ffff:ffff:ffff:ffff:ffff   46.415
}

func ExampleIPRange_Compare() {
	rs := []iprange.IPRange{
		iprange.MustParse("2001:db8::/32"),
		iprange.MustParse("10.0.0.0/16"),
		iprange.MustParse("10.0.0.0/8"),
		iprange.MustParse("10.0.0.5-10.0.0.9"),
	}
	slices.SortFunc(rs, iprange.IPRange.Compare)
	fmt.Println(rs)

	// Output:
	// [10.0.0.0/8 10.0.0.0/16 10.0.0.5-10.0.0.9 2001:db8::/32]
}

func ExampleMerge() {
	rs := []iprange.IPRange{
		iprange.MustParse("10.0.0.0/25"),
		iprange.MustParse("10.0.0.128/25"), // adjacent
		iprange.MustParse("10.0.1.5-10.0.1.9"),
		iprange.MustParse("10.0.1.7-10.0.1.20"), // overlaps
		iprange.MustParse("2001:db8::/32"),
		iprange.MustParse("2001:db8:1::/48"), // covered
	}
	fmt.Println(iprange.Merge(rs))

	// Output:
	// [10.0.0.0/24 10.0.1.5-10.0.1.20 2001:db8::/32]
}

func ExampleIPRange_Remove() {
	r := iprange.MustParse("10.0.0.0/24")
	rest := r.Remove([]iprange.IPRange{
		iprange.MustParse("10.0.0.0/26"),
		iprange.MustParse("10.0.0.100-10.0.0.199"),
	})
	fmt.Println(rest)

	// Output:
	// [10.0.0.64-10.0.0.99 10.0.0.200-10.0.0.255]
}

func ExampleIPRange_Intersect() {
	a := iprange.MustParse("10.0.0.0-10.0.0.100")
	b := iprange.MustParse("10.0.0.64/26")
	fmt.Println(a.Intersect(b))

	// Output:
	// 10.0.0.64-10.0.0.100 true
}

func ExampleIPRange_UnmarshalText() {
	type Config struct {
		Allowed []iprange.IPRange `json:"allowed"`
	}

	var c Config
	data := []byte(`{"allowed": ["10.0.0.1-10.0.0.10", "2001:db8::/32"]}`)
	if err := json.Unmarshal(data, &c); err != nil {
		fmt.Println(err)
	}
	fmt.Println(c.Allowed)

	out, _ := json.Marshal(c)
	fmt.Println(string(out))

	// Output:
	// [10.0.0.1-10.0.0.10 2001:db8::/32]
	// {"allowed":["10.0.0.1-10.0.0.10","2001:db8::/32"]}
}
