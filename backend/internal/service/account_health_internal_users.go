package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// SettingKeyAccountHealthInternalUserIDs 账号健康页“排除内部用量”使用的内部用户 ID 名单（JSON 数组，默认空）。
// 只经管理员专用接口读写，不进入 SystemSettings，也从不出现在账号健康报表中。
const SettingKeyAccountHealthInternalUserIDs = "account_health_internal_user_ids"

// MaxAccountHealthInternalUsers 名单上限。
const MaxAccountHealthInternalUsers = 100

var (
	ErrAccountHealthInternalUsersForbidden = infraerrors.Forbidden("ACCOUNT_HEALTH_INTERNAL_USERS_FORBIDDEN", "only administrators can manage internal users")
	ErrAccountHealthInternalUsersInvalid   = infraerrors.BadRequest("ACCOUNT_HEALTH_INTERNAL_USERS_INVALID", "user_ids must be positive user IDs")
	ErrAccountHealthInternalUsersTooMany   = infraerrors.BadRequest("ACCOUNT_HEALTH_INTERNAL_USERS_TOO_MANY", fmt.Sprintf("at most %d internal users", MaxAccountHealthInternalUsers))
	ErrAccountHealthInternalUsersUnknown   = infraerrors.BadRequest("ACCOUNT_HEALTH_INTERNAL_USERS_UNKNOWN", "some user IDs do not exist")
	errAccountHealthSettingsUnavailable    = infraerrors.ServiceUnavailable("ACCOUNT_HEALTH_SETTINGS_UNAVAILABLE", "settings storage unavailable")
)

// AccountHealthInternalUsers 内部用户名单（仅管理员可见）。
type AccountHealthInternalUsers struct {
	UserIDs []int64                  `json:"user_ids"`
	Users   []AccountHealthUserLabel `json:"users"`
	Max     int                      `json:"max"`
}

// AccountHealthUserLabel 名单中用户的标识（用户已删除时邮箱为空）。
type AccountHealthUserLabel struct {
	ID       int64  `json:"id"`
	Email    string `json:"email"`
	Username string `json:"username"`
}

// ParseAccountHealthInternalUserIDs 解析存储值：JSON 数组，兼容以逗号或空白分隔的 ID；结果去重升序。
func ParseAccountHealthInternalUserIDs(raw string) ([]int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []int64{}, nil
	}
	var ids []int64
	if strings.HasPrefix(raw, "[") {
		if err := json.Unmarshal([]byte(raw), &ids); err != nil {
			return nil, ErrAccountHealthInternalUsersInvalid
		}
	} else {
		for _, part := range strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == '\t' || r == '\r' }) {
			id, err := strconv.ParseInt(part, 10, 64)
			if err != nil {
				return nil, ErrAccountHealthInternalUsersInvalid
			}
			ids = append(ids, id)
		}
	}
	return normalizeAccountHealthInternalUserIDs(ids)
}

func normalizeAccountHealthInternalUserIDs(ids []int64) ([]int64, error) {
	seen := make(map[int64]struct{}, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return nil, ErrAccountHealthInternalUsersInvalid
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	if len(out) > MaxAccountHealthInternalUsers {
		return nil, ErrAccountHealthInternalUsersTooMany
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out, nil
}

// internalUserIDs 读取名单；未配置为空。名单只在服务内部用作过滤条件。
func (s *AccountHealthService) internalUserIDs(ctx context.Context) ([]int64, error) {
	if s.settings == nil {
		return nil, nil
	}
	raw, err := s.settings.GetValue(ctx, SettingKeyAccountHealthInternalUserIDs)
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("get account health internal users: %w", err)
	}
	return ParseAccountHealthInternalUserIDs(raw)
}

// GetInternalUsers 返回名单及对应用户的邮箱/用户名。仅管理员；所有者上下文一律拒绝。
func (s *AccountHealthService) GetInternalUsers(ctx context.Context) (*AccountHealthInternalUsers, error) {
	if adminaccess.OwnerUserID(ctx) > 0 {
		return nil, ErrAccountHealthInternalUsersForbidden
	}
	ids, err := s.internalUserIDs(ctx)
	if err != nil {
		return nil, err
	}
	return s.describeInternalUsers(ctx, ids)
}

// SetInternalUsers 整体替换名单（空数组为清空）；所有 ID 必须对应已存在的用户。仅管理员。
func (s *AccountHealthService) SetInternalUsers(ctx context.Context, ids []int64) (*AccountHealthInternalUsers, error) {
	if adminaccess.OwnerUserID(ctx) > 0 {
		return nil, ErrAccountHealthInternalUsersForbidden
	}
	if s.settings == nil {
		return nil, errAccountHealthSettingsUnavailable
	}
	normalized, err := normalizeAccountHealthInternalUserIDs(ids)
	if err != nil {
		return nil, err
	}
	if len(normalized) > 0 {
		labels, err := s.repo.ListAccountOwnerLabels(ctx, normalized)
		if err != nil {
			return nil, err
		}
		for _, id := range normalized {
			if _, ok := labels[id]; !ok {
				return nil, ErrAccountHealthInternalUsersUnknown
			}
		}
	}
	data, err := json.Marshal(normalized)
	if err != nil {
		return nil, err
	}
	if err := s.settings.Set(ctx, SettingKeyAccountHealthInternalUserIDs, string(data)); err != nil {
		return nil, fmt.Errorf("save account health internal users: %w", err)
	}
	return s.describeInternalUsers(ctx, normalized)
}

func (s *AccountHealthService) describeInternalUsers(ctx context.Context, ids []int64) (*AccountHealthInternalUsers, error) {
	out := &AccountHealthInternalUsers{UserIDs: []int64{}, Users: []AccountHealthUserLabel{}, Max: MaxAccountHealthInternalUsers}
	if len(ids) == 0 {
		return out, nil
	}
	out.UserIDs = ids
	labels, err := s.repo.ListAccountOwnerLabels(ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		l := labels[id]
		out.Users = append(out.Users, AccountHealthUserLabel{ID: id, Email: l.Email, Username: l.Username})
	}
	return out, nil
}
