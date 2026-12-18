package service

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/stretchr/testify/require"
)

// memThinkingSignatureStore is an in-memory ThinkingSignatureStore for tests.
type memThinkingSignatureStore struct {
	mu          sync.Mutex
	hashes      map[string]time.Duration
	lookupErr   error
	markErr     error
	lookupCalls int
	markCalls   int
}

func newMemThinkingSignatureStore() *memThinkingSignatureStore {
	return &memThinkingSignatureStore{hashes: map[string]time.Duration{}}
}

func (m *memThinkingSignatureStore) MarkIssued(_ context.Context, hashes []string, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.markCalls++
	if m.markErr != nil {
		return m.markErr
	}
	for _, h := range hashes {
		m.hashes[h] = ttl
	}
	return nil
}

func (m *memThinkingSignatureStore) CountIssued(_ context.Context, hashes []string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lookupCalls++
	if m.lookupErr != nil {
		return 0, m.lookupErr
	}
	n := 0
	for _, h := range hashes {
		if _, ok := m.hashes[h]; ok {
			n++
		}
	}
	return n, nil
}

func (m *memThinkingSignatureStore) has(signature string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.hashes[HashThinkingSignature(signature)]
	return ok
}

func (m *memThinkingSignatureStore) ttlOf(signature string) time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.hashes[HashThinkingSignature(signature)]
}

func (m *memThinkingSignatureStore) add(signatures ...string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range signatures {
		m.hashes[HashThinkingSignature(s)] = time.Hour
	}
}

func TestHashThinkingSignature(t *testing.T) {
	// SHA-256("abc") = ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad
	require.Equal(t, "ba7816bf8f01cfea414140de5dae2223", HashThinkingSignature("abc"))
	require.Len(t, HashThinkingSignature("EqQBCkYIBxgCKkBsig"), 32)
	require.Equal(t, HashThinkingSignature("EqQBCkYIBxgCKkBsig"), HashThinkingSignature("EqQBCkYIBxgCKkBsig"))
	// One changed byte must give a different hash.
	require.NotEqual(t, HashThinkingSignature("EqQBCkYIBxgCKkBsig"), HashThinkingSignature("EqQBCkYIBxgCKkBsih"))
}

func TestExtractResponseThinkingSignatures(t *testing.T) {
	body := []byte(`{"id":"msg_1","type":"message","role":"assistant","model":"claude-sonnet-4-6","content":[
		{"type":"thinking","thinking":"let me think","signature":"sig-one"},
		{"type":"redacted_thinking","data":"opaque"},
		{"type":"text","text":"the word signature appears here","signature":"not-a-thinking-block"},
		{"type":"thinking","thinking":"empty","signature":""},
		{"type":"thinking","thinking":"second","signature":"sig-two"}
	],"usage":{"input_tokens":1,"output_tokens":2}}`)
	require.Equal(t, []string{"sig-one", "sig-two"}, ExtractResponseThinkingSignatures(body))

	require.Nil(t, ExtractResponseThinkingSignatures([]byte(`{"content":[{"type":"text","text":"hi"}]}`)))
	require.Nil(t, ExtractResponseThinkingSignatures(nil))
	require.Nil(t, ExtractResponseThinkingSignatures([]byte(`not json "signature"`)))
}

func TestExtractRequestThinkingSignatures(t *testing.T) {
	body := []byte(`{"model":"claude-sonnet-4-6","thinking":{"type":"enabled","budget_tokens":1024},"messages":[
		{"role":"user","content":"hello"},
		{"role":"assistant","content":[
			{"type":"thinking","thinking":"a","signature":"req-sig-1"},
			{"type":"text","text":"answer"}
		]},
		{"role":"user","content":[{"type":"text","text":"more"}]},
		{"role":"assistant","content":[
			{"type":"thinking","thinking":"b","signature":""},
			{"type":"thinking","thinking":"c","signature":123},
			{"type":"redacted_thinking","data":"x"},
			{"type":"thinking","thinking":"d","signature":"req-sig-2"}
		]},
		{"role":"user","content":"again"}
	]}`)
	require.Equal(t, []string{"req-sig-1", "req-sig-2"}, ExtractRequestThinkingSignatures(body))
	require.Nil(t, ExtractRequestThinkingSignatures([]byte(`{"messages":[{"role":"user","content":"no thinking"}]}`)))
}

func collectStreamSignatures(events []string) []string {
	var got []string
	c := newThinkingSignatureStreamCollector(func(sig string) { got = append(got, sig) })
	for _, ev := range events {
		c.ObserveString(ev)
	}
	c.Finish()
	return got
}

func TestThinkingSignatureStreamCollector(t *testing.T) {
	cases := []struct {
		name   string
		events []string
		want   []string
	}{
		{
			name: "single signature_delta",
			events: []string{
				`{"type":"message_start","message":{"id":"m","content":[]}}`,
				`{"type":"content_block_start","index":0,"content_block":{"type":"thinking","thinking":"","signature":""}}`,
				`{"type":"content_block_delta","index":0,"delta":{"type":"thinking_delta","thinking":"hmm"}}`,
				`{"type":"content_block_delta","index":0,"delta":{"type":"signature_delta","signature":"EqQBfull"}}`,
				`{"type":"content_block_stop","index":0}`,
				`{"type":"message_stop"}`,
			},
			want: []string{"EqQBfull"},
		},
		{
			name: "signature split across delta events",
			events: []string{
				`{"type":"content_block_start","index":0,"content_block":{"type":"thinking","thinking":""}}`,
				`{"type":"content_block_delta","index":0,"delta":{"type":"signature_delta","signature":"part-a/"}}`,
				`{"type":"content_block_delta","index":0,"delta":{"type":"signature_delta","signature":"part-b"}}`,
				`{"type":"content_block_stop","index":0}`,
			},
			want: []string{"part-a/part-b"},
		},
		{
			name: "signature on content_block_start",
			events: []string{
				`{"type":"content_block_start","index":2,"content_block":{"type":"thinking","thinking":"pre","signature":"start-sig"}}`,
				`{"type":"content_block_stop","index":2}`,
			},
			want: []string{"start-sig"},
		},
		{
			name: "interleaved blocks keep separate signatures",
			events: []string{
				`{"type":"content_block_start","index":0,"content_block":{"type":"thinking","thinking":""}}`,
				`{"type":"content_block_start","index":1,"content_block":{"type":"thinking","thinking":""}}`,
				`{"type":"content_block_delta","index":1,"delta":{"type":"signature_delta","signature":"one-"}}`,
				`{"type":"content_block_delta","index":0,"delta":{"type":"signature_delta","signature":"zero"}}`,
				`{"type":"content_block_delta","index":1,"delta":{"type":"signature_delta","signature":"x"}}`,
				`{"type":"content_block_stop","index":0}`,
				`{"type":"content_block_stop","index":1}`,
			},
			want: []string{"zero", "one-x"},
		},
		{
			name: "stream ends without stop",
			events: []string{
				`{"type":"content_block_start","index":0,"content_block":{"type":"thinking","thinking":""}}`,
				`{"type":"content_block_delta","index":0,"delta":{"type":"signature_delta","signature":"dangling"}}`,
			},
			want: []string{"dangling"},
		},
		{
			name: "text mentioning signature and non-thinking blocks are ignored",
			events: []string{
				`{"type":"content_block_start","index":0,"content_block":{"type":"text","text":"","signature":"fake"}}`,
				`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"the \"signature\" field"}}`,
				`{"type":"content_block_stop","index":0}`,
				`{"type":"content_block_start","index":1,"content_block":{"type":"redacted_thinking","data":"zzz"}}`,
				`{"type":"content_block_stop","index":1}`,
			},
			want: nil,
		},
		{
			name: "empty signature delta",
			events: []string{
				`{"type":"content_block_start","index":0,"content_block":{"type":"thinking","thinking":""}}`,
				`{"type":"content_block_delta","index":0,"delta":{"type":"signature_delta","signature":""}}`,
				`{"type":"content_block_stop","index":0}`,
			},
			want: nil,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, collectStreamSignatures(tc.events))
		})
	}
}

func TestThinkingSignatureStreamCollector_NilIsNoop(t *testing.T) {
	var c *thinkingSignatureStreamCollector
	c.ObserveString(`{"type":"content_block_delta","index":0,"delta":{"type":"signature_delta","signature":"x"}}`)
	c.Observe([]byte(`{}`))
	c.Finish()
}

func TestThinkingSignatureStreamCollector_BoundsOversizedSignature(t *testing.T) {
	big := strings.Repeat("A", maxThinkingSignatureAccumulateBytes)
	got := collectStreamSignatures([]string{
		`{"type":"content_block_start","index":0,"content_block":{"type":"thinking","thinking":""}}`,
		`{"type":"content_block_delta","index":0,"delta":{"type":"signature_delta","signature":"head"}}`,
		`{"type":"content_block_delta","index":0,"delta":{"type":"signature_delta","signature":"` + big + `"}}`,
		`{"type":"content_block_stop","index":0}`,
	})
	require.Nil(t, got, "an oversized signature is not tracked")
}

const strictTestRequestTwoSigs = `{"model":"claude-sonnet-4-6","messages":[
	{"role":"user","content":"q"},
	{"role":"assistant","content":[{"type":"thinking","thinking":"a","signature":"known-1"},{"type":"text","text":"x"}]},
	{"role":"user","content":"q2"},
	{"role":"assistant","content":[{"type":"thinking","thinking":"b","signature":"SIG-2"},{"type":"text","text":"y"}]},
	{"role":"user","content":"q3"}
]}`

func TestDecideSignatureRectify(t *testing.T) {
	ctx := context.Background()
	body := []byte(strictTestRequestTwoSigs)

	t.Run("strict off rectifies without lookup", func(t *testing.T) {
		store := newMemThinkingSignatureStore()
		reg := newThinkingSignatureRegistry(store, nil)
		d := reg.DecideSignatureRectify(ctx, false, body)
		require.True(t, d.Rectify)
		require.Equal(t, ThinkingSignatureReasonStrictOff, d.Reason)
		require.Zero(t, store.lookupCalls)
	})

	t.Run("all known rectifies", func(t *testing.T) {
		store := newMemThinkingSignatureStore()
		store.add("known-1", "SIG-2")
		d := newThinkingSignatureRegistry(store, nil).DecideSignatureRectify(ctx, true, body)
		require.True(t, d.Rectify)
		require.Equal(t, ThinkingSignatureReasonAllKnown, d.Reason)
		require.Equal(t, 2, d.Checked)
	})

	t.Run("one unknown passes the 400 through", func(t *testing.T) {
		store := newMemThinkingSignatureStore()
		store.add("known-1", "SIG-1") // SIG-2 differs by one byte from what we issued
		d := newThinkingSignatureRegistry(store, nil).DecideSignatureRectify(ctx, true, body)
		require.False(t, d.Rectify)
		require.Equal(t, ThinkingSignatureReasonUnknown, d.Reason)
		require.Equal(t, 2, d.Checked)
		require.Equal(t, 1, d.Unknown)
	})

	t.Run("duplicate signatures are checked once", func(t *testing.T) {
		store := newMemThinkingSignatureStore()
		store.add("dup")
		dup := []byte(`{"messages":[{"role":"assistant","content":[{"type":"thinking","thinking":"a","signature":"dup"}]},{"role":"assistant","content":[{"type":"thinking","thinking":"b","signature":"dup"}]}]}`)
		d := newThinkingSignatureRegistry(store, nil).DecideSignatureRectify(ctx, true, dup)
		require.True(t, d.Rectify)
		require.Equal(t, 1, d.Checked)
	})

	t.Run("redis error fails open", func(t *testing.T) {
		store := newMemThinkingSignatureStore()
		store.lookupErr = errors.New("dial tcp: connection refused")
		d := newThinkingSignatureRegistry(store, nil).DecideSignatureRectify(ctx, true, body)
		require.True(t, d.Rectify)
		require.Equal(t, ThinkingSignatureReasonLookupFailed, d.Reason)
		require.Equal(t, 1, store.lookupCalls)
	})

	t.Run("no registry fails open", func(t *testing.T) {
		var reg *ThinkingSignatureRegistry
		d := reg.DecideSignatureRectify(ctx, true, body)
		require.True(t, d.Rectify)
		require.Equal(t, ThinkingSignatureReasonUnavailable, d.Reason)
	})

	t.Run("recording disabled fails open", func(t *testing.T) {
		store := newMemThinkingSignatureStore()
		reg := newThinkingSignatureRegistry(store, nil)
		disabled := false
		reg.applySettings(&RectifierSettings{SignatureRegistryRecordEnabled: &disabled})
		d := reg.DecideSignatureRectify(ctx, true, body)
		require.True(t, d.Rectify)
		require.Equal(t, ThinkingSignatureReasonRecordingDisabled, d.Reason)
		require.Zero(t, store.lookupCalls)
	})

	t.Run("request without signatures rectifies", func(t *testing.T) {
		store := newMemThinkingSignatureStore()
		d := newThinkingSignatureRegistry(store, nil).DecideSignatureRectify(ctx, true, []byte(`{"messages":[{"role":"user","content":"hi"}]}`))
		require.True(t, d.Rectify)
		require.Equal(t, ThinkingSignatureReasonNoSignatures, d.Reason)
		require.Zero(t, store.lookupCalls)
	})
}

func TestThinkingSignatureRegistry_RecordsAsynchronouslyWithTTL(t *testing.T) {
	store := newMemThinkingSignatureStore()
	reg := newThinkingSignatureRegistry(store, nil)
	reg.applySettings(&RectifierSettings{SignatureRegistryTTLDays: 7})
	reg.start()
	reg.RecordSignature("issued-a")
	reg.RecordSignature("issued-b")
	reg.RecordSignature("")
	reg.Stop() // flushes the queue

	require.True(t, store.has("issued-a"))
	require.True(t, store.has("issued-b"))
	require.False(t, store.has(""))
	require.Equal(t, 7*24*time.Hour, store.ttlOf("issued-a"))
}

func TestThinkingSignatureRegistry_DefaultTTLIs30Days(t *testing.T) {
	store := newMemThinkingSignatureStore()
	reg := newThinkingSignatureRegistry(store, nil)
	reg.start()
	reg.RecordSignature("issued")
	reg.Stop()
	require.Equal(t, 30*24*time.Hour, store.ttlOf("issued"))
}

func TestThinkingSignatureRegistry_RecordNeverBlocksAndDropsOnOverflow(t *testing.T) {
	store := newMemThinkingSignatureStore()
	reg := newThinkingSignatureRegistry(store, nil) // writer not started: nothing drains the queue
	done := make(chan struct{})
	go func() {
		for i := 0; i < thinkingSignatureRecordQueueSize+100; i++ {
			reg.RecordSignature("sig-" + string(rune('a'+i%26)) + strings.Repeat("x", i%7))
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("RecordSignature blocked on a full queue")
	}
	require.EqualValues(t, 100, reg.dropped.Load())
}

func TestThinkingSignatureRegistry_RecordingSwitch(t *testing.T) {
	store := newMemThinkingSignatureStore()
	reg := newThinkingSignatureRegistry(store, nil)
	require.True(t, reg.RecordingEnabled(), "recording defaults to on")

	off := false
	reg.applySettings(&RectifierSettings{SignatureRegistryRecordEnabled: &off})
	require.False(t, reg.RecordingEnabled())
	reg.start()
	reg.RecordSignature("while-off")
	reg.Stop()
	require.False(t, store.has("while-off"))

	var nilReg *ThinkingSignatureRegistry
	require.False(t, nilReg.RecordingEnabled())
	nilReg.RecordSignature("x") // must not panic
	nilReg.Stop()
}

func TestThinkingSignatureRegistry_StoreWriteErrorIsSwallowed(t *testing.T) {
	store := newMemThinkingSignatureStore()
	store.markErr = errors.New("redis down")
	reg := newThinkingSignatureRegistry(store, nil)
	reg.start()
	reg.RecordSignature("lost")
	reg.Stop()
	require.Equal(t, 1, store.markCalls)
	require.False(t, store.has("lost"))
}

func TestThinkingSignatureRegistry_WarnAtMostOncePerMinute(t *testing.T) {
	reg := newThinkingSignatureRegistry(newMemThinkingSignatureStore(), nil)
	now := time.Unix(1_700_000_000, 0)
	reg.now = func() time.Time { return now }

	reg.warnf("first")
	first := reg.lastWarnAt.Load()
	require.NotZero(t, first)

	now = now.Add(30 * time.Second)
	reg.warnf("suppressed")
	require.Equal(t, first, reg.lastWarnAt.Load(), "a second warning within a minute is suppressed")

	now = now.Add(31 * time.Second)
	reg.warnf("allowed")
	require.Equal(t, now.UnixNano(), reg.lastWarnAt.Load())
}

func TestRectifierSettingsSignatureRegistryDefaults(t *testing.T) {
	var nilSettings *RectifierSettings
	require.True(t, nilSettings.IsSignatureRegistryRecordEnabled())
	require.Equal(t, 30, nilSettings.EffectiveSignatureRegistryTTLDays())

	s := DefaultRectifierSettings()
	require.True(t, s.IsSignatureRegistryRecordEnabled())
	require.Equal(t, 30, s.EffectiveSignatureRegistryTTLDays())

	s.SignatureRegistryTTLDays = 10_000
	require.Equal(t, MaxSignatureRegistryTTLDays, s.EffectiveSignatureRegistryTTLDays())
}

// A lost issued hash (full queue or failed store write) could belong to a
// genuine conversation, so strict groups rectify until that hash would have
// expired anyway.
func TestDecideSignatureRectify_FailsOpenAfterRecordLoss(t *testing.T) {
	ctx := context.Background()
	body := []byte(strictTestRequestTwoSigs)
	now := time.Unix(1_700_000_000, 0)

	for name, lose := range map[string]func(*ThinkingSignatureRegistry, *memThinkingSignatureStore){
		"queue full": func(reg *ThinkingSignatureRegistry, _ *memThinkingSignatureStore) {
			for i := 0; i <= thinkingSignatureRecordQueueSize; i++ {
				reg.enqueue("h")
			}
		},
		"store write failed": func(reg *ThinkingSignatureRegistry, store *memThinkingSignatureStore) {
			store.markErr = errors.New("redis down")
			reg.write([]string{"h"})
			store.markErr = nil
		},
	} {
		t.Run(name, func(t *testing.T) {
			store := newMemThinkingSignatureStore()
			store.add("known-1")
			reg := newThinkingSignatureRegistry(store, nil)
			reg.now = func() time.Time { return now }

			require.False(t, reg.DecideSignatureRectify(ctx, true, body).Rectify, "no loss yet: unknown signature is rejected")

			lose(reg, store)
			d := reg.DecideSignatureRectify(ctx, true, body)
			require.True(t, d.Rectify)
			require.Equal(t, ThinkingSignatureReasonRecentLoss, d.Reason)

			now = now.Add(thinkingSignatureDefaultTTL + time.Second)
			require.False(t, reg.DecideSignatureRectify(ctx, true, body).Rectify, "strict again once a lost hash would have expired")
			now = time.Unix(1_700_000_000, 0)
		})
	}
}

func TestStrictThinkingSignatureDecision_SkipsBedrock(t *testing.T) {
	store := newMemThinkingSignatureStore()
	svc := &GatewayService{thinkingSignatureRegistry: newThinkingSignatureRegistry(store, nil)}
	ctx := context.WithValue(context.Background(), ctxkey.Group, &Group{StrictThinkingSignatures: true})
	model := "claude-opus-5-5"
	require.Equal(t, ThinkingProtocolAnthropicStrict, ResolveThinkingProtocol(model))

	oauth := &Account{Platform: PlatformAnthropic, Type: AccountTypeOAuth}
	require.False(t, svc.strictThinkingSignatureDecision(ctx, oauth, model, []byte(strictTestRequestTwoSigs)).Rectify)

	lookups := store.lookupCalls
	bedrock := &Account{Platform: PlatformAnthropic, Type: AccountTypeBedrock}
	d := svc.strictThinkingSignatureDecision(ctx, bedrock, model, []byte(strictTestRequestTwoSigs))
	require.True(t, d.Rectify)
	require.Equal(t, lookups, store.lookupCalls, "bedrock signatures are never looked up")
}
