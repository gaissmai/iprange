package iprange

import "slices"

// Merge returns the union of the ranges in rs: overlapping and adjacent
// ranges are joined, duplicates and covered ranges vanish, invalid ranges
// are dropped. The result is sorted, see [IPRange.Compare], and its ranges
// are disjoint and not adjacent. IPv4 and IPv6 ranges are never joined.
//
// Merge doesn't modify rs. It returns nil if rs has no valid range.
func Merge(rs []IPRange) []IPRange {
	if len(rs) == 0 {
		return nil
	}

	// Sort a copy and join the ranges in place: n ranges are done,
	// out[n-1] is the one that may still grow.
	out := slices.Clone(rs)
	slices.SortFunc(out, IPRange.Compare)

	n := 0
	for _, r := range out {
		if !r.IsValid() {
			// the zero value sorts first, skip it
			continue
		}

		if n > 0 {
			// the sort order guarantees top.first <= r.first
			top := &out[n-1]

			// r overlaps top or starts right after it: extend top.
			// Next of the last address of a family is the zero Addr, never
			// equal to r.first; then r.first <= top.last holds for r of the
			// same family anyway.
			if r.first.Compare(top.last) <= 0 || top.last.Next() == r.first {
				if top.last.Less(r.last) {
					top.last = r.last
				}
				continue
			}
		}

		// n <= index of r, the write never overtakes the read
		out[n] = r
		n++
	}

	if n == 0 {
		return nil
	}

	// Copy into an exactly sized slice: the result doesn't pin the backing
	// array of the sorted copy. slices.Clone may round the capacity up.
	res := make([]IPRange, n)
	copy(res, out[:n])
	return res
}

// Remove returns the addresses of r that are not in any of the ranges
// in rs, as sorted, disjoint and not adjacent ranges.
//
// Invalid ranges in rs are ignored. Remove returns nil if r is invalid
// or nothing of r is left. Remove doesn't modify rs.
func (r IPRange) Remove(rs []IPRange) []IPRange {
	if !r.IsValid() {
		return nil
	}

	var out []IPRange

	for _, m := range Merge(rs) {
		switch {
		case m.last.Less(r.first):
			// m is completely left of r
			continue
		case r.last.Less(m.first):
			// m and all following ranges are completely right of r
			return append(out, r)
		case m.first.Compare(r.first) > 0:
			// m starts inside r: keep the part before m
			out = append(out, IPRange{r.first, m.first.Prev()})
		}

		// m overlaps r, everything of r before m is done: cut off r up to m.last
		if m.last.Compare(r.last) >= 0 {
			// m covers the rest of r
			return out
		}

		// m.last < r.last, so Next can't overflow
		r.first = m.last.Next()
	}

	return append(out, r)
}

// Intersect returns the addresses that r and o have in common,
// and true if there are any.
// Otherwise it returns the zero value and false.
func (r IPRange) Intersect(o IPRange) (IPRange, bool) {
	if !r.Overlaps(o) {
		return IPRange{}, false
	}

	if r.first.Less(o.first) {
		r.first = o.first
	}
	if o.last.Less(r.last) {
		r.last = o.last
	}
	return r, true
}
