# package iprange

[![Go Reference](https://pkg.go.dev/badge/github.com/gaissmai/iprange.svg)](https://pkg.go.dev/github.com/gaissmai/iprange#section-documentation)
[![GitHub release (latest SemVer)](https://img.shields.io/github/v/release/gaissmai/iprange)](https://github.com/gaissmai/iprange/releases)
[![CodeRabbit Pull Request Reviews](https://img.shields.io/coderabbit/prs/github/gaissmai/iprange)](https://coderabbit.ai)
[![Greptile](https://img.shields.io/badge/reviewed%20by-Greptile-2f855a)](https://www.greptile.com)
[![CI](https://github.com/gaissmai/iprange/actions/workflows/go.yml/badge.svg)](https://github.com/gaissmai/iprange/actions/workflows/go.yml)
[![Coverage Status](https://coveralls.io/repos/github/gaissmai/iprange/badge.svg)](https://coveralls.io/github/gaissmai/iprange)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

## Overview

`package iprange` extends `net/netip` with `IPRange`, an inclusive range
of IP addresses of one address family.

Not all address ranges in the wild are CIDR blocks: DHCP pools, ACLs and
allocation lists are full of ranges like `10.0.0.3-10.0.17.134`.
`IPRange` is to such ranges what `netip.Prefix` is to CIDR blocks: a small
comparable value type with the same style of API. It handles arbitrary
ranges and prefixes alike, and converts between them.

## Features

- **Parsing** of CIDR prefixes, hyphenated ranges and single addresses,
  as text, JSON, YAML or any other `encoding.TextUnmarshaler` consumer.
- **Set operations**: `Merge` (union), `Remove` (difference) and
  `Intersect`, for IPv4 and IPv6 ranges at once.
- **Relations**: `Contains`, `Covers`, `Overlaps`, and `Compare` as a
  sort order.
- **Prefix decomposition**: every range splits into its minimal set of
  CIDR prefixes.
- **Size**: the number of addresses, even for IPv6, and `Bits`, the
  prefix length generalized to arbitrary ranges.
- **Interval trees**: `IPRange` is an item and a query of
  [github.com/gaissmai/interval](https://github.com/gaissmai/interval).
- **Value semantics**: an `IPRange` is two `netip.Addr`, comparable and
  usable as a map key. Parsing allocates nothing, `String` allocates once.

## Installation

```bash
go get github.com/gaissmai/iprange
```

## Quick start

```go
r := iprange.MustParse("10.0.0.6-10.0.0.99")

fmt.Println(r.Contains(netip.MustParseAddr("10.0.0.42"))) // true
fmt.Println(r.Size(), r.Bits())                           // 94 25.44...

for p := range r.Prefixes() {
	fmt.Println(p) // 10.0.0.6/31, 10.0.0.8/29, ... 10.0.0.96/30
}
```

### Merge, Remove, Intersect

```go
merged := iprange.Merge([]iprange.IPRange{
	iprange.MustParse("10.0.0.0/25"),
	iprange.MustParse("10.0.0.128/25"),     // adjacent
	iprange.MustParse("10.0.1.5-10.0.1.9"),
	iprange.MustParse("10.0.1.7-10.0.1.20"), // overlapping
})
fmt.Println(merged) // [10.0.0.0/24 10.0.1.5-10.0.1.20]

pool := iprange.MustParse("2001:db8:de00::/40")
free := pool.Remove([]iprange.IPRange{iprange.MustParse("2001:db8:dea0::/44")})
fmt.Println(free)
// [2001:db8:de00::-2001:db8:de9f:ffff:ffff:ffff:ffff:ffff
//  2001:db8:deb0::-2001:db8:deff:ffff:ffff:ffff:ffff:ffff]

a := iprange.MustParse("10.0.0.0-10.0.0.100")
fmt.Println(a.Intersect(iprange.MustParse("10.0.0.64/26"))) // 10.0.0.64-10.0.0.100 true
```

### Size and Bits

An IPv6 range can hold up to 2^128 addresses, more than any Go integer
type can count. `Size` returns the number of addresses as a `float64`:

- exact for every count up to 2^53, so for **every IPv4 range**,
- exact for every power of two, so for **the range of every prefix**,
  up to `::/0` with 2^128 addresses,
- otherwise correctly rounded, with a relative error below 2^-53.

Sums, ratios and comparisons of sizes work as expected, e.g. the
utilization of a pool:

```go
var used float64
for _, r := range iprange.Merge(leases) {
	used += r.Size()
}
fmt.Printf("%.1f%% used\n", 100*used/pool.Size())
```

`Bits` generalizes the prefix length to arbitrary ranges: the bit length
of the address family minus `log2(Size)`. For the range of a prefix it is
exactly the prefix length; for other ranges it lies between the lengths
of the next larger and the next smaller prefix size:

| range | Size | Bits |
|---|---:|---:|
| `10.0.0.0/24` | 256 | 24 |
| `10.0.0.0-10.0.2.255` | 768 | 22.415 |
| `10.0.0.1` | 1 | 32 |
| `2001:db8::-2001:db8:2:ffff:ffff:ffff:ffff:ffff` | 3·2^80 | 46.415 |

`math.Floor(r.Bits())` is the length of the smallest prefix that holds as
many addresses as `r`. This is exact for IPv4; for IPv6 a count just above
a large power of two, e.g. 2^50+1, is lost in the float64 precision and
gives a prefix length one too long.

## Interval trees

`IPRange` implements the item contract of
[github.com/gaissmai/interval](https://github.com/gaissmai/interval) v0.11
with `Bounds`: IPv4 ranges in domain 0, IPv6 ranges in domain 1. A tree of
ranges answers most specific and least specific match, superset, subset
and overlap queries in logarithmic time. `FromAddr` turns an address into
a query:

```go
acl := interval.New(
	iprange.MustParse("10.0.0.0/8"),
	iprange.MustParse("10.0.0.0-10.0.0.99"),
	iprange.MustParse("2001:db8::/32"),
)

ip := netip.MustParseAddr("10.0.0.42")
r, ok := acl.Lookup(iprange.FromAddr(ip))
fmt.Println(r, ok) // 10.0.0.0-10.0.0.99 true
```

`iprange` does not import `interval`: the bounds type is an alias of an
unnamed struct, identical in both packages.

## Address families

A range has one address family. IPv4-mapped IPv6 addresses like
`::ffff:1.2.3.4` are IPv6, as in `net/netip`: `1.2.3.4-::ffff:1.2.3.5`
is an error, and `Contains` doesn't match an IPv4 address against an
IPv6 range. `Merge` and `Remove` accept ranges of both families at once
and never join them.

Addresses with zones are rejected by `Parse` and `New`; `FromAddr` drops
the zone. Host bits of a prefix are masked: `10.0.0.5/8` is `10.0.0.0/8`.

## Recipes

Whole programs for common tasks, tested with every `go test` run and
shown on [pkg.go.dev](https://pkg.go.dev/github.com/gaissmai/iprange#pkg-examples):

- [Blocklist](example_blocklist_test.go): parse a list of prefixes,
  ranges and addresses, merge it, and write it as the minimal list of
  CIDR prefixes.
- [Pool](example_pool_test.go): find the free address space in a pool
  and allocate /26 blocks from it, one after the other.
- [Binary](example_binary_test.go): the binary form of a range, and
  many ranges stored in one buffer and read back.
- [Dual stack](example_dualstack_test.go): IPv4 and IPv6 ranges side by
  side, and IPv4-mapped addresses from a dual-stack listener.

Why ranges and prefixes differ, and how a range splits into prefixes, is
explained in chapter 1 of the
[interval wiki](https://github.com/gaissmai/interval/wiki/Ranges-Not-Prefixes).
Lookups in a tree of ranges, an ACL and an IPAM, are in
[Using interval](https://github.com/gaissmai/interval/wiki/Using-interval).

## API

```go
type IPRange struct{ /* unexported fields */ }

// constructors
func Parse(s string) (IPRange, error)
func MustParse(s string) IPRange
func New(first, last netip.Addr) (IPRange, error)
func FromPrefix(p netip.Prefix) IPRange
func FromAddr(a netip.Addr) IPRange

// properties
func (r IPRange) IsValid() bool
func (r IPRange) First() netip.Addr
func (r IPRange) Last() netip.Addr
func (r IPRange) Is4() bool
func (r IPRange) Is6() bool
func (r IPRange) IsSingleIP() bool
func (r IPRange) Size() float64
func (r IPRange) Bits() float64
func (r IPRange) Prefix() (netip.Prefix, bool)
func (r IPRange) Prefixes() iter.Seq[netip.Prefix]

// relations
func (r IPRange) Contains(a netip.Addr) bool
func (r IPRange) Covers(o IPRange) bool
func (r IPRange) Overlaps(o IPRange) bool
func (r IPRange) Compare(o IPRange) int

// set operations
func Merge(rs []IPRange) []IPRange
func (r IPRange) Remove(rs []IPRange) []IPRange
func (r IPRange) Intersect(o IPRange) (IPRange, bool)

// github.com/gaissmai/interval
type Uint128 = struct{ Hi, Lo uint64 }
func (r IPRange) Bounds() (dom uint8, lo, hi Uint128)

// text and binary encoding
func (r IPRange) String() string
func (r IPRange) AppendTo(b []byte) []byte
func (r IPRange) AppendText(b []byte) ([]byte, error)
func (r IPRange) MarshalText() ([]byte, error)
func (r *IPRange) UnmarshalText(text []byte) error
func (r IPRange) AppendBinary(b []byte) ([]byte, error)
func (r IPRange) MarshalBinary() ([]byte, error)
func (r *IPRange) UnmarshalBinary(data []byte) error
```

The zero value is not a valid range: `IsValid` is false, `String` returns
`invalid IPRange`, the relations report false and the set operations
ignore it.

## Migration from v0.7

v0.8 aligns the API with `net/netip` and breaks compatibility.

| v0.7 | v0.8 |
|---|---|
| `FromString(s)` | `Parse(s)`, or `MustParse(s)` |
| `FromAddrs(first, last)` | `New(first, last)` |
| `FromPrefix(p) (IPRange, error)` | `FromPrefix(p) IPRange`, invalid `p` gives the zero value |
| `r.Addrs()` | `r.First()`, `r.Last()` |
| `Compare(a, b) (ll, rr, lr, rl int)` | removed; `interval` v0.11 uses `Bounds`, sorting uses `a.Compare(b)` |
| `UnmarshalText`, `UnmarshalBinary` refuse a non-zero receiver | they overwrite it, as `net/netip` does |

Error messages now start with `iprange: `.

## License

This project is licensed under the MIT License. See [LICENSE](LICENSE) for details.
