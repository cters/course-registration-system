package enrollment

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ═══════════════════════════════════════════════════════════════════════════
// Helper: build mask with specific bits set
// ═══════════════════════════════════════════════════════════════════════════

func makeMask(bits ...int) []uint64 {
	if len(bits) == 0 {
		return nil
	}
	maxBit := 0
	for _, b := range bits {
		if b > maxBit {
			maxBit = b
		}
	}
	m := make([]uint64, (maxBit>>6)+1)
	for _, b := range bits {
		m[b>>6] |= 1 << uint(b&63)
	}
	return m
}

func baseSnap() *EnrollmentSnapshot {
	return &EnrollmentSnapshot{
		StudentID: "2211234",
		CourseID:  "CO2003",
	}
}

// ═══════════════════════════════════════════════════════════════════════════
// maskIsZero
// ═══════════════════════════════════════════════════════════════════════════

func TestMaskIsZero_Nil(t *testing.T) {
	assert.True(t, maskIsZero(nil))
}

func TestMaskIsZero_Empty(t *testing.T) {
	assert.True(t, maskIsZero([]uint64{}))
}

func TestMaskIsZero_AllZeroWords(t *testing.T) {
	assert.True(t, maskIsZero([]uint64{0, 0, 0}))
}

func TestMaskIsZero_NonZero(t *testing.T) {
	assert.False(t, maskIsZero([]uint64{0, 1}))
}

// ═══════════════════════════════════════════════════════════════════════════
// maskHasAll
// ═══════════════════════════════════════════════════════════════════════════

func TestMaskHasAll_EmptyRequired(t *testing.T) {
	assert.True(t, maskHasAll([]uint64{0xFF}, nil))
	assert.True(t, maskHasAll([]uint64{0xFF}, []uint64{}))
}

func TestMaskHasAll_AllPresent(t *testing.T) {
	m := []uint64{0b1111}
	req := []uint64{0b0101}
	assert.True(t, maskHasAll(m, req))
}

func TestMaskHasAll_MissingBits(t *testing.T) {
	m := []uint64{0b1010}
	req := []uint64{0b1111}
	assert.False(t, maskHasAll(m, req))
}

func TestMaskHasAll_RequiredLonger(t *testing.T) {
	m := []uint64{^uint64(0)}
	req := []uint64{1, 1} // bit 64 required but m only has word 0
	assert.False(t, maskHasAll(m, req))
}

func TestMaskHasAll_MLonger(t *testing.T) {
	m := []uint64{0b1, 0b1}
	req := []uint64{0b1} // only checks word 0
	assert.True(t, maskHasAll(m, req))
}

func TestMaskHasAll_MultiWord(t *testing.T) {
	m := makeMask(0, 64, 128, 192)
	req := makeMask(0, 128)
	assert.True(t, maskHasAll(m, req))

	req2 := makeMask(0, 128, 193) // 193 not in m
	assert.False(t, maskHasAll(m, req2))
}

// ═══════════════════════════════════════════════════════════════════════════
// maskOr
// ═══════════════════════════════════════════════════════════════════════════

func TestMaskOr_Basic(t *testing.T) {
	a := []uint64{0b1010}
	b := []uint64{0b0101}
	result := maskOr(a, b)
	assert.Equal(t, []uint64{0b1111}, result)
}

func TestMaskOr_DifferentLengths(t *testing.T) {
	a := []uint64{0b1}
	b := []uint64{0b10, 0xFF}
	result := maskOr(a, b)
	require.Len(t, result, 2)
	assert.Equal(t, uint64(0b11), result[0])
	assert.Equal(t, uint64(0xFF), result[1])
}

func TestMaskOr_BothNil(t *testing.T) {
	result := maskOr(nil, nil)
	assert.Len(t, result, 0)
}

// ═══════════════════════════════════════════════════════════════════════════
// maskAndNot
// ═══════════════════════════════════════════════════════════════════════════

func TestMaskAndNot_Basic(t *testing.T) {
	a := []uint64{0b1111}
	b := []uint64{0b0101}
	result := maskAndNot(a, b)
	assert.Equal(t, []uint64{0b1010}, result)
}

func TestMaskAndNot_BShorter(t *testing.T) {
	a := []uint64{0xFF, 0xFF}
	b := []uint64{0x0F}
	result := maskAndNot(a, b)
	require.Len(t, result, 2)
	assert.Equal(t, uint64(0xF0), result[0])
	assert.Equal(t, uint64(0xFF), result[1])
}

func TestMaskAndNot_BNil(t *testing.T) {
	a := []uint64{0xAB}
	result := maskAndNot(a, nil)
	assert.Equal(t, []uint64{0xAB}, result)
}

// ═══════════════════════════════════════════════════════════════════════════
// PrerequisiteRule.Evaluate — No Prerequisites
// ═══════════════════════════════════════════════════════════════════════════

func TestEvaluate_NoPrerequisites(t *testing.T) {
	rule := NewPrerequisiteRule()
	snap := baseSnap()
	// All masks nil → pass
	result := rule.Evaluate(snap)
	assert.True(t, result.Passed)
	assert.Empty(t, result.Violations)
}

func TestEvaluate_ZeroMasks(t *testing.T) {
	rule := NewPrerequisiteRule()
	snap := baseSnap()
	snap.RequiresMask = []uint64{0, 0}
	snap.ParallelMask = []uint64{0}
	result := rule.Evaluate(snap)
	assert.True(t, result.Passed)
}

// ═══════════════════════════════════════════════════════════════════════════
// PrerequisiteRule.Evaluate — Required Prerequisites
// ═══════════════════════════════════════════════════════════════════════════

func TestEvaluate_RequiredPass_AllCompleted(t *testing.T) {
	rule := NewPrerequisiteRule()
	snap := baseSnap()
	snap.RequiresMask = makeMask(2, 5) // requires subjects at index 2 and 5
	snap.StudentPassedMask = makeMask(1, 2, 3, 5, 10) // has 2 and 5
	result := rule.Evaluate(snap)
	assert.True(t, result.Passed)
}

func TestEvaluate_RequiredFail_MissingOne(t *testing.T) {
	rule := NewPrerequisiteRule()
	snap := baseSnap()
	snap.RequiresMask = makeMask(2, 5, 7) // needs 2, 5, 7
	snap.StudentPassedMask = makeMask(2, 5) // missing 7
	result := rule.Evaluate(snap)
	assert.False(t, result.Passed)
	require.Len(t, result.Violations, 1)
	v := result.Violations[0]
	assert.Equal(t, HardRulePrerequisite, v.Rule)
	assert.Contains(t, v.Details["type"], "required")
	// missingMask should have bit 7
	missing := v.Details["missing_mask"].([]uint64)
	assert.Equal(t, makeMask(7), missing)
}

func TestEvaluate_RequiredFail_MissingAll(t *testing.T) {
	rule := NewPrerequisiteRule()
	snap := baseSnap()
	snap.RequiresMask = makeMask(3, 4)
	snap.StudentPassedMask = nil // passed nothing

	result := rule.Evaluate(snap)
	assert.False(t, result.Passed)
	missing := result.Violations[0].Details["missing_mask"].([]uint64)
	assert.Equal(t, makeMask(3, 4), missing)
}

// ═══════════════════════════════════════════════════════════════════════════
// PrerequisiteRule.Evaluate — Parallel Prerequisites
// ═══════════════════════════════════════════════════════════════════════════

func TestEvaluate_ParallelPass_AlreadyPassed(t *testing.T) {
	rule := NewPrerequisiteRule()
	snap := baseSnap()
	snap.ParallelMask = makeMask(10)
	snap.StudentPassedMask = makeMask(10, 20)
	result := rule.Evaluate(snap)
	assert.True(t, result.Passed)
}

func TestEvaluate_ParallelPass_CurrentlyRegistering(t *testing.T) {
	rule := NewPrerequisiteRule()
	snap := baseSnap()
	snap.ParallelMask = makeMask(10)
	snap.StudentPassedMask = nil
	snap.RegisteringSubjectsMask = makeMask(10)
	result := rule.Evaluate(snap)
	assert.True(t, result.Passed)
}

func TestEvaluate_ParallelPass_CombinedPassedAndRegistering(t *testing.T) {
	rule := NewPrerequisiteRule()
	snap := baseSnap()
	snap.ParallelMask = makeMask(10, 20) // needs both
	snap.StudentPassedMask = makeMask(10)
	snap.RegisteringSubjectsMask = makeMask(20) // combined covers both
	result := rule.Evaluate(snap)
	assert.True(t, result.Passed)
}

func TestEvaluate_ParallelFail_NotRegisteredOrPassed(t *testing.T) {
	rule := NewPrerequisiteRule()
	snap := baseSnap()
	snap.ParallelMask = makeMask(10, 20)
	snap.StudentPassedMask = makeMask(10) // has 10 but not 20
	snap.RegisteringSubjectsMask = nil
	result := rule.Evaluate(snap)
	assert.False(t, result.Passed)
	require.Len(t, result.Violations, 1)
	v := result.Violations[0]
	assert.Contains(t, v.Details["type"], "parallel")
	missing := v.Details["missing_mask"].([]uint64)
	assert.Equal(t, makeMask(20), missing)
}

// ═══════════════════════════════════════════════════════════════════════════
// PrerequisiteRule.Evaluate — Combined Required + Parallel
// ═══════════════════════════════════════════════════════════════════════════

func TestEvaluate_RequiredPassParallelFail(t *testing.T) {
	rule := NewPrerequisiteRule()
	snap := baseSnap()
	snap.RequiresMask = makeMask(1, 2)
	snap.ParallelMask = makeMask(5)
	snap.StudentPassedMask = makeMask(1, 2) // required OK but parallel missing
	result := rule.Evaluate(snap)
	assert.False(t, result.Passed)
	assert.Equal(t, "parallel", result.Violations[0].Details["type"])
}

func TestEvaluate_RequiredFailShortCircuits(t *testing.T) {
	rule := NewPrerequisiteRule()
	snap := baseSnap()
	snap.RequiresMask = makeMask(1)
	snap.ParallelMask = makeMask(5)
	snap.StudentPassedMask = nil // fails required first
	result := rule.Evaluate(snap)
	assert.False(t, result.Passed)
	// Should have exactly 1 violation (required), parallel not checked
	require.Len(t, result.Violations, 1)
	assert.Equal(t, "required", result.Violations[0].Details["type"])
}

func TestEvaluate_BothPass(t *testing.T) {
	rule := NewPrerequisiteRule()
	snap := baseSnap()
	snap.RequiresMask = makeMask(1, 2)
	snap.ParallelMask = makeMask(3)
	snap.StudentPassedMask = makeMask(1, 2, 3)
	result := rule.Evaluate(snap)
	assert.True(t, result.Passed)
}

// ═══════════════════════════════════════════════════════════════════════════
// Multi-word masks (>64 bit indices) — validates dynamic bitmask works
// ═══════════════════════════════════════════════════════════════════════════

func TestEvaluate_MultiWord_RequiredPass(t *testing.T) {
	rule := NewPrerequisiteRule()
	snap := baseSnap()
	// Prereq subjects at index 70, 130 (requires 2-3 words)
	snap.RequiresMask = makeMask(70, 130)
	snap.StudentPassedMask = makeMask(0, 70, 100, 130, 200)
	result := rule.Evaluate(snap)
	assert.True(t, result.Passed)
}

func TestEvaluate_MultiWord_RequiredFail(t *testing.T) {
	rule := NewPrerequisiteRule()
	snap := baseSnap()
	snap.RequiresMask = makeMask(70, 130)
	snap.StudentPassedMask = makeMask(70) // missing 130
	result := rule.Evaluate(snap)
	assert.False(t, result.Passed)
	missing := result.Violations[0].Details["missing_mask"].([]uint64)
	assert.Equal(t, makeMask(130), missing)
}

func TestEvaluate_MultiWord_ParallelPass(t *testing.T) {
	rule := NewPrerequisiteRule()
	snap := baseSnap()
	snap.ParallelMask = makeMask(64, 128)
	snap.StudentPassedMask = makeMask(64)
	snap.RegisteringSubjectsMask = makeMask(128)
	result := rule.Evaluate(snap)
	assert.True(t, result.Passed)
}

func TestEvaluate_MultiWord_ParallelFail(t *testing.T) {
	rule := NewPrerequisiteRule()
	snap := baseSnap()
	snap.ParallelMask = makeMask(64, 128, 192)
	snap.StudentPassedMask = makeMask(64)
	snap.RegisteringSubjectsMask = makeMask(128)
	// missing 192
	result := rule.Evaluate(snap)
	assert.False(t, result.Passed)
	missing := result.Violations[0].Details["missing_mask"].([]uint64)
	assert.Equal(t, makeMask(192), missing)
}

// ═══════════════════════════════════════════════════════════════════════════
// Edge: masks of different lengths
// ═══════════════════════════════════════════════════════════════════════════

func TestEvaluate_StudentMaskShorterThanRequired(t *testing.T) {
	rule := NewPrerequisiteRule()
	snap := baseSnap()
	snap.RequiresMask = makeMask(100) // 2 words
	snap.StudentPassedMask = makeMask(0) // 1 word — can't have bit 100
	result := rule.Evaluate(snap)
	assert.False(t, result.Passed)
}

func TestEvaluate_StudentMaskLongerThanRequired(t *testing.T) {
	rule := NewPrerequisiteRule()
	snap := baseSnap()
	snap.RequiresMask = makeMask(5)
	snap.StudentPassedMask = makeMask(5, 100, 200) // much longer, but has bit 5
	result := rule.Evaluate(snap)
	assert.True(t, result.Passed)
}
