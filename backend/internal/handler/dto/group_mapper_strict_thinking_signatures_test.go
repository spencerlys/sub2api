package dto

import (
	"encoding/json"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestGroupMapperExposesStrictThinkingSignaturesOnlyToAdmins(t *testing.T) {
	group := &service.Group{
		ID: 9, Name: "strict", Platform: service.PlatformAnthropic, Status: service.StatusActive, StrictThinkingSignatures: true,
	}

	userJSON, err := json.Marshal(GroupFromService(group))
	require.NoError(t, err)
	require.NotContains(t, string(userJSON), "strict_thinking_signatures")

	adminJSON, err := json.Marshal(GroupFromServiceAdmin(group))
	require.NoError(t, err)
	require.Contains(t, string(adminJSON), `"strict_thinking_signatures":true`)
}
