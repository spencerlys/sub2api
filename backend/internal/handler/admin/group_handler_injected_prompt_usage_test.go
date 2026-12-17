package admin

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGroupRequestsDecodeExcludeInjectedPromptUsage(t *testing.T) {
	var createReq CreateGroupRequest
	require.NoError(t, json.Unmarshal([]byte(`{"name":"b2b","exclude_injected_prompt_usage":true}`), &createReq))
	require.True(t, createReq.ExcludeInjectedPromptUsage)

	var defaults CreateGroupRequest
	require.NoError(t, json.Unmarshal([]byte(`{"name":"plain"}`), &defaults))
	require.False(t, defaults.ExcludeInjectedPromptUsage)

	var updateReq UpdateGroupRequest
	require.NoError(t, json.Unmarshal([]byte(`{"exclude_injected_prompt_usage":false}`), &updateReq))
	require.NotNil(t, updateReq.ExcludeInjectedPromptUsage)
	require.False(t, *updateReq.ExcludeInjectedPromptUsage)

	var omitted UpdateGroupRequest
	require.NoError(t, json.Unmarshal([]byte(`{}`), &omitted))
	require.Nil(t, omitted.ExcludeInjectedPromptUsage)
}
