package service

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Model names come from client input: the warning dedupe set stays bounded and
// warnings for new names beyond the cap are rate-limited globally.
func TestClaimFamilyFallbackWarn_BoundedAndRateLimited(t *testing.T) {
	s := &PricingService{}
	now := time.Now()
	warned := 0
	for i := 0; i < 5*familyFallbackWarnedMax; i++ {
		if s.claimFamilyFallbackWarn(fmt.Sprintf("model-%d\x00entry", i), now) {
			warned++
		}
	}
	require.Len(t, s.familyFallbackWarned, familyFallbackWarnedMax)
	require.Equal(t, familyFallbackWarnedMax, warned, "beyond the cap nothing more is logged within the interval")
	require.False(t, s.claimFamilyFallbackWarn("model-0\x00entry", now.Add(time.Hour)), "a seen pair never warns again")

	later := now.Add(familyFallbackOverflowWarnInterval)
	require.True(t, s.claimFamilyFallbackWarn("brand-new\x00entry", later), "one overflow warning per interval")
	require.False(t, s.claimFamilyFallbackWarn("another-new\x00entry", later.Add(time.Second)))
	require.Len(t, s.familyFallbackWarned, familyFallbackWarnedMax)
}
