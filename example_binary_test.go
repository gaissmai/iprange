package iprange_test

import (
	"fmt"

	"github.com/gaissmai/iprange"
)

// Example_binary shows the binary form of a range, and how to store many
// ranges in one file or buffer and read them back.
//
// The binary form of a range is its first and its last address, in
// network byte order: 4+4 bytes for IPv4, 16+16 bytes for IPv6, no
// bytes for the zero value. There is no family field,
// [iprange.IPRange.UnmarshalBinary] tells the family by the length, so it
// must get exactly the bytes of one range.
//
// Ranges written one after the other are one stream of bytes, and a
// reader can't tell where a range ends: 8 or 32 bytes. Here every range
// is therefore preceded by one byte with its length, a framing chosen by
// this example, not part of the binary form. A store that keeps every
// value on its own, like a key-value store, needs no framing.
//
// The binary form is no sort key. Byte order sorts by the first address,
// then by the last address ascending, so for ranges with the same first
// address it puts a range after the ranges it covers, where Compare puts
// it before. And as there is no family field, an IPv4 range like
// 192.0.2.0/24 sorts after an IPv6 range like 2001:db8::/32. Sort with
// [iprange.IPRange.Compare].
func Example_binary() {
	// one range: the first and the last address
	b, _ := iprange.MustParse("10.0.0.0/8").MarshalBinary()
	fmt.Printf("% x\n", b)

	b, _ = iprange.MustParse("2001:db8::/32").MarshalBinary()
	fmt.Printf("% x\n", b)

	// many ranges: write the length byte, then the range; the length is
	// taken from the encoded bytes, so it is right for every range, the
	// zero value included, which encodes as no bytes
	rs := []iprange.IPRange{
		iprange.MustParse("10.0.0.0/8"),
		iprange.MustParse("192.168.1.10-192.168.1.20"),
		iprange.MustParse("2001:db8::/32"),
		{},
	}
	var buf []byte
	for _, r := range rs {
		b, err := r.MarshalBinary()
		if err != nil {
			fmt.Println(err)
			return
		}
		buf = append(buf, byte(len(b)))
		buf = append(buf, b...)
	}
	fmt.Println(len(buf), "bytes: 1+8, 1+8, 1+32, 1+0")

	// read: the length byte n, then n bytes for UnmarshalBinary; check
	// that the record is complete, a file may be truncated
	for len(buf) > 0 {
		n := int(buf[0])
		if n > len(buf)-1 {
			fmt.Println("incomplete record")
			return
		}
		var r iprange.IPRange
		if err := r.UnmarshalBinary(buf[1 : 1+n]); err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(r)
		buf = buf[1+n:]
	}

	// Output:
	// 0a 00 00 00 0a ff ff ff
	// 20 01 0d b8 00 00 00 00 00 00 00 00 00 00 00 00 20 01 0d b8 ff ff ff ff ff ff ff ff ff ff ff ff
	// 52 bytes: 1+8, 1+8, 1+32, 1+0
	// 10.0.0.0/8
	// 192.168.1.10-192.168.1.20
	// 2001:db8::/32
	// invalid IPRange
}
