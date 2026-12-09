package service

import (
	"context"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// 账号健康的明细窗口（错误分类、百分位、最近成功/错误）：只开放固定档位，最长 7 天，
// 避免在长区间上为每个账户计算百分位。
// 1d 为站点时区的今天（00:00 至今），与结算页“今天”同一日界；其余为滚动窗口。
var accountHealthRanges = map[string]time.Duration{
	"1h":  time.Hour,
	"24h": 24 * time.Hour,
	"7d":  7 * 24 * time.Hour,
}

const (
	AccountHealthDefaultRange = "24h"
	// AccountHealthRangeToday 站点时区今天 00:00 至今。
	AccountHealthRangeToday = "1d"
)

// AccountHealthWindows 用量矩阵的窗口（按顺序）：今天 + 滚动 24h/7d/14d/30d，
// 由一次条件聚合扫描得出，不按窗口或账户分别查询。
var AccountHealthWindows = []string{AccountHealthRangeToday, "24h", "7d", "14d", "30d"}

var accountHealthWindowDurations = map[string]time.Duration{
	"24h": 24 * time.Hour,
	"7d":  7 * 24 * time.Hour,
	"14d": 14 * 24 * time.Hour,
	"30d": 30 * 24 * time.Hour,
}

// 账号错误分类；SQL 中的映射见 repository.accountHealthErrorCategorySQL。
const (
	AccountHealthErrorRateLimit   = "rate_limit"
	AccountHealthErrorOverloaded  = "overloaded"
	AccountHealthErrorAuth        = "auth"
	AccountHealthErrorUpstream5xx = "upstream_5xx"
	AccountHealthErrorTimeout     = "timeout"
	AccountHealthErrorOther       = "other"
)

var ErrAccountHealthInvalidRange = infraerrors.BadRequest("ACCOUNT_HEALTH_INVALID_RANGE", "range must be one of 1h, 1d, 24h, 7d")

// AccountHealthErrorCounts 按分类统计的账号错误数。
type AccountHealthErrorCounts struct {
	RateLimit   int64 `json:"rate_limit"`
	Overloaded  int64 `json:"overloaded"`
	Auth        int64 `json:"auth"`
	Upstream5xx int64 `json:"upstream_5xx"`
	Timeout     int64 `json:"timeout"`
	Other       int64 `json:"other"`
}

// AccountHealthUsage 来自 usage_logs 的成功请求聚合（单账户）。
type AccountHealthUsage struct {
	RequestsOK  int64
	TokensIn    int64
	TokensOut   int64
	TokensCache int64
	Cost        float64
	// OfficialCost 官方价（total_cost）；AccountCost 账户成本；Earnings 按精确账本的应付（未区分账户是否有所有者）；
	// PendingRequests 账本尚未拆分的请求数。
	OfficialCost    float64
	AccountCost     float64
	Earnings        float64
	PendingRequests int64
	TTFTP50Ms       *int
	TTFTP95Ms       *int
	DurationP50Ms   *int
	LastSuccessAt   *time.Time
}

// AccountHealthErrors 来自 ops_error_logs 的账号侧错误聚合（单账户）。
type AccountHealthErrors struct {
	Total             int64
	ByCategory        AccountHealthErrorCounts
	LastErrorAt       *time.Time
	LastErrorCategory string
	LastErrorStatus   *int
}

// AccountHealthWindowSums 单账户单窗口的用量合计（仓储层原始值，金额未按角色裁剪）。
type AccountHealthWindowSums struct {
	Requests     int64
	TokensIn     int64
	TokensOut    int64
	TokensCache  int64
	Cost         float64
	OfficialCost float64
	AccountCost  float64
	Earnings     float64
}

func (s *AccountHealthWindowSums) add(o AccountHealthWindowSums) {
	s.Requests += o.Requests
	s.TokensIn += o.TokensIn
	s.TokensOut += o.TokensOut
	s.TokensCache += o.TokensCache
	s.Cost += o.Cost
	s.OfficialCost += o.OfficialCost
	s.AccountCost += o.AccountCost
	s.Earnings += o.Earnings
}

// AccountHealthWindowUsage 单账户各窗口的用量，按请求用户是否在排除名单中分为两部分；
// 未传排除名单时 Excluded 全为零。
type AccountHealthWindowUsage struct {
	Kept     map[string]AccountHealthWindowSums
	Excluded map[string]AccountHealthWindowSums
}

// AccountHealthWindowBound 矩阵窗口的起点（终点为报表 EndTime）。
type AccountHealthWindowBound struct {
	Key   string
	Start time.Time
}

// AccountHealthRepository 账号健康所需的只读查询。
// ListAccountHealthAccounts 必须在所有者请求中只返回本人账户；ownerUserID 仅供管理员筛选。
// excludeUserIDs 为空表示不排除；排除只作为过滤条件，请求用户身份不出现在任何返回值中。
type AccountHealthRepository interface {
	ListAccountHealthAccounts(ctx context.Context, ownerUserID *int64) ([]Account, error)
	AggregateAccountHealthUsage(ctx context.Context, accountIDs []int64, start, end time.Time, excludeUserIDs []int64) (map[int64]*AccountHealthUsage, error)
	AggregateAccountHealthErrors(ctx context.Context, accountIDs []int64, start, end time.Time, excludeUserIDs []int64) (map[int64]*AccountHealthErrors, error)
	// AggregateAccountHealthWindows 一次扫描 [最早窗口起点, end) 的条件聚合，得出每个账户每个窗口的用量。
	AggregateAccountHealthWindows(ctx context.Context, accountIDs []int64, windows []AccountHealthWindowBound, end time.Time, excludeUserIDs []int64) (map[int64]*AccountHealthWindowUsage, error)
	// ListAccountOwnerLabels 用户的邮箱与用户名（仅管理员请求使用）。
	ListAccountOwnerLabels(ctx context.Context, ownerIDs []int64) (map[int64]OwnerIdentity, error)
}

// AccountHealthWindow 单账户（或合计）在一个窗口内的用量。Cost/AccountCost 只给管理员。
type AccountHealthWindow struct {
	Requests     int64   `json:"requests"`
	TokensIn     int64   `json:"tokens_in"`
	TokensOut    int64   `json:"tokens_out"`
	TokensCache  int64   `json:"tokens_cache"`
	OfficialCost float64 `json:"official_cost"`
	// Earnings 应付所有者（精确账本；账户无所有者时为 0）；与窗口内展示的用量同一过滤口径。
	Earnings    float64  `json:"earnings"`
	Cost        *float64 `json:"cost,omitempty"`
	AccountCost *float64 `json:"account_cost,omitempty"`
}

// AccountHealthItem 单个账户的健康概况。只含账户自身状态与聚合指标，
// 不含用户、API Key、IP 或请求内容。
type AccountHealthItem struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Platform    string `json:"platform"`
	Type        string `json:"type"`
	Status      string `json:"status"`
	Schedulable bool   `json:"schedulable"`

	RateLimitResetAt       *time.Time `json:"rate_limit_reset_at"`
	OverloadUntil          *time.Time `json:"overload_until"`
	TempUnschedulableUntil *time.Time `json:"temp_unschedulable_until"`
	RateLimited            bool       `json:"rate_limited"`
	Overloaded             bool       `json:"overloaded"`
	TempUnschedulable      bool       `json:"temp_unschedulable"`
	// ErrorMessage 为账户上记录的上游错误文本，不含用户数据。
	ErrorMessage string `json:"error_message"`

	RequestsOK  int64                    `json:"requests_ok"`
	ErrorsTotal int64                    `json:"errors_total"`
	Errors      AccountHealthErrorCounts `json:"errors"`
	ErrorRate   float64                  `json:"error_rate"`

	TTFTP50Ms     *int `json:"ttft_p50_ms"`
	TTFTP95Ms     *int `json:"ttft_p95_ms"`
	DurationP50Ms *int `json:"duration_p50_ms"`

	TokensIn    int64 `json:"tokens_in"`
	TokensOut   int64 `json:"tokens_out"`
	TokensCache int64 `json:"tokens_cache"`
	// Cost 用户计费（actual_cost 之和），只给管理员；所有者响应中不出现。
	Cost *float64 `json:"cost,omitempty"`
	// OfficialCost 官方价；Earnings 应付所有者（精确账本，账户无所有者时为 0）；PendingRequests 尚未拆分的请求数。
	OfficialCost    float64 `json:"official_cost"`
	Earnings        float64 `json:"earnings"`
	PendingRequests int64   `json:"pending_requests"`
	// AccountCost 账户成本（官方价 × 账户倍率），只给管理员。
	AccountCost *float64 `json:"account_cost,omitempty"`
	// OwnerUserID 账户所有者；OwnerEmail/OwnerUsername 只给管理员。
	OwnerUserID   *int64 `json:"owner_user_id"`
	OwnerEmail    string `json:"owner_email,omitempty"`
	OwnerUsername string `json:"owner_username,omitempty"`

	LastSuccessAt     *time.Time `json:"last_success_at"`
	LastErrorAt       *time.Time `json:"last_error_at"`
	LastErrorCategory string     `json:"last_error_category"`
	LastErrorStatus   *int       `json:"last_error_status"`

	// Windows 用量矩阵（windows=true 时返回），键见 AccountHealthWindows。
	Windows map[string]*AccountHealthWindow `json:"windows,omitempty"`
}

// AccountHealthWindowSpan 矩阵窗口的时间范围。
type AccountHealthWindowSpan struct {
	Key       string    `json:"key"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
}

// AccountHealthInternalUsage 内部用量排除状态。名单本身从不出现在报表中。
type AccountHealthInternalUsage struct {
	// Available 排除开关可用：管理员请求且已配置内部用户名单。
	// 所有者请求恒为 false——所有者的报表总是排除内部用量，没有开关可用。
	Available bool `json:"available"`
	// Excluded 本次报表是否已排除内部用量（用量、金额、错误同一口径）。
	Excluded bool `json:"excluded"`
}

type AccountHealthReport struct {
	Range     string              `json:"range"`
	StartTime time.Time           `json:"start_time"`
	EndTime   time.Time           `json:"end_time"`
	Items     []AccountHealthItem `json:"items"`

	// Timezone 日界（1d）所用的站点时区。
	Timezone      string                     `json:"timezone"`
	InternalUsage AccountHealthInternalUsage `json:"internal_usage"`
	// Windows 矩阵窗口（windows=true 时返回）。
	Windows []AccountHealthWindowSpan `json:"windows,omitempty"`
	// Excluded 已排除的内部用量在所列账户上的合计（仅在排除生效且请求矩阵时返回），
	// 展示值 + Excluded = 结算口径（全部用量）。
	Excluded map[string]*AccountHealthWindow `json:"excluded,omitempty"`
}

// AccountHealthQuery 账号健康查询参数。
type AccountHealthQuery struct {
	Range string
	// OwnerUserID 管理员按所有者筛选；所有者请求一律改写为本人。
	OwnerUserID *int64
	// ExcludeInternal 排除内部用户（名单见 SettingKeyAccountHealthInternalUserIDs）的用量与错误。
	// 只对管理员生效；所有者请求一律排除，忽略此值。
	ExcludeInternal bool
	// IncludeWindows 返回今天/24h/7d/14d/30d 用量矩阵。
	IncludeWindows bool
}

// AccountHealthSettingStore 读写内部用户名单所需的设置存取。
type AccountHealthSettingStore interface {
	GetValue(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string) error
}

type AccountHealthService struct {
	repo     AccountHealthRepository
	settings AccountHealthSettingStore
	now      func() time.Time
	location func() *time.Location
}

func NewAccountHealthService(repo AccountHealthRepository, settings SettingRepository) *AccountHealthService {
	s := &AccountHealthService{repo: repo, now: time.Now, location: ReportLocation}
	if settings != nil {
		s.settings = settings
	}
	return s
}

// ParseAccountHealthRange 校验明细窗口；空值取默认 24h。
func ParseAccountHealthRange(raw string) (string, error) {
	key := strings.ToLower(strings.TrimSpace(raw))
	if key == "" {
		key = AccountHealthDefaultRange
	}
	if key == AccountHealthRangeToday {
		return key, nil
	}
	if _, ok := accountHealthRanges[key]; !ok {
		return "", ErrAccountHealthInvalidRange
	}
	return key, nil
}

// AccountHealthWindowStart 窗口起点：1d 为 loc 时区内 now 当天 00:00，其余为 now 减去窗口长度。
func AccountHealthWindowStart(key string, now time.Time, loc *time.Location) (time.Time, bool) {
	if key == AccountHealthRangeToday {
		if loc == nil {
			loc = time.UTC
		}
		local := now.In(loc)
		return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc).UTC(), true
	}
	if d, ok := accountHealthRanges[key]; ok {
		return now.Add(-d), true
	}
	if d, ok := accountHealthWindowDurations[key]; ok {
		return now.Add(-d), true
	}
	return time.Time{}, false
}

// AccountHealthErrorRate = 错误数 / (成功数 + 错误数)；无流量时为 0。
func AccountHealthErrorRate(ok, errs int64) float64 {
	if ok+errs <= 0 {
		return 0
	}
	return float64(errs) / float64(ok+errs)
}

// GetAccountHealth 汇总账户的健康指标：明细窗口的成功与错误各一次分组聚合，矩阵窗口一次条件聚合，
// 均不按账户或窗口逐个查询。所有者请求一律限定为本人账户，忽略传入的 OwnerUserID；
// 也一律排除内部用量，忽略传入的 ExcludeInternal。
func (s *AccountHealthService) GetAccountHealth(ctx context.Context, q AccountHealthQuery) (*AccountHealthReport, error) {
	key, err := ParseAccountHealthRange(q.Range)
	if err != nil {
		return nil, err
	}
	ownerUserID := q.OwnerUserID
	ownerRequest := adminaccess.OwnerUserID(ctx) > 0
	if id := adminaccess.OwnerUserID(ctx); id > 0 {
		ownerUserID = &id
	}
	loc := s.location()
	end := s.now().UTC()
	start, _ := AccountHealthWindowStart(key, end, loc)

	internalIDs, err := s.internalUserIDs(ctx)
	if err != nil {
		return nil, err
	}
	// 所有者看到的用量从不含站点内部用户的请求，无论客户端传什么；排除开关只给管理员。
	excludeInternal := q.ExcludeInternal || ownerRequest
	var exclude []int64
	if excludeInternal && len(internalIDs) > 0 {
		exclude = internalIDs
	}

	report := &AccountHealthReport{
		Range: key, StartTime: start, EndTime: end, Items: []AccountHealthItem{},
		Timezone: loc.String(),
		InternalUsage: AccountHealthInternalUsage{
			Available: len(internalIDs) > 0 && !ownerRequest,
			Excluded:  len(exclude) > 0,
		},
	}
	var bounds []AccountHealthWindowBound
	if q.IncludeWindows {
		bounds = make([]AccountHealthWindowBound, 0, len(AccountHealthWindows))
		for _, w := range AccountHealthWindows {
			ws, _ := AccountHealthWindowStart(w, end, loc)
			bounds = append(bounds, AccountHealthWindowBound{Key: w, Start: ws})
			report.Windows = append(report.Windows, AccountHealthWindowSpan{Key: w, StartTime: ws, EndTime: end})
		}
	}

	accounts, err := s.repo.ListAccountHealthAccounts(ctx, ownerUserID)
	if err != nil {
		return nil, err
	}
	if len(accounts) == 0 {
		return report, nil
	}
	report.Items = make([]AccountHealthItem, 0, len(accounts))
	ids := make([]int64, 0, len(accounts))
	for i := range accounts {
		ids = append(ids, accounts[i].ID)
	}
	usage, err := s.repo.AggregateAccountHealthUsage(ctx, ids, start, end, exclude)
	if err != nil {
		return nil, err
	}
	errs, err := s.repo.AggregateAccountHealthErrors(ctx, ids, start, end, exclude)
	if err != nil {
		return nil, err
	}
	var windows map[int64]*AccountHealthWindowUsage
	if q.IncludeWindows {
		if windows, err = s.repo.AggregateAccountHealthWindows(ctx, ids, bounds, end, exclude); err != nil {
			return nil, err
		}
		if len(exclude) > 0 {
			report.Excluded = make(map[string]*AccountHealthWindow, len(bounds))
			for _, b := range bounds {
				report.Excluded[b.Key] = newAccountHealthWindow(AccountHealthWindowSums{}, false, ownerRequest)
			}
		}
	}
	labels := map[int64]OwnerIdentity{}
	if !ownerRequest {
		seen := map[int64]struct{}{}
		ownerIDs := []int64{}
		for i := range accounts {
			if id := accounts[i].OwnerUserID; id != nil {
				if _, ok := seen[*id]; !ok {
					seen[*id] = struct{}{}
					ownerIDs = append(ownerIDs, *id)
				}
			}
		}
		if len(ownerIDs) > 0 {
			if labels, err = s.repo.ListAccountOwnerLabels(ctx, ownerIDs); err != nil {
				return nil, err
			}
		}
	}

	for i := range accounts {
		a := &accounts[i]
		owned := a.OwnerUserID != nil
		item := AccountHealthItem{
			ID:                     a.ID,
			Name:                   a.Name,
			Platform:               a.Platform,
			Type:                   a.Type,
			Status:                 a.Status,
			Schedulable:            a.Schedulable,
			RateLimitResetAt:       a.RateLimitResetAt,
			OverloadUntil:          a.OverloadUntil,
			TempUnschedulableUntil: a.TempUnschedulableUntil,
			RateLimited:            a.RateLimitResetAt != nil && a.RateLimitResetAt.After(end),
			Overloaded:             a.OverloadUntil != nil && a.OverloadUntil.After(end),
			TempUnschedulable:      a.TempUnschedulableUntil != nil && a.TempUnschedulableUntil.After(end),
			ErrorMessage:           a.ErrorMessage,
			OwnerUserID:            a.OwnerUserID,
		}
		if !ownerRequest {
			zero, zeroAccount := 0.0, 0.0
			item.Cost, item.AccountCost = &zero, &zeroAccount
			if owned {
				l := labels[*a.OwnerUserID]
				item.OwnerEmail, item.OwnerUsername = l.Email, l.Username
			}
		}
		if u := usage[a.ID]; u != nil {
			item.RequestsOK = u.RequestsOK
			item.TokensIn, item.TokensOut, item.TokensCache = u.TokensIn, u.TokensOut, u.TokensCache
			item.OfficialCost = u.OfficialCost
			item.PendingRequests = u.PendingRequests
			if owned {
				item.Earnings = u.Earnings
			}
			if !ownerRequest {
				cost, accountCost := u.Cost, u.AccountCost
				item.Cost, item.AccountCost = &cost, &accountCost
			}
			item.TTFTP50Ms, item.TTFTP95Ms, item.DurationP50Ms = u.TTFTP50Ms, u.TTFTP95Ms, u.DurationP50Ms
			item.LastSuccessAt = u.LastSuccessAt
		}
		if e := errs[a.ID]; e != nil {
			item.ErrorsTotal = e.Total
			item.Errors = e.ByCategory
			item.LastErrorAt = e.LastErrorAt
			item.LastErrorCategory = e.LastErrorCategory
			item.LastErrorStatus = e.LastErrorStatus
		}
		item.ErrorRate = AccountHealthErrorRate(item.RequestsOK, item.ErrorsTotal)

		if q.IncludeWindows {
			w := windows[a.ID]
			item.Windows = make(map[string]*AccountHealthWindow, len(bounds))
			for _, b := range bounds {
				var kept, excluded AccountHealthWindowSums
				if w != nil {
					kept, excluded = w.Kept[b.Key], w.Excluded[b.Key]
				}
				if len(exclude) == 0 {
					// 未排除时展示全部用量（仓储在无名单时不拆分，这里合并以防万一）。
					kept.add(excluded)
				} else {
					report.Excluded[b.Key].addSums(excluded, owned, ownerRequest)
				}
				item.Windows[b.Key] = newAccountHealthWindow(kept, owned, ownerRequest)
			}
		}
		report.Items = append(report.Items, item)
	}
	return report, nil
}

// newAccountHealthWindow 按角色裁剪金额：无所有者的账户没有应付；用户计费与账户成本只给管理员。
func newAccountHealthWindow(s AccountHealthWindowSums, owned, ownerRequest bool) *AccountHealthWindow {
	w := &AccountHealthWindow{}
	if !ownerRequest {
		zero, zeroAccount := 0.0, 0.0
		w.Cost, w.AccountCost = &zero, &zeroAccount
	}
	w.addSums(s, owned, ownerRequest)
	return w
}

func (w *AccountHealthWindow) addSums(s AccountHealthWindowSums, owned, ownerRequest bool) {
	w.Requests += s.Requests
	w.TokensIn += s.TokensIn
	w.TokensOut += s.TokensOut
	w.TokensCache += s.TokensCache
	w.OfficialCost += s.OfficialCost
	if owned {
		w.Earnings += s.Earnings
	}
	if !ownerRequest && w.Cost != nil && w.AccountCost != nil {
		*w.Cost += s.Cost
		*w.AccountCost += s.AccountCost
	}
}
