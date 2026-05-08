package bitmask

import "math/bits"

// Mask is a dynamic-width bitmask using []uint64 words.
// No limit on number of subjects — grows as needed.
// Operations are O(N/64) which is effectively O(1) for realistic sizes.
type Mask []uint64

// New creates a Mask that can hold at least (maxBit+1) bits.
func New(maxBit int) Mask {
	if maxBit < 0 {
		return Mask{}
	}
	return make(Mask, (maxBit>>6)+1)
}

// Grow returns a mask guaranteed to hold bit at index.
// If already large enough, returns the original slice.
func Grow(m Mask, index int) Mask {
	word := index >> 6
	if word < len(m) {
		return m
	}
	grown := make(Mask, word+1)
	copy(grown, m)
	return grown
}

// Set sets the bit at index, growing the mask if needed. Returns the (possibly new) mask.
func Set(m Mask, index int) Mask {
	m = Grow(m, index)
	m[index>>6] |= 1 << uint(index&63)
	return m
}

// SetInPlace sets the bit at index. Panics if mask is too small.
func SetInPlace(m Mask, index int) {
	m[index>>6] |= 1 << uint(index&63)
}

// Has checks if bit at index is set.
func Has(m Mask, index int) bool {
	word := index >> 6
	if word >= len(m) {
		return false
	}
	return (m[word] & (1 << uint(index&63))) != 0
}

// HasAll checks if all bits in required are also set in m.
// (m & required) == required
func HasAll(m, required Mask) bool {
	for i := range required {
		if i >= len(m) {
			if required[i] != 0 {
				return false
			}
			continue
		}
		if (m[i] & required[i]) != required[i] {
			return false
		}
	}
	return true
}

// Or returns (a | b), allocating a new mask of max(len(a), len(b)).
func Or(a, b Mask) Mask {
	maxLen := len(a)
	if len(b) > maxLen {
		maxLen = len(b)
	}
	result := make(Mask, maxLen)
	for i := 0; i < maxLen; i++ {
		var av, bv uint64
		if i < len(a) {
			av = a[i]
		}
		if i < len(b) {
			bv = b[i]
		}
		result[i] = av | bv
	}
	return result
}

// OrInPlace performs m |= other. m must be at least as long as other.
func OrInPlace(m, other Mask) {
	for i := range other {
		if i < len(m) {
			m[i] |= other[i]
		}
	}
}

// AndNot returns (a &^ b) — bits in a that are NOT in b.
func AndNot(a, b Mask) Mask {
	result := make(Mask, len(a))
	for i := range a {
		var bv uint64
		if i < len(b) {
			bv = b[i]
		}
		result[i] = a[i] &^ bv
	}
	return result
}

// IsZero returns true if no bits are set.
func IsZero(m Mask) bool {
	for _, w := range m {
		if w != 0 {
			return false
		}
	}
	return true
}

// Count returns the number of set bits (popcount).
func Count(m Mask) int {
	n := 0
	for _, w := range m {
		n += bits.OnesCount64(w)
	}
	return n
}

// ToIndices returns all set bit positions.
// NOTE: allocates — use for logging/debugging, not hot path.
func ToIndices(m Mask) []int {
	result := make([]int, 0, Count(m))
	for i, word := range m {
		for word != 0 {
			bit := bits.TrailingZeros64(word)
			result = append(result, i<<6|bit)
			word &= word - 1 // clear lowest set bit
		}
	}
	return result
}

// FromUint64 converts a single uint64 to a Mask (for backward compat).
func FromUint64(v uint64) Mask {
	if v == 0 {
		return Mask{}
	}
	return Mask{v}
}

// Equal checks if two masks represent the same set.
func Equal(a, b Mask) bool {
	maxLen := len(a)
	if len(b) > maxLen {
		maxLen = len(b)
	}
	for i := 0; i < maxLen; i++ {
		var av, bv uint64
		if i < len(a) {
			av = a[i]
		}
		if i < len(b) {
			bv = b[i]
		}
		if av != bv {
			return false
		}
	}
	return true
}
