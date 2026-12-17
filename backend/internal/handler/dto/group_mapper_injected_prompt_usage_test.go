package dto

import (
	"encoding/json"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestGroupMapperExposesExcludeInjectedPromptUsageOnlyToAdmins(t *testing.T) {
	group := &service.Group{
		ID: 9, Name: "b2b", Platform: service.PlatformAnthropic, Status: service.StatusActive, ExcludeInjectedPromptUsage: true,
	}

	userJSON, err := json.Marshal(GroupFromService(group))
	require.NoError(t, err)
	require.NotContains(t, string(userJSON), "exclude_injected_prompt_usage")

	adminJSON, err := json.Marshal(GroupFromServiceAdmin(group))
	require.NoError(t, err)
	require.Contains(t, string(adminJSON), `"exclude_injected_prompt_usage":true`)
}
