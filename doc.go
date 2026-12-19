// Package iprange extends [net/netip] with IPRange, an inclusive range of
// IP addresses of one address family.
//
// IPRange is to arbitrary ranges what [netip.Prefix] is to CIDR blocks:
// a small comparable value type with the same style of API. Ranges are
// created with [Parse], [MustParse], [New], [FromPrefix] and [FromAddr],
// and every range can be split into its minimal set of CIDR prefixes with
// [IPRange.Prefixes].
//
// The set operations [Merge], [IPRange.Remove] and [IPRange.Intersect]
// work on ranges of both families at once and return sorted, disjoint ranges.
//
// # Size
//
// An IPv6 range can hold up to 2^128 addresses, more than any Go integer
// type can count. [IPRange.Size] returns the count as a float64, exact for
// all IPv4 ranges and all prefix sized ranges. [IPRange.Bits] generalizes
// the prefix length to arbitrary ranges.
//
// # Address families
//
// IPv4 and IPv6 ranges never mix: a range has one family, and IPv4-mapped
// IPv6 addresses like ::ffff:1.2.3.4 are IPv6, as in [net/netip].
// Addresses with zones are rejected by [Parse] and [New]; [FromAddr]
// drops the zone.
//
// # Interval trees
//
// IPRange implements the interval of github.com/gaissmai/interval with
// [IPRange.Bounds], so a tree of ranges answers most specific and least
// specific match, overlap, superset and subset queries:
//
//	tree := interval.New(ranges...)
//	r, ok := tree.Lookup(iprange.FromAddr(ip))
package iprange
