package service

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestPlanInjectedUsageAdjustment(t *testing.T) {
	const off = 500
	tests := []struct {
		name        string
		in          injectedUsageCounts
		clientCC    bool
		wantOK      bool
		wantMode    injectedUsageMode
		wantTTL     string
		wantAdjusts injectedUsageCounts
	}{
		{
			name: "client cache_control: cache_read absorbs first", clientCC: true,
			in:     injectedUsageCounts{Input: 900, CacheRead: 600, CacheCreation: 700, Creation5m: 700},
			wantOK: true, wantMode: injectedUsageModeCacheRead,
			wantAdjusts: injectedUsageCounts{Input: 900, CacheRead: 100, CacheCreation: 700, Creation5m: 700},
		},
		{
			name: "client cache_control: cache_creation 1h part absorbs", clientCC: true,
			in:     injectedUsageCounts{Input: 900, CacheRead: 499, CacheCreation: 1500, Creation5m: 800, Creation1h: 700},
			wantOK: true, wantMode: injectedUsageModeCacheCreation, wantTTL: "1h",
			wantAdjusts: injectedUsageCounts{Input: 900, CacheRead: 499, CacheCreation: 1000, Creation5m: 800, Creation1h: 200},
		},
		{
			name: "client cache_control: cache_creation 5m part absorbs", clientCC: true,
			in:     injectedUsageCounts{Input: 10, CacheCreation: 1200, Creation5m: 900, Creation1h: 300},
			wantOK: true, wantMode: injectedUsageModeCacheCreation, wantTTL: "5m",
			wantAdjusts: injectedUsageCounts{Input: 10, CacheCreation: 700, Creation5m: 400, Creation1h: 300},
		},
		{
			name: "client cache_control: aggregate without breakdown", clientCC: true,
			in:     injectedUsageCounts{Input: 10, CacheCreation: 600},
			wantOK: true, wantMode: injectedUsageModeCacheCreation,
			wantAdjusts: injectedUsageCounts{Input: 10, CacheCreation: 100},
		},
		{
			name: "client cache_control: breakdown parts too small, falls to input", clientCC: true,
			in:     injectedUsageCounts{Input: 800, CacheCreation: 600, Creation5m: 300, Creation1h: 300},
			wantOK: true, wantMode: injectedUsageModeInput,
			wantAdjusts: injectedUsageCounts{Input: 300, CacheCreation: 600, Creation5m: 300, Creation1h: 300},
		},
		{
			name: "client cache_control: nothing can absorb", clientCC: true,
			in:     injectedUsageCounts{Input: 499, CacheRead: 499, CacheCreation: 499, Creation5m: 499},
			wantOK: false,
		},
		{
			name: "no client cache_control, no cache: input", clientCC: false,
			in:     injectedUsageCounts{Input: 1508},
			wantOK: true, wantMode: injectedUsageModeCollapse,
			wantAdjusts: injectedUsageCounts{Input: 1008},
		},
		{
			name: "no client cache_control: cache buckets folded into input", clientCC: false,
			in:     injectedUsageCounts{Input: 50, CacheRead: 300, CacheCreation: 2000, Creation1h: 2000},
			wantOK: true, wantMode: injectedUsageModeCollapse,
			wantAdjusts: injectedUsageCounts{Input: 1850},
		},
		{
			name: "no client cache_control but large cache_read: bucket rule keeps the bill from rising", clientCC: false,
			in:     injectedUsageCounts{Input: 50, CacheRead: 9000, CacheCreation: 100},
			wantOK: true, wantMode: injectedUsageModeCacheRead,
			wantAdjusts: injectedUsageCounts{Input: 50, CacheRead: 8500, CacheCreation: 100},
		},
		{
			name: "no client cache_control, too few tokens", clientCC: false,
			in:     injectedUsageCounts{Input: 499},
			wantOK: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan, ok := planInjectedUsageAdjustment(tt.in, off, tt.clientCC)
			require.Equal(t, tt.wantOK, ok)
			if !ok {
				return
			}
			require.Equal(t, tt.wantMode, plan.mode)
			require.Equal(t, tt.wantTTL, plan.creationTTL)
			require.Equal(t, tt.wantAdjusts, plan.apply(tt.in, off))
		})
	}
}

// Every adjustment must keep all buckets non-negative and must never make the
// bill larger than the unadjusted one (input 1x, cache read 0.1x, cache write
// 5m 1.25x / 1h 2x).
func TestInjectedUsageAdjustmentNeverNegativeNorMoreExpensive(t *testing.T) {
	cost := func(u injectedUsageCounts) float64 {
		creation5m, creation1h := u.Creation5m, u.Creation1h
		if creation5m == 0 && creation1h == 0 {
			creation5m = u.CacheCreation
		}
		return float64(u.Input) + 0.1*float64(u.CacheRead) + 1.25*float64(creation5m) + 2*float64(creation1h)
	}
	r := rand.New(rand.NewPCG(1, 2))
	for i := 0; i < 20000; i++ {
		c5, c1 := r.IntN(3000), r.IntN(3000)
		if r.IntN(3) == 0 {
			c5, c1 = 0, 0
		}
		in := injectedUsageCounts{Input: r.IntN(3000), CacheRead: r.IntN(3000), Creation5m: c5, Creation1h: c1, CacheCreation: c5 + c1}
		if r.IntN(4) == 0 {
			in.CacheCreation = r.IntN(3000)
			in.Creation5m, in.Creation1h = 0, 0
		}
		off := 1 + r.IntN(1500)
		clientCC := r.IntN(2) == 0
		plan, ok := planInjectedUsageAdjustment(in, off, clientCC)
		if !ok {
			continue
		}
		out := plan.apply(in, off)
		require.GreaterOrEqual(t, out.Input, 0, "%+v off=%d", in, off)
		require.GreaterOrEqual(t, out.CacheRead, 0, "%+v off=%d", in, off)
		require.GreaterOrEqual(t, out.CacheCreation, 0, "%+v off=%d", in, off)
		require.GreaterOrEqual(t, out.Creation5m, 0, "%+v off=%d", in, off)
		require.GreaterOrEqual(t, out.Creation1h, 0, "%+v off=%d", in, off)
		require.LessOrEqual(t, cost(out), cost(in)+1e-9, "%+v off=%d plan=%+v", in, off, plan)
		// Exactly the offset leaves the prompt total.
		require.Equal(t, in.Input+in.CacheRead+in.creationTotal()-off, out.Input+out.CacheRead+out.creationTotal(), "%+v off=%d", in, off)
	}
}

func TestWriteInjectedUsageCountsKeepsOtherBytes(t *testing.T) {
	body := []byte("{\"id\":\"msg_1\",\n  \"content\":[{\"type\":\"text\",\"text\":\"input_tokens 1508\"}],\n  \"usage\": { \"input_tokens\": 1508 ,\"cache_creation_input_tokens\":0,\"cache_read_input_tokens\":0, \"output_tokens\": 9, \"service_tier\":\"standard\"}}")
	before, present := readInjectedUsageCounts(body, "usage")
	require.Equal(t, injectedUsageCounts{Input: 1508}, before)
	after := injectedUsageCounts{Input: 1000}
	out, changed := writeInjectedUsageCounts(body, "usage", before, after, present)
	require.True(t, changed)
	want := strings.Replace(string(body), `"input_tokens": 1508 `, `"input_tokens": 1000 `, 1)
	require.Equal(t, want, string(out))
}

func TestInjectedUsageAdjusterNonStreamBody(t *testing.T) {
	a := &injectedUsageAdjuster{offset: 508, clientCacheControl: false}
	body := []byte(`{"id":"m","usage":{"input_tokens":20,"cache_creation_input_tokens":1600,"cache_read_input_tokens":0,"cache_creation":{"ephemeral_5m_input_tokens":0,"ephemeral_1h_input_tokens":1600},"output_tokens":3}}`)
	usage := &ClaudeUsage{InputTokens: 20, CacheCreationInputTokens: 1600, CacheCreation1hTokens: 1600, OutputTokens: 3}
	out := a.adjustNonStreamBody(body, usage)
	require.JSONEq(t, `{"id":"m","usage":{"input_tokens":1112,"cache_creation_input_tokens":0,"cache_read_input_tokens":0,"cache_creation":{"ephemeral_5m_input_tokens":0,"ephemeral_1h_input_tokens":0},"output_tokens":3}}`, string(out))
	require.Equal(t, 1112, usage.InputTokens)
	require.Equal(t, 0, usage.CacheCreationInputTokens)
	require.Equal(t, 0, usage.CacheCreation1hTokens)
	require.Equal(t, 3, usage.OutputTokens)

	// Nothing can absorb the offset: body and usage stay as they are.
	small := []byte(`{"usage":{"input_tokens":12,"output_tokens":3}}`)
	usage = &ClaudeUsage{InputTokens: 12, OutputTokens: 3}
	require.Equal(t, string(small), string((&injectedUsageAdjuster{offset: 508}).adjustNonStreamBody(small, usage)))
	require.Equal(t, 12, usage.InputTokens)
}

func TestInjectedUsageAdjusterSSEEvents(t *testing.T) {
	t.Run("bucket rule on cache_read, message_delta repeats cumulative usage", func(t *testing.T) {
		a := &injectedUsageAdjuster{offset: 500, clientCacheControl: true}
		start := []byte(`{"type":"message_start","message":{"id":"m","usage":{"input_tokens":12,"cache_creation_input_tokens":40,"cache_read_input_tokens":9000,"output_tokens":1}}}`)
		out, changed := a.adjustSSEData("message_start", start)
		require.True(t, changed)
		require.Equal(t, strings.Replace(string(start), `"cache_read_input_tokens":9000`, `"cache_read_input_tokens":8500`, 1), string(out))

		delta := []byte(`{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"input_tokens":12,"cache_creation_input_tokens":40,"cache_read_input_tokens":9000,"output_tokens":77}}`)
		out, changed = a.adjustSSEData("message_delta", delta)
		require.True(t, changed)
		require.Equal(t, strings.Replace(string(delta), `"cache_read_input_tokens":9000`, `"cache_read_input_tokens":8500`, 1), string(out))

		onlyOutput := []byte(`{"type":"message_delta","usage":{"output_tokens":77}}`)
		out, changed = a.adjustSSEData("message_delta", onlyOutput)
		require.False(t, changed)
		require.Equal(t, string(onlyOutput), string(out))
	})

	t.Run("collapse applies to message_delta input_tokens", func(t *testing.T) {
		a := &injectedUsageAdjuster{offset: 500}
		start := []byte(`{"type":"message_start","message":{"usage":{"input_tokens":30,"cache_creation_input_tokens":900,"cache_read_input_tokens":0,"cache_creation":{"ephemeral_5m_input_tokens":0,"ephemeral_1h_input_tokens":900}}}}`)
		out, changed := a.adjustSSEData("message_start", start)
		require.True(t, changed)
		require.EqualValues(t, 430, gjson.GetBytes(out, "message.usage.input_tokens").Int())
		require.EqualValues(t, 0, gjson.GetBytes(out, "message.usage.cache_creation_input_tokens").Int())
		require.EqualValues(t, 0, gjson.GetBytes(out, "message.usage.cache_creation.ephemeral_1h_input_tokens").Int())

		delta := []byte(`{"type":"message_delta","usage":{"input_tokens":30,"output_tokens":5}}`)
		out, changed = a.adjustSSEData("message_delta", delta)
		require.True(t, changed)
		require.Equal(t, `{"type":"message_delta","usage":{"input_tokens":430,"output_tokens":5}}`, string(out))
	})

	t.Run("not absorbable: nothing changes", func(t *testing.T) {
		a := &injectedUsageAdjuster{offset: 500}
		start := []byte(`{"type":"message_start","message":{"usage":{"input_tokens":30}}}`)
		out, changed := a.adjustSSEData("message_start", start)
		require.False(t, changed)
		require.Equal(t, string(start), string(out))
		delta := []byte(`{"type":"message_delta","usage":{"input_tokens":30,"output_tokens":5}}`)
		_, changed = a.adjustSSEData("message_delta", delta)
		require.False(t, changed)
	})
}

func TestRequestBodyHasCacheControl(t *testing.T) {
	for _, tc := range []struct {
		body string
		want bool
	}{
		{`{"messages":[{"role":"user","content":"cache_control"}]}`, false},
		{`{"system":"x","messages":[{"role":"user","content":[{"type":"text","text":"\"cache_control\""}]}]}`, false},
		{`{"cache_control":{"type":"ephemeral"},"messages":[]}`, true},
		{`{"system":[{"type":"text","text":"s","cache_control":{"type":"ephemeral"}}]}`, true},
		{`{"tools":[{"name":"t","cache_control":{"type":"ephemeral"}}]}`, true},
		{`{"messages":[{"role":"user","content":[{"type":"text","text":"a","cache_control":{"type":"ephemeral"}}]}]}`, true},
		{`{"messages":[{"role":"user","content":[{"type":"tool_result","tool_use_id":"x","content":[{"type":"text","text":"r","cache_control":{"type":"ephemeral"}}]}]}]}`, true},
	} {
		require.Equal(t, tc.want, requestBodyHasCacheControl([]byte(tc.body)), tc.body)
	}
}
