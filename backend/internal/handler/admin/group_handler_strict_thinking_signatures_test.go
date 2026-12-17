package admin

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGroupRequestsDecodeStrictThinkingSignatures(t *testing.T) {
	var createReq CreateGroupRequest
	require.NoError(t, json.Unmarshal([]byte(`{"name":"strict","strict_thinking_signatures":true}`), &createReq))
	require.True(t, createReq.StrictThinkingSignatures)

	var updateReq UpdateGroupRequest
	require.NoError(t, json.Unmarshal([]byte(`{"strict_thinking_signatures":false}`), &updateReq))
	require.NotNil(t, updateReq.StrictThinkingSignatures)
	require.False(t, *updateReq.StrictThinkingSignatures)

	var untouched UpdateGroupRequest
	require.NoError(t, json.Unmarshal([]byte(`{"name":"other"}`), &untouched))
	require.Nil(t, untouched.StrictThinkingSignatures, "an update that omits the field must leave it unchanged")
}
