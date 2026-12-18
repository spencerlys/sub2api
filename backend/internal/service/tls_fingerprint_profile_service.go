package service

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/model"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
)

// TLSFingerprintProfileRepository 定义 TLS 指纹模板的数据访问接口
type TLSFingerprintProfileRepository interface {
	List(ctx context.Context) ([]*model.TLSFingerprintProfile, error)
	GetByID(ctx context.Context, id int64) (*model.TLSFingerprintProfile, error)
	Create(ctx context.Context, profile *model.TLSFingerprintProfile) (*model.TLSFingerprintProfile, error)
	Update(ctx context.Context, profile *model.TLSFingerprintProfile) (*model.TLSFingerprintProfile, error)
	Delete(ctx context.Context, id int64) error
}

// TLSFingerprintProfileCache 定义 TLS 指纹模板的缓存接口
type TLSFingerprintProfileCache interface {
	Get(ctx context.Context) ([]*model.TLSFingerprintProfile, bool)
	Set(ctx context.Context, profiles []*model.TLSFingerprintProfile) error
	Invalidate(ctx context.Context) error
	NotifyUpdate(ctx context.Context) error
	SubscribeUpdates(ctx context.Context, handler func())
}

// BuiltinDefaultTLSProfileName names the built-in ClientHello used by accounts
// that enable TLS fingerprinting without binding a profile (the dialer's
// default values, i.e. an otherwise empty Profile).
const BuiltinDefaultTLSProfileName = "Built-in Default (Node.js 24.x)"

// TLSFingerprintProfileService TLS 指纹模板管理服务
type TLSFingerprintProfileService struct {
	repo  TLSFingerprintProfileRepository
	cache TLSFingerprintProfileCache

	// 本地 ID→Profile 映射缓存，用于 DoWithTLS 热路径快速查找
	localCache map[int64]*model.TLSFingerprintProfile
	localMu    sync.RWMutex

	// nextBuiltinAccounts 为 gateway.tls_fingerprint.next_account_ids 灰度名单：
	// 名单内且未绑定自定义模板的账号使用 tlsfingerprint.ClaudeCodeProfile()。
	// 零值不选中任何账号。
	nextBuiltinAccounts config.AccountIDSet
}

// NewTLSFingerprintProfileService 创建 TLS 指纹模板服务
func NewTLSFingerprintProfileService(
	repo TLSFingerprintProfileRepository,
	cache TLSFingerprintProfileCache,
	cfg *config.Config,
) *TLSFingerprintProfileService {
	svc := &TLSFingerprintProfileService{
		repo:       repo,
		cache:      cache,
		localCache: make(map[int64]*model.TLSFingerprintProfile),
	}
	if cfg != nil {
		svc.nextBuiltinAccounts = cfg.Gateway.TLSFingerprint.NextAccounts()
	}
	if !svc.nextBuiltinAccounts.Empty() {
		logger.LegacyPrintf("service.tls_fp_profile", "[TLSFPProfileService] Built-in ClientHello %q enabled for accounts without a bound profile: %s (others keep %q)",
			tlsfingerprint.ClaudeCodeProfileName, svc.nextBuiltinAccounts.String(), BuiltinDefaultTLSProfileName)
	}

	ctx := context.Background()
	if err := svc.reloadFromDB(ctx); err != nil {
		logger.LegacyPrintf("service.tls_fp_profile", "[TLSFPProfileService] Failed to load profiles from DB on startup: %v", err)
		if fallbackErr := svc.refreshLocalCache(ctx); fallbackErr != nil {
			logger.LegacyPrintf("service.tls_fp_profile", "[TLSFPProfileService] Failed to load profiles from cache fallback on startup: %v", fallbackErr)
		}
	}

	if cache != nil {
		cache.SubscribeUpdates(ctx, func() {
			if err := svc.refreshLocalCache(context.Background()); err != nil {
				logger.LegacyPrintf("service.tls_fp_profile", "[TLSFPProfileService] Failed to refresh cache on notification: %v", err)
			}
		})
	}

	return svc
}

// --- CRUD ---

// List 获取所有模板
func (s *TLSFingerprintProfileService) List(ctx context.Context) ([]*model.TLSFingerprintProfile, error) {
	return s.repo.List(ctx)
}

// GetByID 根据 ID 获取模板
func (s *TLSFingerprintProfileService) GetByID(ctx context.Context, id int64) (*model.TLSFingerprintProfile, error) {
	return s.repo.GetByID(ctx, id)
}

// Create 创建模板
func (s *TLSFingerprintProfileService) Create(ctx context.Context, profile *model.TLSFingerprintProfile) (*model.TLSFingerprintProfile, error) {
	if err := profile.Validate(); err != nil {
		return nil, err
	}

	created, err := s.repo.Create(ctx, profile)
	if err != nil {
		return nil, err
	}

	refreshCtx, cancel := s.newCacheRefreshContext()
	defer cancel()
	s.invalidateAndNotify(refreshCtx)

	return created, nil
}

// Update 更新模板
func (s *TLSFingerprintProfileService) Update(ctx context.Context, profile *model.TLSFingerprintProfile) (*model.TLSFingerprintProfile, error) {
	if err := profile.Validate(); err != nil {
		return nil, err
	}

	updated, err := s.repo.Update(ctx, profile)
	if err != nil {
		return nil, err
	}

	refreshCtx, cancel := s.newCacheRefreshContext()
	defer cancel()
	s.invalidateAndNotify(refreshCtx)

	return updated, nil
}

// Delete 删除模板
func (s *TLSFingerprintProfileService) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	refreshCtx, cancel := s.newCacheRefreshContext()
	defer cancel()
	s.invalidateAndNotify(refreshCtx)

	return nil
}

// --- 热路径：运行时 Profile 查找 ---

// GetProfileByID 根据 ID 从本地缓存获取 Profile（用于 DoWithTLS 热路径）
// 返回 nil 表示未找到，调用方应 fallback 到内置默认 Profile
func (s *TLSFingerprintProfileService) GetProfileByID(id int64) *tlsfingerprint.Profile {
	s.localMu.RLock()
	p, ok := s.localCache[id]
	s.localMu.RUnlock()

	if ok && p != nil {
		return p.ToTLSProfile()
	}
	return nil
}

// getRandomProfile 为账号"随机"分配一个 Profile（profile_id = -1）。
//
// 分配按账号 ID 对模板做 rendezvous 散列：同一账号在模板集合不变时始终得到同一个
// Profile，不同账号之间分散；增删一个模板只会移动约 1/n 的账号。此前每次调用都 rand.IntN，
// 导致同一账号的相邻请求（以及同一请求的 count_tokens / 用量查询）呈现不同的
// ClientHello，并为每个模板各建一个连接池——单账号多指纹本身就是异常信号。
func (s *TLSFingerprintProfileService) getRandomProfile(accountID int64) *tlsfingerprint.Profile {
	s.localMu.RLock()
	defer s.localMu.RUnlock()

	if len(s.localCache) == 0 {
		return nil
	}

	// 收集所有 profile；rendezvous 打分只看 ID，与 map 迭代顺序无关
	profiles := make([]*model.TLSFingerprintProfile, 0, len(s.localCache))
	for _, p := range s.localCache {
		if p != nil {
			profiles = append(profiles, p)
		}
	}
	if len(profiles) == 0 {
		return nil
	}
	return profiles[stableAccountProfileIndex(accountID, profiles)].ToTLSProfile()
}

// stableAccountProfileIndex picks one profile per account by rendezvous hashing:
// each profile scores mix(accountID, profileID) and the highest score wins. The
// choice survives restarts and differs across accounts, and adding or removing a
// profile only moves the accounts that scored highest on that profile (about 1/n),
// instead of re-shuffling the whole fleet as a modulo bucket would.
func stableAccountProfileIndex(accountID int64, profiles []*model.TLSFingerprintProfile) int {
	best, bestScore := 0, uint64(0)
	for i, p := range profiles {
		score := splitmix64(splitmix64(uint64(accountID)) ^ uint64(p.ID))
		if i == 0 || score > bestScore || (score == bestScore && p.ID < profiles[best].ID) {
			best, bestScore = i, score
		}
	}
	return best
}

// splitmix64 is the splitmix64 finaliser, a fixed 64-bit mixing function.
func splitmix64(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}

// ResolveTLSProfile 根据 Account 的配置解析出运行时 TLS Profile
//
// 逻辑：
//  1. 未启用 TLS 指纹（含 Bedrock / Antigravity）→ 返回 nil（不伪装）
//  2. 启用 + 绑定了 profile_id（或随机模式 -1）→ 从缓存查找对应 profile（自定义模板优先）
//  3. 启用 + 未绑定或找不到 → 内置 ClientHello：灰度名单内的账号用
//     tlsfingerprint.ClaudeCodeProfile()，其余账号用空 Profile（dialer 内置默认值）
//
// 若服务或账号为 nil、或账号未启用 TLS 指纹，返回 nil（调用方走常规 Do 请求）。
// 两个内置 Profile 的握手字段不同，因此 http_upstream 的 tlsProfileFingerprintKey
// 不同，不会共用客户端缓存或连接池。
func (s *TLSFingerprintProfileService) ResolveTLSProfile(account *Account) *tlsfingerprint.Profile {
	if s == nil || account == nil || !account.IsTLSFingerprintEnabled() {
		return nil
	}
	id := account.GetTLSFingerprintProfileID()
	if id > 0 {
		if p := s.GetProfileByID(id); p != nil {
			return p
		}
	}
	if id == -1 {
		// 按账号稳定地"随机"选择一个 profile（只在自定义模板中选，内置 Profile 不参与）
		if p := s.getRandomProfile(account.ID); p != nil {
			return p
		}
	}
	return s.builtinProfile(account.ID)
}

// builtinProfile returns the built-in ClientHello for an account without a
// usable bound profile: the Claude Code 2.1.352 capture for accounts on the
// gateway.tls_fingerprint.next_account_ids list, the default one otherwise.
func (s *TLSFingerprintProfileService) builtinProfile(accountID int64) *tlsfingerprint.Profile {
	if s.nextBuiltinAccounts.Contains(accountID) {
		return tlsfingerprint.ClaudeCodeProfile()
	}
	// 空 Profile → dialer 使用内置默认值
	return &tlsfingerprint.Profile{Name: BuiltinDefaultTLSProfileName}
}

// TLSProfileLogName renders the TLS profile choice for request logs: the
// profile name, or "off" when the request is sent without a fingerprint.
func TLSProfileLogName(profile *tlsfingerprint.Profile) string {
	if profile == nil {
		return "off"
	}
	if profile.Name == "" {
		return "unnamed"
	}
	return profile.Name
}

// --- 缓存管理 ---

func (s *TLSFingerprintProfileService) refreshLocalCache(ctx context.Context) error {
	if s.cache != nil {
		if profiles, ok := s.cache.Get(ctx); ok {
			s.setLocalCache(profiles)
			return nil
		}
	}
	return s.reloadFromDB(ctx)
}

func (s *TLSFingerprintProfileService) reloadFromDB(ctx context.Context) error {
	profiles, err := s.repo.List(ctx)
	if err != nil {
		return err
	}

	if s.cache != nil {
		if err := s.cache.Set(ctx, profiles); err != nil {
			logger.LegacyPrintf("service.tls_fp_profile", "[TLSFPProfileService] Failed to set cache: %v", err)
		}
	}

	s.setLocalCache(profiles)
	return nil
}

func (s *TLSFingerprintProfileService) setLocalCache(profiles []*model.TLSFingerprintProfile) {
	m := make(map[int64]*model.TLSFingerprintProfile, len(profiles))
	for _, p := range profiles {
		m[p.ID] = p
	}

	s.localMu.Lock()
	s.localCache = m
	s.localMu.Unlock()
}

func (s *TLSFingerprintProfileService) newCacheRefreshContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 3*time.Second)
}

func (s *TLSFingerprintProfileService) invalidateAndNotify(ctx context.Context) {
	if s.cache != nil {
		if err := s.cache.Invalidate(ctx); err != nil {
			logger.LegacyPrintf("service.tls_fp_profile", "[TLSFPProfileService] Failed to invalidate cache: %v", err)
		}
	}

	if err := s.reloadFromDB(ctx); err != nil {
		// 保留上一份本地缓存：清空会让所有绑定了模板的账号静默切换到内置默认指纹
		// （同一账号指纹突变），而沿用旧值只是延迟生效，下一次刷新/通知即可纠正。
		logger.LegacyPrintf("service.tls_fp_profile", "[TLSFPProfileService] Failed to refresh local cache, keeping previous profiles: %v", err)
	}

	if s.cache != nil {
		if err := s.cache.NotifyUpdate(ctx); err != nil {
			logger.LegacyPrintf("service.tls_fp_profile", "[TLSFPProfileService] Failed to notify cache update: %v", err)
		}
	}
}

// doUpstreamWithAccountTLS 根据账号 TLS 指纹开关决定走 DoWithTLS 或普通 Do。
// 当 tlsSvc 为 nil 或账号未启用 TLS 指纹时，直接回退到 httpUpstream.Do。
func doUpstreamWithAccountTLS(
	httpUpstream HTTPUpstream,
	tlsSvc *TLSFingerprintProfileService,
	req *http.Request,
	proxyURL string,
	account *Account,
	concurrency int,
) (*http.Response, error) {
	var accountID int64
	if account != nil {
		accountID = account.ID
	}
	if profile := tlsSvc.ResolveTLSProfile(account); profile != nil {
		return httpUpstream.DoWithTLS(req, proxyURL, accountID, concurrency, profile)
	}
	return httpUpstream.Do(req, proxyURL, accountID, concurrency)
}
