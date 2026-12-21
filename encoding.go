package iprange

import (
	"errors"
	"fmt"
	"net/netip"
)

// String returns the text form of r: the CIDR notation if r is the range
// of a prefix, otherwise "first-last". A single address is the prefix of
// its full bit length, e.g. "8.8.8.8/32". String returns "invalid IPRange"
// if r is invalid.
//
// [Parse] accepts every string returned by String, except for the zero value.
func (r IPRange) String() string {
	if !r.IsValid() {
		return "invalid IPRange"
	}
	// longest text: two IPv6 addresses with IPv4 tails and a hyphen
	var buf [2*45 + 1]byte
	return string(r.AppendTo(buf[:0]))
}

// AppendTo appends the text form of r, as returned by [IPRange.String],
// to b and returns the extended buffer. If r is invalid, it appends nothing.
func (r IPRange) AppendTo(b []byte) []byte {
	if !r.IsValid() {
		return b
	}
	if p, ok := r.Prefix(); ok {
		return p.AppendTo(b)
	}
	b = r.first.AppendTo(b)
	b = append(b, '-')
	return r.last.AppendTo(b)
}

// AppendText implements [encoding.TextAppender].
// It is like [IPRange.AppendTo], an invalid range appends nothing.
func (r IPRange) AppendText(b []byte) ([]byte, error) {
	return r.AppendTo(b), nil
}

// MarshalText implements [encoding.TextMarshaler].
// The text is that of [IPRange.String], or empty if r is invalid.
func (r IPRange) MarshalText() ([]byte, error) {
	return r.AppendText(nil)
}

// UnmarshalText implements [encoding.TextUnmarshaler]. It replaces *r by
// the range parsed from text with [Parse]. Empty text sets the zero value.
// On error *r is set to the zero value.
func (r *IPRange) UnmarshalText(text []byte) error {
	if len(text) == 0 {
		*r = IPRange{}
		return nil
	}
	var err error
	*r, err = Parse(string(text))
	return err
}

// AppendBinary implements [encoding.BinaryAppender]. It appends the first
// and the last address, 4 bytes each for IPv4 and 16 bytes each for IPv6.
// An invalid range appends nothing.
func (r IPRange) AppendBinary(b []byte) ([]byte, error) {
	switch {
	case r.first.Is4():
		a, z := r.first.As4(), r.last.As4()
		b = append(b, a[:]...)
		return append(b, z[:]...), nil
	case r.first.Is6():
		a, z := r.first.As16(), r.last.As16()
		b = append(b, a[:]...)
		return append(b, z[:]...), nil
	default:
		return b, nil
	}
}

// marshalBinarySize returns the length of the binary form of r: 8 bytes
// for IPv4, 32 for IPv6, 0 for an invalid range.
func (r IPRange) marshalBinarySize() int {
	switch {
	case r.first.Is4():
		return 8
	case r.first.Is6():
		return 32
	default:
		return 0
	}
}

// MarshalBinary implements [encoding.BinaryMarshaler], see [IPRange.AppendBinary].
// It allocates exactly the length of the binary form, nothing for an
// invalid range.
func (r IPRange) MarshalBinary() ([]byte, error) {
	return r.AppendBinary(make([]byte, 0, r.marshalBinarySize()))
}

// UnmarshalBinary implements [encoding.BinaryUnmarshaler]. It replaces *r
// by the range decoded from data as written by [IPRange.MarshalBinary]:
// 8 bytes for IPv4, 32 bytes for IPv6, empty for the zero value.
// On error *r is set to the zero value.
func (r *IPRange) UnmarshalBinary(data []byte) error {
	*r = IPRange{}

	var first, last netip.Addr
	switch len(data) {
	case 0:
		return nil
	case 8:
		first = netip.AddrFrom4([4]byte(data[:4]))
		last = netip.AddrFrom4([4]byte(data[4:]))
	case 32:
		first = netip.AddrFrom16([16]byte(data[:16]))
		last = netip.AddrFrom16([16]byte(data[16:]))
	default:
		return fmt.Errorf("iprange: binary data of length %d, want 0, 8 or 32", len(data))
	}

	if last.Less(first) {
		return errors.New("iprange: binary data with last address less than first")
	}

	*r = IPRange{first, last}
	return nil
}
