# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
Versions before v0.8.0 are documented only in the git history.

## [Unreleased]

## [v0.8.2] - 2026-12-21

### Changed

- `MarshalBinary` allocates exactly the length of the binary form: 8
  bytes for IPv4 instead of 32, and nothing for the zero value.

## [v0.8.1] - 2026-12-19

### Changed

- `Merge`, and with it `Remove`, joins the ranges in place: two
  allocations instead of one per growth of the result, less than half the
  memory, and up to 2.5 times faster for input that is already sorted.

## [v0.8.0] - 2026-12-19

v0.8 aligns the API with `net/netip` and supports
github.com/gaissmai/interval v0.11. The API is not compatible with v0.7,
see the migration table in the README.

### Added

- `Bounds`, the item contract of github.com/gaissmai/interval v0.11:
  IPv4 ranges in domain 0, IPv6 ranges in domain 1. `Uint128` is an alias
  of an unnamed struct, iprange doesn't import interval.
- `FromAddr`, the range of a single address, e.g. as a query.
- `MustParse`, `First`, `Last`, `Is4`, `Is6` and `IsSingleIP`.
- `Contains`, `Covers`, `Overlaps` and `Intersect`.
- `Compare` as a method, the sort order for `slices.SortFunc`: first
  address ascending, last address descending.
- `Size`, the number of addresses as a float64, exact for all IPv4
  ranges and all prefix sized ranges, and `Bits`, the prefix length
  generalized to arbitrary ranges.
- `AppendTo`, `AppendText` and `AppendBinary`.
- Fuzz tests against a naive model, and benchmarks.

### Changed

- `FromString` is now `Parse`, `FromAddrs` is now `New`.
- `FromPrefix` returns no error; an invalid prefix gives the zero value.
- Host bits of a prefix are masked, documented now.
- `UnmarshalText` and `UnmarshalBinary` overwrite the receiver, as
  `net/netip` does; before they refused a non-zero receiver, which broke
  decoding into a reused value.
- Error messages start with `iprange: `; `Parse` errors quote the input.
- `String` allocates once instead of five times.
- Requires github.com/gaissmai/extnetip v1.4.2.

### Removed

- `Addrs`, use `First` and `Last`.
- The function `Compare(a, b) (ll, rr, lr, rl int)` for interval v0.10.

[Unreleased]: https://github.com/gaissmai/iprange/compare/v0.8.2...HEAD
[v0.8.2]: https://github.com/gaissmai/iprange/compare/v0.8.1...v0.8.2
[v0.8.1]: https://github.com/gaissmai/iprange/compare/v0.8.0...v0.8.1
[v0.8.0]: https://github.com/gaissmai/iprange/compare/v0.7.2...v0.8.0
