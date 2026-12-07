package neodb

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// ExternalAccount 表示用户在其他联邦或外部平台关联的账号信息（对齐 ExternalAccountSchema）。
type ExternalAccount struct {
	Platform string  `json:"platform"`
	Handle   string  `json:"handle"`
	URL      *string `json:"url"`
}

// User 表示 NeoDB 用户完整资料（对齐 UserSchema）。
type User struct {
	Username         string            `json:"username"`
	URL              string            `json:"url"`
	DisplayName      string            `json:"display_name"`
	Avatar           string            `json:"avatar"`
	ExternalAcct     *string           `json:"external_acct"`
	ExternalAccounts []ExternalAccount `json:"external_accounts"`
	Roles            []string          `json:"roles"`
}

// Preference 表示当前登录用户的偏好设置（对齐 PreferenceSchema）。
type Preference struct {
	DefaultCrosspost  bool     `json:"default_crosspost"`
	DefaultVisibility int      `json:"default_visibility"`
	HiddenCategories  []string `json:"hidden_categories"`
	CatalogLanguages  []string `json:"catalog_languages"`
	Language          string   `json:"language"`
}

// TokenInfo 表示当前 API Token 的状态检查结果（对齐 TokenSchema）。
type TokenInfo struct {
	Active bool `json:"active"`
}

// GetMe 获取当前已授权用户的基本资料（必须配置 Token）。
func (c *Client) GetMe(ctx context.Context) (*User, error) {
	var user User
	if _, _, err := c.doJSON(ctx, http.MethodGet, "/me", nil, nil, true, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

// GetMyPreference 获取当前已授权用户的偏好设置（必须配置 Token）。
func (c *Client) GetMyPreference(ctx context.Context) (*Preference, error) {
	var pref Preference
	if _, _, err := c.doJSON(ctx, http.MethodGet, "/me/preference", nil, nil, true, &pref); err != nil {
		return nil, err
	}
	return &pref, nil
}

// GetTokenInfo 检查当前配置的 Bearer Token 是否有效（必须配置 Token）。
func (c *Client) GetTokenInfo(ctx context.Context) (*TokenInfo, error) {
	var info TokenInfo
	if _, _, err := c.doJSON(ctx, http.MethodGet, "/token", nil, nil, true, &info); err != nil {
		return nil, err
	}
	return &info, nil
}

// GetUser 按 handle 获取指定公开用户的资料（无需强制鉴权）。
func (c *Client) GetUser(ctx context.Context, handle string) (*User, error) {
	trimmedHandle := strings.TrimSpace(handle)
	if trimmedHandle == "" {
		return nil, ErrEmptyHandle
	}

	var user User
	endpoint := fmt.Sprintf("/user/%s", url.PathEscape(trimmedHandle))
	if _, _, err := c.doJSON(ctx, http.MethodGet, endpoint, nil, nil, false, &user); err != nil {
		return nil, err
	}
	return &user, nil
}
