package cache

import "math/bits"

type BitSet []uint64

func NewBitSet(size int) BitSet {
	return make(BitSet, (size+63)/64)
}

func (b BitSet) Set(idx int) {
	b[idx>>6] |= 1 << (idx & 63)
}

func (b BitSet) IsSet(idx int) bool {
	return (b[idx>>6] & (1 << (idx & 63))) != 0
}

// AND (Intersection)
func (b BitSet) Intersect(other BitSet) {
	for i := range b {
		b[i] &= other[i]
	}
}

// Clone để tránh phá dữ liệu gốc
func (b BitSet) Clone() BitSet {
	cp := make(BitSet, len(b))
	copy(cp, b)
	return cp
}

// Convert BitSet -> []int
func (b BitSet) ToIndices() []int {
	result := make([]int, 0)
	for i, word := range b {
		if word == 0 {
			continue
		}
		for bit := 0; bit < 64; bit++ {
			if word&(1<<bit) != 0 {
				result = append(result, i*64+bit)
			}
		}
	}
	return result
}

func (b BitSet) Iterate(callback func(idx int) bool) {
    for i, word := range b {
        for word != 0 {
            t := word & -word      // Lấy bit thấp nhất (least significant bit)
            bit := bits.TrailingZeros64(word)
            if !callback(i<<6 | bit) {
                return
            }
            word ^= t // Xóa bit vừa duyệt
        }
    }
}