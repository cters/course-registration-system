package bitmask

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ─── New ────────────────────────────────────────────────────────────────────

func TestNew_ZeroBit(t *testing.T) {
	m := New(0)
	assert.Len(t, m, 1, "maxBit=0 needs 1 word")
}

func TestNew_63(t *testing.T) {
	m := New(63)
	assert.Len(t, m, 1, "maxBit=63 fits in 1 word")
}

func TestNew_64(t *testing.T) {
	m := New(64)
	assert.Len(t, m, 2, "maxBit=64 needs 2 words")
}

func TestNew_127(t *testing.T) {
	m := New(127)
	assert.Len(t, m, 2, "maxBit=127 fits in 2 words")
}

func TestNew_128(t *testing.T) {
	m := New(128)
	assert.Len(t, m, 3, "maxBit=128 needs 3 words")
}

func TestNew_NegativeBit(t *testing.T) {
	m := New(-1)
	assert.Len(t, m, 0, "negative maxBit => empty mask")
}

// ─── Grow ───────────────────────────────────────────────────────────────────

func TestGrow_AlreadyBigEnough(t *testing.T) {
	m := New(127) // 2 words
	g := Grow(m, 100)
	assert.Equal(t, len(m), len(g), "should not grow")
}

func TestGrow_NeedsMoreWords(t *testing.T) {
	m := New(63) // 1 word
	g := Grow(m, 64)
	assert.Len(t, g, 2)
}

func TestGrow_PreservesData(t *testing.T) {
	m := Mask{0xDEAD_BEEF}
	g := Grow(m, 64)
	assert.Equal(t, uint64(0xDEAD_BEEF), g[0])
}

// ─── Set / Has ──────────────────────────────────────────────────────────────

func TestSetAndHas_SingleWord(t *testing.T) {
	var m Mask
	for _, idx := range []int{0, 1, 31, 63} {
		m = Set(m, idx)
	}
	for _, idx := range []int{0, 1, 31, 63} {
		assert.True(t, Has(m, idx), "bit %d should be set", idx)
	}
	assert.False(t, Has(m, 2), "bit 2 should not be set")
	assert.False(t, Has(m, 62), "bit 62 should not be set")
}

func TestSetAndHas_MultiWord(t *testing.T) {
	var m Mask
	indices := []int{0, 63, 64, 127, 128, 200}
	for _, idx := range indices {
		m = Set(m, idx)
	}
	for _, idx := range indices {
		assert.True(t, Has(m, idx), "bit %d should be set", idx)
	}
	assert.False(t, Has(m, 65), "bit 65 should not be set")
	assert.False(t, Has(m, 201), "bit 201 should not be set")
}

func TestHas_OutOfRange(t *testing.T) {
	m := Mask{0xFF}
	assert.False(t, Has(m, 64), "out-of-range index => false, not panic")
	assert.False(t, Has(m, 1000))
}

func TestHas_NilMask(t *testing.T) {
	var m Mask
	assert.False(t, Has(m, 0))
}

// ─── SetInPlace ─────────────────────────────────────────────────────────────

func TestSetInPlace(t *testing.T) {
	m := New(63)
	SetInPlace(m, 42)
	assert.True(t, Has(m, 42))
}

func TestSetInPlace_PanicsOutOfRange(t *testing.T) {
	m := New(63)
	assert.Panics(t, func() { SetInPlace(m, 64) })
}

// ─── HasAll ─────────────────────────────────────────────────────────────────

func TestHasAll_EmptyRequired(t *testing.T) {
	m := Mask{0xFF}
	assert.True(t, HasAll(m, Mask{}))
	assert.True(t, HasAll(m, nil))
}

func TestHasAll_Match(t *testing.T) {
	m := Mask{0b1111}       // bits 0-3
	req := Mask{0b0101}     // bits 0,2
	assert.True(t, HasAll(m, req))
}

func TestHasAll_Mismatch(t *testing.T) {
	m := Mask{0b1010}
	req := Mask{0b1111}
	assert.False(t, HasAll(m, req))
}

func TestHasAll_RequiredLongerThanM(t *testing.T) {
	m := Mask{^uint64(0)} // all bits set in word 0
	req := Mask{0, 1}     // bit 64 required
	assert.False(t, HasAll(m, req), "m shorter than required => false")
}

func TestHasAll_RequiredLongerButZero(t *testing.T) {
	m := Mask{^uint64(0)}
	req := Mask{0b1, 0} // extra word is zero — OK
	assert.True(t, HasAll(m, req))
}

func TestHasAll_MultiWord(t *testing.T) {
	var m Mask
	for i := 0; i < 200; i++ {
		m = Set(m, i)
	}
	var req Mask
	req = Set(req, 0)
	req = Set(req, 64)
	req = Set(req, 128)
	req = Set(req, 199)
	assert.True(t, HasAll(m, req))

	req = Set(req, 200)
	assert.False(t, HasAll(m, req))
}

// ─── Or ─────────────────────────────────────────────────────────────────────

func TestOr_SameLength(t *testing.T) {
	a := Mask{0b1010}
	b := Mask{0b0101}
	result := Or(a, b)
	assert.Equal(t, Mask{0b1111}, result)
}

func TestOr_DifferentLength(t *testing.T) {
	a := Mask{0b1010}
	b := Mask{0b0101, 0xFF}
	result := Or(a, b)
	require.Len(t, result, 2)
	assert.Equal(t, uint64(0b1111), result[0])
	assert.Equal(t, uint64(0xFF), result[1])
}

func TestOr_EmptyMasks(t *testing.T) {
	assert.Len(t, Or(nil, nil), 0)
	result := Or(nil, Mask{1})
	assert.Equal(t, Mask{1}, result)
}

// ─── OrInPlace ──────────────────────────────────────────────────────────────

func TestOrInPlace(t *testing.T) {
	m := Mask{0b1000, 0}
	other := Mask{0b0001, 0b10}
	OrInPlace(m, other)
	assert.Equal(t, uint64(0b1001), m[0])
	assert.Equal(t, uint64(0b10), m[1])
}

func TestOrInPlace_OtherLonger(t *testing.T) {
	m := Mask{0}
	other := Mask{1, 2, 3}
	OrInPlace(m, other) // words beyond len(m) are silently skipped
	assert.Equal(t, uint64(1), m[0])
}

// ─── AndNot ─────────────────────────────────────────────────────────────────

func TestAndNot_Basic(t *testing.T) {
	a := Mask{0b1111}
	b := Mask{0b0101}
	result := AndNot(a, b)
	assert.Equal(t, Mask{0b1010}, result)
}

func TestAndNot_BLongerThanA(t *testing.T) {
	a := Mask{0xFF}
	b := Mask{0x0F, 0xFF}
	result := AndNot(a, b)
	// result length == len(a) == 1
	require.Len(t, result, 1)
	assert.Equal(t, uint64(0xF0), result[0])
}

func TestAndNot_BShorterThanA(t *testing.T) {
	a := Mask{0xFF, 0xFF}
	b := Mask{0x0F}
	result := AndNot(a, b)
	require.Len(t, result, 2)
	assert.Equal(t, uint64(0xF0), result[0])
	assert.Equal(t, uint64(0xFF), result[1], "word 1 of a unaffected")
}

func TestAndNot_EmptyB(t *testing.T) {
	a := Mask{0xAB}
	result := AndNot(a, nil)
	assert.Equal(t, Mask{0xAB}, result)
}

// ─── IsZero ─────────────────────────────────────────────────────────────────

func TestIsZero_True(t *testing.T) {
	assert.True(t, IsZero(nil))
	assert.True(t, IsZero(Mask{}))
	assert.True(t, IsZero(Mask{0, 0, 0}))
}

func TestIsZero_False(t *testing.T) {
	assert.False(t, IsZero(Mask{1}))
	assert.False(t, IsZero(Mask{0, 0, 1}))
}

// ─── Count ──────────────────────────────────────────────────────────────────

func TestCount(t *testing.T) {
	assert.Equal(t, 0, Count(nil))
	assert.Equal(t, 1, Count(Mask{1}))
	assert.Equal(t, 64, Count(Mask{^uint64(0)}))
	assert.Equal(t, 128, Count(Mask{^uint64(0), ^uint64(0)}))
	assert.Equal(t, 3, Count(Mask{0b101, 0b1}))
}

// ─── ToIndices ──────────────────────────────────────────────────────────────

func TestToIndices_Empty(t *testing.T) {
	assert.Empty(t, ToIndices(nil))
	assert.Empty(t, ToIndices(Mask{}))
	assert.Empty(t, ToIndices(Mask{0}))
}

func TestToIndices_SingleWord(t *testing.T) {
	m := Mask{0b10101} // bits 0,2,4
	assert.Equal(t, []int{0, 2, 4}, ToIndices(m))
}

func TestToIndices_MultiWord(t *testing.T) {
	var m Mask
	m = Set(m, 0)
	m = Set(m, 63)
	m = Set(m, 64)
	m = Set(m, 130)
	expected := []int{0, 63, 64, 130}
	assert.Equal(t, expected, ToIndices(m))
}

// ─── FromUint64 ─────────────────────────────────────────────────────────────

func TestFromUint64_Zero(t *testing.T) {
	m := FromUint64(0)
	assert.Len(t, m, 0, "zero => empty mask")
	assert.True(t, IsZero(m))
}

func TestFromUint64_NonZero(t *testing.T) {
	m := FromUint64(0xCAFE)
	require.Len(t, m, 1)
	assert.Equal(t, uint64(0xCAFE), m[0])
}

// ─── Equal ──────────────────────────────────────────────────────────────────

func TestEqual_Both_Nil(t *testing.T) {
	assert.True(t, Equal(nil, nil))
}

func TestEqual_NilVsEmpty(t *testing.T) {
	assert.True(t, Equal(nil, Mask{}))
	assert.True(t, Equal(Mask{}, nil))
}

func TestEqual_Same(t *testing.T) {
	assert.True(t, Equal(Mask{1, 2, 3}, Mask{1, 2, 3}))
}

func TestEqual_DifferentLength_LogicallyEqual(t *testing.T) {
	assert.True(t, Equal(Mask{1}, Mask{1, 0, 0}))
}

func TestEqual_DifferentLength_NotEqual(t *testing.T) {
	assert.False(t, Equal(Mask{1}, Mask{1, 1}))
}

func TestEqual_Different(t *testing.T) {
	assert.False(t, Equal(Mask{1}, Mask{2}))
}

// ─── Roundtrip: Set → ToIndices → rebuild ───────────────────────────────────

func TestRoundtrip_SetAndReconstruct(t *testing.T) {
	original := []int{0, 1, 63, 64, 65, 127, 128, 255}
	var m Mask
	for _, idx := range original {
		m = Set(m, idx)
	}
	assert.Equal(t, len(original), Count(m))
	assert.Equal(t, original, ToIndices(m))

	// Rebuild from indices
	var m2 Mask
	for _, idx := range ToIndices(m) {
		m2 = Set(m2, idx)
	}
	assert.True(t, Equal(m, m2))
}

// ─── Benchmarks ─────────────────────────────────────────────────────────────

func BenchmarkHasAll_4Words(b *testing.B) {
	m := New(255)
	req := New(255)
	for i := 0; i < 256; i += 2 {
		SetInPlace(m, i)
		if i%4 == 0 {
			SetInPlace(req, i)
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		HasAll(m, req)
	}
}

func BenchmarkSet_Growing(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var m Mask
		for j := 0; j < 200; j++ {
			m = Set(m, j)
		}
	}
}

func BenchmarkOr_4Words(b *testing.B) {
	a := New(255)
	bb := New(255)
	for i := 0; i < 128; i++ {
		SetInPlace(a, i)
		SetInPlace(bb, i+128)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Or(a, bb)
	}
}
