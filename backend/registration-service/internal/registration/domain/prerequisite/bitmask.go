package prerequisite

// ============================================================================
// Bitmask - High-Performance Set Operations for Subject IDs
// ============================================================================
//
// WHY BITMASK?
// - O(1) set membership check
// - O(1) set intersection/union
// - Zero allocation for operations
// - Cache-friendly memory layout
//
// DESIGN:
// - Each subject has a stable index (0-based)
// - Index is assigned at system startup from subject catalog
// - Single uint64 supports 64 subjects (sufficient for most prerequisite chains)
// - For larger catalogs, use BitmaskSlice

// Bitmask64 represents a set of subject indices using bit operations.
// Maximum 64 subjects supported per bitmask.
type Bitmask64 uint64

// NewBitmask64 creates an empty bitmask
func NewBitmask64() Bitmask64 {
	return 0
}

// Set marks a subject index as present in the set
func (b *Bitmask64) Set(index uint8) {
	*b |= (1 << index)
}

// Clear removes a subject index from the set
func (b *Bitmask64) Clear(index uint8) {
	*b &^= (1 << index)
}

// Has checks if a subject index is in the set - O(1)
func (b Bitmask64) Has(index uint8) bool {
	return (b & (1 << index)) != 0
}

// HasAll checks if all indices in 'required' are present in this bitmask
// This is the core operation for prerequisite checking
func (b Bitmask64) HasAll(required Bitmask64) bool {
	return (b & required) == required
}

// HasAny checks if any index in 'other' is present in this bitmask
func (b Bitmask64) HasAny(other Bitmask64) bool {
	return (b & other) != 0
}

// Union returns a new bitmask with all indices from both sets
func (b Bitmask64) Union(other Bitmask64) Bitmask64 {
	return b | other
}

// Intersection returns indices present in both sets
func (b Bitmask64) Intersection(other Bitmask64) Bitmask64 {
	return b & other
}

// Difference returns indices in b but not in other
func (b Bitmask64) Difference(other Bitmask64) Bitmask64 {
	return b &^ other
}

// IsEmpty checks if the bitmask has no elements
func (b Bitmask64) IsEmpty() bool {
	return b == 0
}

// Count returns the number of set bits (subjects in set)
func (b Bitmask64) Count() int {
	// Brian Kernighan's algorithm - O(number of set bits)
	count := 0
	v := uint64(b)
	for v != 0 {
		v &= v - 1
		count++
	}
	return count
}

// ToIndices returns a slice of all set indices
// NOTE: Allocates - use only for logging/debugging, not in hot path
func (b Bitmask64) ToIndices() []uint8 {
	indices := make([]uint8, 0, b.Count())
	for i := uint8(0); i < 64; i++ {
		if b.Has(i) {
			indices = append(indices, i)
		}
	}
	return indices
}

// FromIndices creates a bitmask from a slice of indices
func FromIndices(indices []uint8) Bitmask64 {
	var b Bitmask64
	for _, idx := range indices {
		b.Set(idx)
	}
	return b
}

// ============================================================================
// BitmaskSlice - For systems with > 64 subjects
// ============================================================================

// BitmaskSlice represents a set using multiple uint64 words.
// Supports up to 64 * len(slice) subjects.
type BitmaskSlice []uint64

// NewBitmaskSlice creates a bitmask supporting up to maxIndex subjects
func NewBitmaskSlice(maxIndex int) BitmaskSlice {
	words := (maxIndex + 63) / 64
	return make(BitmaskSlice, words)
}

// Set marks a subject index as present
func (b BitmaskSlice) Set(index int) {
	word := index / 64
	bit := uint(index % 64)
	if word < len(b) {
		b[word] |= (1 << bit)
	}
}

// Has checks if a subject index is present
func (b BitmaskSlice) Has(index int) bool {
	word := index / 64
	bit := uint(index % 64)
	if word >= len(b) {
		return false
	}
	return (b[word] & (1 << bit)) != 0
}

// HasAll checks if all indices in 'required' are present
func (b BitmaskSlice) HasAll(required BitmaskSlice) bool {
	for i := 0; i < len(required); i++ {
		if i >= len(b) {
			if required[i] != 0 {
				return false
			}
			continue
		}
		if (b[i] & required[i]) != required[i] {
			return false
		}
	}
	return true
}

// Union returns a new bitmask with all indices from both sets
func (b BitmaskSlice) Union(other BitmaskSlice) BitmaskSlice {
	maxLen := len(b)
	if len(other) > maxLen {
		maxLen = len(other)
	}
	result := make(BitmaskSlice, maxLen)
	for i := 0; i < maxLen; i++ {
		var bVal, oVal uint64
		if i < len(b) {
			bVal = b[i]
		}
		if i < len(other) {
			oVal = other[i]
		}
		result[i] = bVal | oVal
	}
	return result
}
