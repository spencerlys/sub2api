//go:build unit

package service

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	"github.com/stretchr/testify/require"
)

type accountHealthRepoStub struct {
	accounts     []Account
	usage        map[int64]*AccountHealthUsage
	errs         map[int64]*AccountHealthErrors
	windows      map[int64]*AccountHealthWindowUsage
	ownerFilter  *int64
	usageCalls   [][]int64
	errorCalls   [][]int64
	windowCalls  [][]int64
	windowBounds []AccountHealthWindowBound
	start, end   time.Time
	usageExcl    []int64
	errorExcl    []int64
	windowExcl   []int64
	labels       map[int64]OwnerIdentity
	labelCalls   [][]int64
}

func (s *accountHealthRepoStub) AggregateAccountHealthWindows(_ context.Context, ids []int64, bounds []AccountHealthWindowBound, _ time.Time, exclude []int64) (map[int64]*AccountHealthWindowUsage, error) {
	s.windowCalls = append(s.windowCalls, ids)
	s.windowBounds, s.windowExcl = bounds, exclude
	return s.windows, nil
}

type accountHealthSettingsStub struct {
	values map[string]string
	sets   int
}

func (s *accountHealthSettingsStub) Get(context.Context, string) (*Setting, error) { return nil, nil }
func (s *accountHealthSettingsStub) GetValue(_ context.Context, key string) (string, error) {
	if v, ok := s.values[key]; ok {
		return v, nil
	}
	return "", ErrSettingNotFound
}
func (s *accountHealthSettingsStub) Set(_ context.Context, key, value string) error {
	if s.values == nil {
		s.values = map[string]string{}
	}
	s.values[key] = value
	s.sets++
	return nil
}
func (s *accountHealthSettingsStub) GetMultiple(context.Context, []string) (map[string]string, error) {
	return nil, nil
}
func (s *accountHealthSettingsStub) SetMultiple(context.Context, map[string]string) error { return nil }
func (s *accountHealthSettingsStub) GetAll(context.Context) (map[string]string, error) {
	return nil, nil
}
func (s *accountHealthSettingsStub) Delete(context.Context, string) error { return nil }

func newAccountHealthTestService(repo *accountHealthRepoStub, settings *accountHealthSettingsStub) *AccountHealthService {
	var store SettingRepository
	if settings != nil {
		store = settings
	}
	svc := NewAccountHealthService(repo, store)
	svc.location = func() *time.Location { return time.UTC }
	return svc
}

func (s *accountHealthRepoStub) ListAccountOwnerLabels(_ context.Context, ownerIDs []int64) (map[int64]OwnerIdentity, error) {
	s.labelCalls = append(s.labelCalls, ownerIDs)
	return s.labels, nil
}

func (s *accountHealthRepoStub) ListAccountHealthAccounts(_ context.Context, ownerUserID *int64) ([]Account, error) {
	s.ownerFilter = ownerUserID
	return s.accounts, nil
}

func (s *accountHealthRepoStub) AggregateAccountHealthUsage(_ context.Context, ids []int64, start, end time.Time, exclude []int64) (map[int64]*AccountHealthUsage, error) {
	s.usageCalls = append(s.usageCalls, ids)
	s.start, s.end, s.usageExcl = start, end, exclude
	return s.usage, nil
}

func (s *accountHealthRepoStub) AggregateAccountHealthErrors(_ context.Context, ids []int64, _, _ time.Time, exclude []int64) (map[int64]*AccountHealthErrors, error) {
	s.errorCalls = append(s.errorCalls, ids)
	s.errorExcl = exclude
	return s.errs, nil
}

func TestParseAccountHealthRange(t *testing.T) {
	for raw, want := range map[string]string{"": "24h", "1h": "1h", " 24H ": "24h", "7d": "7d", "1d": "1d", " 1D": "1d"} {
		got, err := ParseAccountHealthRange(raw)
		require.NoError(t, err, raw)
		require.Equal(t, want, got, raw)
	}
	// 14d/30d 只出现在用量矩阵中，明细窗口（含百分位）仍最长 7 天。
	for _, raw := range []string{"14d", "30d", "8d", "2h", "-1h", "abc"} {
		_, err := ParseAccountHealthRange(raw)
		require.ErrorIs(t, err, ErrAccountHealthInvalidRange, raw)
	}
}

// 1d 为站点时区的今天 00:00；其余窗口滚动。
func TestAccountHealthWindowStart(t *testing.T) {
	shanghai := time.FixedZone("UTC+8", 8*3600)
	now := time.Date(2026, 3, 10, 1, 30, 0, 0, time.UTC) // 上海 09:30
	start, ok := AccountHealthWindowStart("1d", now, shanghai)
	require.True(t, ok)
	require.Equal(t, time.Date(2026, 3, 9, 16, 0, 0, 0, time.UTC), start)
	// 与结算页“今天”同一日界。
	p, err := ParseReportPeriod(ReportRangeToday, "", "", shanghai, now)
	require.NoError(t, err)
	require.True(t, p.Start.Equal(start))

	start, _ = AccountHealthWindowStart("1d", now, time.UTC)
	require.Equal(t, time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC), start)
	for key, d := range map[string]time.Duration{"1h": time.Hour, "24h": 24 * time.Hour, "7d": 168 * time.Hour, "14d": 336 * time.Hour, "30d": 720 * time.Hour} {
		start, ok := AccountHealthWindowStart(key, now, shanghai)
		require.True(t, ok, key)
		require.Equal(t, now.Add(-d), start, key)
	}
	_, ok = AccountHealthWindowStart("90d", now, shanghai)
	require.False(t, ok)
	require.Equal(t, []string{"1d", "24h", "7d", "14d", "30d"}, AccountHealthWindows)
}

func TestAccountHealthErrorRate(t *testing.T) {
	require.Zero(t, AccountHealthErrorRate(0, 0))
	require.InDelta(t, 0.1, AccountHealthErrorRate(90, 10), 1e-12)
	require.InDelta(t, 1.0, AccountHealthErrorRate(0, 3), 1e-12)
	require.Zero(t, AccountHealthErrorRate(5, 0))
}

func TestAccountHealthService_MergesAggregatesInOneQueryEach(t *testing.T) {
	now := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	future, past := now.Add(time.Minute), now.Add(-time.Minute)
	p50, p95, d50 := 300, 900, 2000
	last := now.Add(-time.Hour)
	status := 429
	repo := &accountHealthRepoStub{
		accounts: []Account{
			{ID: 1, Name: "a", Platform: PlatformAnthropic, Type: AccountTypeOAuth, Status: StatusActive, Schedulable: true, RateLimitResetAt: &future, OverloadUntil: &past, ErrorMessage: "upstream 429"},
			{ID: 2, Name: "idle", Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive},
		},
		usage: map[int64]*AccountHealthUsage{1: {RequestsOK: 90, TokensIn: 10, TokensOut: 20, TokensCache: 30, Cost: 1.5, TTFTP50Ms: &p50, TTFTP95Ms: &p95, DurationP50Ms: &d50, LastSuccessAt: &last}},
		errs:  map[int64]*AccountHealthErrors{1: {Total: 10, ByCategory: AccountHealthErrorCounts{RateLimit: 7, Timeout: 3}, LastErrorAt: &last, LastErrorCategory: AccountHealthErrorRateLimit, LastErrorStatus: &status}},
	}
	svc := newAccountHealthTestService(repo, nil)
	svc.now = func() time.Time { return now }

	report, err := svc.GetAccountHealth(context.Background(), AccountHealthQuery{Range: "1h"})
	require.NoError(t, err)
	require.Equal(t, "1h", report.Range)
	require.Equal(t, now.Add(-time.Hour), report.StartTime)
	require.Equal(t, now, report.EndTime)
	require.Equal(t, [][]int64{{1, 2}}, repo.usageCalls)
	require.Equal(t, [][]int64{{1, 2}}, repo.errorCalls)
	require.Equal(t, now.Add(-time.Hour), repo.start)
	// 未请求矩阵时不做 30 天扫描，也不返回窗口字段。
	require.Nil(t, repo.windowCalls)
	require.Nil(t, report.Windows)
	require.Nil(t, report.Items[0].Windows)
	require.Equal(t, "UTC", report.Timezone)
	require.Equal(t, AccountHealthInternalUsage{}, report.InternalUsage)

	require.Len(t, report.Items, 2)
	a := report.Items[0]
	require.True(t, a.RateLimited)
	require.False(t, a.Overloaded)
	require.False(t, a.TempUnschedulable)
	require.Equal(t, "upstream 429", a.ErrorMessage)
	require.EqualValues(t, 90, a.RequestsOK)
	require.EqualValues(t, 10, a.ErrorsTotal)
	require.InDelta(t, 0.1, a.ErrorRate, 1e-12)
	require.Equal(t, AccountHealthErrorCounts{RateLimit: 7, Timeout: 3}, a.Errors)
	require.Equal(t, &p50, a.TTFTP50Ms)
	require.Equal(t, &p95, a.TTFTP95Ms)
	require.Equal(t, &d50, a.DurationP50Ms)
	require.Equal(t, AccountHealthErrorRateLimit, a.LastErrorCategory)
	require.Equal(t, &status, a.LastErrorStatus)

	idle := report.Items[1]
	require.Zero(t, idle.RequestsOK)
	require.Zero(t, idle.ErrorsTotal)
	require.Zero(t, idle.ErrorRate)
	require.Nil(t, idle.TTFTP50Ms)
	require.Nil(t, idle.LastSuccessAt)
}

func TestAccountHealthService_InvalidRangeSkipsQueries(t *testing.T) {
	repo := &accountHealthRepoStub{}
	_, err := newAccountHealthTestService(repo, nil).GetAccountHealth(context.Background(), AccountHealthQuery{Range: "30d", IncludeWindows: true})
	require.ErrorIs(t, err, ErrAccountHealthInvalidRange)
	require.Nil(t, repo.usageCalls)
	require.Nil(t, repo.windowCalls)
}

func TestAccountHealthService_NoAccountsSkipsAggregates(t *testing.T) {
	repo := &accountHealthRepoStub{}
	report, err := newAccountHealthTestService(repo, nil).GetAccountHealth(context.Background(), AccountHealthQuery{IncludeWindows: true})
	require.NoError(t, err)
	require.Equal(t, "24h", report.Range)
	require.NotNil(t, report.Items)
	require.Empty(t, report.Items)
	require.Len(t, report.Windows, 5)
	require.Nil(t, repo.usageCalls)
	require.Nil(t, repo.errorCalls)
	require.Nil(t, repo.windowCalls)
}

// 所有者请求的筛选一律改写为本人，管理员的筛选原样传递。
func TestAccountHealthService_OwnerFilterForcedToSelf(t *testing.T) {
	repo := &accountHealthRepoStub{}
	other := int64(9)
	ownerCtx := adminaccess.WithPrincipal(context.Background(), &adminaccess.Principal{OwnerUserID: 7, Policy: adminaccess.OwnerPolicy()})
	svc := newAccountHealthTestService(repo, nil)
	_, err := svc.GetAccountHealth(ownerCtx, AccountHealthQuery{Range: "24h", OwnerUserID: &other})
	require.NoError(t, err)
	require.NotNil(t, repo.ownerFilter)
	require.EqualValues(t, 7, *repo.ownerFilter)

	_, err = svc.GetAccountHealth(context.Background(), AccountHealthQuery{Range: "24h", OwnerUserID: &other})
	require.NoError(t, err)
	require.EqualValues(t, 9, *repo.ownerFilter)

	_, err = svc.GetAccountHealth(context.Background(), AccountHealthQuery{Range: "24h"})
	require.NoError(t, err)
	require.Nil(t, repo.ownerFilter)
}

// 每账户的官方价、账户成本与应付（精确账本）；用户计费金额、账户成本与所有者身份只给管理员。
func TestAccountHealthService_SettlementFieldsAndOwnerLabels(t *testing.T) {
	ownerID := int64(7)
	repo := &accountHealthRepoStub{
		accounts: []Account{
			{ID: 1, Name: "owned", Status: StatusActive, OwnerUserID: &ownerID},
			{ID: 2, Name: "admin-own", Status: StatusActive},
		},
		usage: map[int64]*AccountHealthUsage{
			1: {RequestsOK: 3, Cost: 1.6, OfficialCost: 2, AccountCost: 1, Earnings: 0.75, PendingRequests: 1},
			2: {RequestsOK: 1, Cost: 0.5, OfficialCost: 0.5, AccountCost: 0.5, Earnings: 0.5},
		},
		labels: map[int64]OwnerIdentity{7: {UserID: 7, Email: "owner@example.com", Username: "o"}},
	}
	svc := newAccountHealthTestService(repo, nil)

	report, err := svc.GetAccountHealth(context.Background(), AccountHealthQuery{Range: "24h"})
	require.NoError(t, err)
	owned, unowned := report.Items[0], report.Items[1]
	require.NotNil(t, owned.Cost)
	require.InDelta(t, 1.6, *owned.Cost, 1e-12)
	require.InDelta(t, 2, owned.OfficialCost, 1e-12)
	require.NotNil(t, owned.AccountCost)
	require.InDelta(t, 0.75, owned.Earnings, 1e-12)
	require.EqualValues(t, 1, owned.PendingRequests)
	require.Equal(t, &ownerID, owned.OwnerUserID)
	require.Equal(t, "owner@example.com", owned.OwnerEmail)
	require.Equal(t, "o", owned.OwnerUsername)
	require.Zero(t, unowned.Earnings, "accounts without an owner have nothing payable")
	require.Nil(t, unowned.OwnerUserID)
	require.Equal(t, [][]int64{{7}}, repo.labelCalls)

	ownerCtx := adminaccess.WithPrincipal(context.Background(), &adminaccess.Principal{OwnerUserID: 7, Policy: adminaccess.OwnerPolicy()})
	repo.accounts = repo.accounts[:1]
	repo.labelCalls = nil
	report, err = svc.GetAccountHealth(ownerCtx, AccountHealthQuery{Range: "24h"})
	require.NoError(t, err)
	item := report.Items[0]
	require.Nil(t, item.Cost, "owners never see what users were billed")
	require.Nil(t, item.AccountCost)
	require.Empty(t, item.OwnerEmail)
	require.InDelta(t, 2, item.OfficialCost, 1e-12)
	require.InDelta(t, 0.75, item.Earnings, 1e-12)
	require.Nil(t, repo.labelCalls, "owner requests never load owner identities")
	raw, err := json.Marshal(item)
	require.NoError(t, err)
	for _, forbidden := range []string{`"cost"`, `"account_cost"`, `"owner_email"`, `"owner_username"`} {
		require.NotContains(t, string(raw), forbidden)
	}
}

// 矩阵：一次窗口聚合覆盖全部账户；窗口顺序与起点固定；无所有者账户没有应付；用户计费与账户成本只给管理员。
func TestAccountHealthService_WindowsMatrixShape(t *testing.T) {
	now := time.Date(2026, 3, 10, 1, 30, 0, 0, time.UTC)
	shanghai := time.FixedZone("Asia/Shanghai", 8*3600)
	ownerID := int64(7)
	repo := &accountHealthRepoStub{
		accounts: []Account{
			{ID: 1, Name: "owned", Status: StatusActive, OwnerUserID: &ownerID},
			{ID: 2, Name: "site", Status: StatusActive},
			{ID: 3, Name: "idle", Status: StatusActive, OwnerUserID: &ownerID},
		},
		windows: map[int64]*AccountHealthWindowUsage{
			1: {
				Kept: map[string]AccountHealthWindowSums{
					"1d":  {Requests: 10, TokensIn: 100, TokensOut: 20, TokensCache: 300, Cost: 1, OfficialCost: 2, AccountCost: 1.5, Earnings: 0.9},
					"30d": {Requests: 400, OfficialCost: 80, Earnings: 30, Cost: 40, AccountCost: 60},
				},
				Excluded: map[string]AccountHealthWindowSums{},
			},
			2: {Kept: map[string]AccountHealthWindowSums{"1d": {Requests: 5, OfficialCost: 1, Earnings: 0.4, Cost: 0.5}}},
		},
	}
	svc := newAccountHealthTestService(repo, nil)
	svc.now = func() time.Time { return now }
	svc.location = func() *time.Location { return shanghai }

	report, err := svc.GetAccountHealth(context.Background(), AccountHealthQuery{Range: "1d", IncludeWindows: true})
	require.NoError(t, err)
	require.Equal(t, [][]int64{{1, 2, 3}}, repo.windowCalls, "one aggregation for every account and window")
	require.Equal(t, "Asia/Shanghai", report.Timezone)
	require.Equal(t, "1d", report.Range)
	todayStart := time.Date(2026, 3, 9, 16, 0, 0, 0, time.UTC)
	require.Equal(t, todayStart, report.StartTime, "detail window 1d starts at site-timezone midnight")
	require.Equal(t, todayStart, repo.start)

	keys := []string{}
	for _, w := range report.Windows {
		keys = append(keys, w.Key)
		require.Equal(t, now, w.EndTime)
	}
	require.Equal(t, AccountHealthWindows, keys)
	require.Equal(t, todayStart, report.Windows[0].StartTime)
	require.Equal(t, now.Add(-30*24*time.Hour), report.Windows[4].StartTime)
	require.Len(t, repo.windowBounds, 5)
	require.Equal(t, todayStart, repo.windowBounds[0].Start)
	require.Nil(t, report.Excluded, "nothing excluded, nothing to reconcile")

	owned := report.Items[0].Windows
	require.Len(t, owned, 5)
	require.EqualValues(t, 10, owned["1d"].Requests)
	require.EqualValues(t, 300, owned["1d"].TokensCache)
	require.InDelta(t, 0.9, owned["1d"].Earnings, 1e-12)
	require.InDelta(t, 1, *owned["1d"].Cost, 1e-12)
	require.InDelta(t, 1.5, *owned["1d"].AccountCost, 1e-12)
	require.InDelta(t, 30, owned["30d"].Earnings, 1e-12)
	require.Zero(t, owned["7d"].Requests, "windows without rows are zero, not missing")
	require.NotNil(t, owned["7d"].Cost)

	site := report.Items[1].Windows
	require.EqualValues(t, 5, site["1d"].Requests)
	require.Zero(t, site["1d"].Earnings, "accounts without an owner have nothing payable")

	idle := report.Items[2].Windows
	require.Len(t, idle, 5)
	require.Zero(t, idle["30d"].Requests)

	// 所有者：同样的矩阵，金额只剩官方价与应付。
	ownerCtx := adminaccess.WithPrincipal(context.Background(), &adminaccess.Principal{OwnerUserID: 7, Policy: adminaccess.OwnerPolicy()})
	repo.accounts = repo.accounts[:1]
	report, err = svc.GetAccountHealth(ownerCtx, AccountHealthQuery{Range: "24h", IncludeWindows: true})
	require.NoError(t, err)
	w := report.Items[0].Windows["1d"]
	require.Nil(t, w.Cost)
	require.Nil(t, w.AccountCost)
	require.InDelta(t, 0.9, w.Earnings, 1e-12)
	raw, err := json.Marshal(report)
	require.NoError(t, err)
	for _, forbidden := range []string{`"cost"`, `"account_cost"`, `"owner_email"`, `"owner_username"`} {
		require.NotContains(t, string(raw), forbidden)
	}
}

// 排除内部用量：名单来自设置，开关打开时用量、错误与矩阵同一口径过滤，并给出被排除部分的合计以便与结算对账。
func TestAccountHealthService_ExcludeInternalUsage(t *testing.T) {
	ownerID := int64(7)
	repo := &accountHealthRepoStub{
		accounts: []Account{{ID: 1, Name: "owned", Status: StatusActive, OwnerUserID: &ownerID}, {ID: 2, Name: "site", Status: StatusActive}},
		windows: map[int64]*AccountHealthWindowUsage{
			1: {
				Kept:     map[string]AccountHealthWindowSums{"1d": {Requests: 10, OfficialCost: 2, Earnings: 0.9, Cost: 1}},
				Excluded: map[string]AccountHealthWindowSums{"1d": {Requests: 90, OfficialCost: 18, Earnings: 6, Cost: 9, TokensIn: 1000}},
			},
			2: {
				Kept:     map[string]AccountHealthWindowSums{"1d": {Requests: 1}},
				Excluded: map[string]AccountHealthWindowSums{"1d": {Requests: 4, Earnings: 3, OfficialCost: 1}},
			},
		},
	}
	settings := &accountHealthSettingsStub{values: map[string]string{SettingKeyAccountHealthInternalUserIDs: "[987654321, 987654322]"}}
	svc := newAccountHealthTestService(repo, settings)

	// 开关关闭：名单存在（可用）但不排除，展示值 = 保留 + 内部。
	report, err := svc.GetAccountHealth(context.Background(), AccountHealthQuery{IncludeWindows: true})
	require.NoError(t, err)
	require.Equal(t, AccountHealthInternalUsage{Available: true, Excluded: false}, report.InternalUsage)
	require.Empty(t, repo.usageExcl)
	require.Empty(t, repo.errorExcl)
	require.Empty(t, repo.windowExcl)
	require.EqualValues(t, 100, report.Items[0].Windows["1d"].Requests)
	require.InDelta(t, 6.9, report.Items[0].Windows["1d"].Earnings, 1e-12)
	require.Nil(t, report.Excluded)

	// 开关打开：三个聚合都收到同一名单；展示值只含保留部分，被排除部分在 Excluded 合计。
	report, err = svc.GetAccountHealth(context.Background(), AccountHealthQuery{IncludeWindows: true, ExcludeInternal: true})
	require.NoError(t, err)
	require.Equal(t, AccountHealthInternalUsage{Available: true, Excluded: true}, report.InternalUsage)
	require.Equal(t, []int64{987654321, 987654322}, repo.usageExcl)
	require.Equal(t, []int64{987654321, 987654322}, repo.errorExcl)
	require.Equal(t, []int64{987654321, 987654322}, repo.windowExcl)
	today := report.Items[0].Windows["1d"]
	require.EqualValues(t, 10, today.Requests)
	require.InDelta(t, 0.9, today.Earnings, 1e-12)
	ex := report.Excluded["1d"]
	require.NotNil(t, ex)
	require.EqualValues(t, 94, ex.Requests)
	require.InDelta(t, 19, ex.OfficialCost, 1e-12)
	// 无所有者账户的内部用量没有应付，Excluded 应付只计有所有者的账户，保证 展示 + 排除 = 结算。
	require.InDelta(t, 6, ex.Earnings, 1e-12)
	require.InDelta(t, 9, *ex.Cost, 1e-12)
	require.Len(t, report.Excluded, 5)

	// 所有者的报表同样排除（见 TestAccountHealthService_OwnerAlwaysExcludesInternalUsage），且不出现名单或任何用户身份。
	ownerCtx := adminaccess.WithPrincipal(context.Background(), &adminaccess.Principal{OwnerUserID: 7, Policy: adminaccess.OwnerPolicy()})
	repo.accounts = repo.accounts[:1]
	report, err = svc.GetAccountHealth(ownerCtx, AccountHealthQuery{IncludeWindows: true, ExcludeInternal: true})
	require.NoError(t, err)
	require.Equal(t, []int64{987654321, 987654322}, repo.windowExcl)
	require.Nil(t, report.Excluded["1d"].Cost)
	raw, err := json.Marshal(report)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "98765432")
	require.NotContains(t, string(raw), `"user_ids"`)

	// 名单为空：开关不可用，请求排除也不生效。
	settings.values[SettingKeyAccountHealthInternalUserIDs] = "[]"
	report, err = svc.GetAccountHealth(context.Background(), AccountHealthQuery{IncludeWindows: true, ExcludeInternal: true})
	require.NoError(t, err)
	require.Equal(t, AccountHealthInternalUsage{}, report.InternalUsage)
	require.Empty(t, repo.windowExcl)
	require.Nil(t, report.Excluded)
}

// 所有者无法计入内部用量：无论是否传 ExcludeInternal，三个聚合都收到名单，展示值只含保留部分；
// 报表不含名单、不提供开关（Available=false），名单接口对所有者拒绝。管理员不传则不排除。
func TestAccountHealthService_OwnerAlwaysExcludesInternalUsage(t *testing.T) {
	ownerID := int64(7)
	internal := []int64{987654321, 987654322}
	repo := &accountHealthRepoStub{
		accounts: []Account{{ID: 1, Name: "owned", Status: StatusActive, OwnerUserID: &ownerID}},
		usage:    map[int64]*AccountHealthUsage{1: {RequestsOK: 10, OfficialCost: 2}},
		windows: map[int64]*AccountHealthWindowUsage{
			1: {
				Kept:     map[string]AccountHealthWindowSums{"7d": {Requests: 10, OfficialCost: 2, Earnings: 0.9}},
				Excluded: map[string]AccountHealthWindowSums{"7d": {Requests: 90, OfficialCost: 18, Earnings: 6}},
			},
		},
		labels: map[int64]OwnerIdentity{987654321: {UserID: 987654321, Email: "ops@example.com"}},
	}
	settings := &accountHealthSettingsStub{values: map[string]string{SettingKeyAccountHealthInternalUserIDs: "[987654321, 987654322]"}}
	svc := newAccountHealthTestService(repo, settings)
	ownerCtx := adminaccess.WithPrincipal(context.Background(), &adminaccess.Principal{OwnerUserID: ownerID, Policy: adminaccess.OwnerPolicy()})

	for _, asked := range []bool{false, true} {
		repo.usageExcl, repo.errorExcl, repo.windowExcl = nil, nil, nil
		report, err := svc.GetAccountHealth(ownerCtx, AccountHealthQuery{IncludeWindows: true, ExcludeInternal: asked})
		require.NoError(t, err, "exclude_internal=%v", asked)
		require.Equal(t, internal, repo.usageExcl, "exclude_internal=%v", asked)
		require.Equal(t, internal, repo.errorExcl, "exclude_internal=%v", asked)
		require.Equal(t, internal, repo.windowExcl, "exclude_internal=%v", asked)
		require.Equal(t, AccountHealthInternalUsage{Available: false, Excluded: true}, report.InternalUsage, "owners get no switch")
		w := report.Items[0].Windows["7d"]
		require.EqualValues(t, 10, w.Requests, "internal requests never reach an owner's figures")
		require.InDelta(t, 2, w.OfficialCost, 1e-12)
		raw, err := json.Marshal(report)
		require.NoError(t, err)
		require.NotContains(t, string(raw), "98765432")
		require.NotContains(t, string(raw), "ops@example.com")
		require.NotContains(t, string(raw), `"user_ids"`)
	}

	_, err := svc.GetInternalUsers(ownerCtx)
	require.ErrorIs(t, err, ErrAccountHealthInternalUsersForbidden)
	require.Empty(t, repo.labelCalls, "owner requests never look up the internal users")

	// 管理员：不传则包含全部用量，开关可用。
	report, err := svc.GetAccountHealth(context.Background(), AccountHealthQuery{IncludeWindows: true})
	require.NoError(t, err)
	require.Empty(t, repo.windowExcl)
	require.Equal(t, AccountHealthInternalUsage{Available: true, Excluded: false}, report.InternalUsage)
	require.EqualValues(t, 100, report.Items[0].Windows["7d"].Requests)
}

func TestParseAccountHealthInternalUserIDs(t *testing.T) {
	for raw, want := range map[string][]int64{"": {}, "  ": {}, "[3,1,3]": {1, 3}, "5, 2\n2": {2, 5}, "[]": {}} {
		got, err := ParseAccountHealthInternalUserIDs(raw)
		require.NoError(t, err, raw)
		require.Equal(t, want, got, raw)
	}
	for _, raw := range []string{"[0]", "[-1]", "a,b", "[1.5]", "{}"} {
		_, err := ParseAccountHealthInternalUserIDs(raw)
		require.Error(t, err, raw)
	}
}

// 名单只由管理员读写：所有者上下文读写一律拒绝且不触碰存储；写入时校验用户存在。
func TestAccountHealthService_InternalUsersAdminOnly(t *testing.T) {
	repo := &accountHealthRepoStub{labels: map[int64]OwnerIdentity{42: {UserID: 42, Email: "ops@example.com", Username: "ops"}}}
	settings := &accountHealthSettingsStub{}
	svc := newAccountHealthTestService(repo, settings)

	got, err := svc.GetInternalUsers(context.Background())
	require.NoError(t, err)
	require.Equal(t, []int64{}, got.UserIDs)
	require.Equal(t, MaxAccountHealthInternalUsers, got.Max)

	got, err = svc.SetInternalUsers(context.Background(), []int64{42, 42})
	require.NoError(t, err)
	require.Equal(t, []int64{42}, got.UserIDs)
	require.Equal(t, []AccountHealthUserLabel{{ID: 42, Email: "ops@example.com", Username: "ops"}}, got.Users)
	require.Equal(t, "[42]", settings.values[SettingKeyAccountHealthInternalUserIDs])

	_, err = svc.SetInternalUsers(context.Background(), []int64{42, 99})
	require.ErrorIs(t, err, ErrAccountHealthInternalUsersUnknown)
	_, err = svc.SetInternalUsers(context.Background(), []int64{0})
	require.ErrorIs(t, err, ErrAccountHealthInternalUsersInvalid)
	too := make([]int64, MaxAccountHealthInternalUsers+1)
	for i := range too {
		too[i] = int64(i + 1)
	}
	_, err = svc.SetInternalUsers(context.Background(), too)
	require.ErrorIs(t, err, ErrAccountHealthInternalUsersTooMany)
	require.Equal(t, 1, settings.sets)

	ownerCtx := adminaccess.WithPrincipal(context.Background(), &adminaccess.Principal{OwnerUserID: 7, Policy: adminaccess.OwnerPolicy()})
	_, err = svc.GetInternalUsers(ownerCtx)
	require.ErrorIs(t, err, ErrAccountHealthInternalUsersForbidden)
	_, err = svc.SetInternalUsers(ownerCtx, []int64{})
	require.ErrorIs(t, err, ErrAccountHealthInternalUsersForbidden)
	require.Equal(t, 1, settings.sets)
	require.Equal(t, "[42]", settings.values[SettingKeyAccountHealthInternalUserIDs])

	// 清空。
	got, err = svc.SetInternalUsers(context.Background(), []int64{})
	require.NoError(t, err)
	require.Empty(t, got.UserIDs)
	require.Equal(t, "[]", settings.values[SettingKeyAccountHealthInternalUserIDs])
}
