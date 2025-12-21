package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type MasterConfig struct {
	Enforce     bool                `json:"enforce"`
	DefaultRole string              `json:"default_role"`
	Roles       map[string]RoleRule `json:"roles"`
	Users       map[string]UserRule `json:"users"`
}

type RoleRule struct {
	Allow       []string `json:"allow"`
	Deny        []string `json:"deny"`
	Permissions []string `json:"permissions"`
}

type UserRule struct {
	Role        string   `json:"role"`
	Allow       []string `json:"allow"`
	Deny        []string `json:"deny"`
	Permissions []string `json:"permissions"`
}

var masterConfig *MasterConfig
var masterConfigMu sync.RWMutex

func defaultMasterConfig() *MasterConfig {
	return &MasterConfig{
		Enforce:     false,
		DefaultRole: "user",
		Roles: map[string]RoleRule{
			"admin": {
				Allow:       []string{"*"},
				Permissions: []string{"admin", "read", "write", "delete"},
			},
			"user": {
				Allow:       []string{"music:/", "pictures:/", "videos:/"},
				Permissions: []string{"read"},
			},
		},
		Users: map[string]UserRule{},
	}
}

func LoadMasterConfig(path string) error {
	masterConfigMu.Lock()
	defer masterConfigMu.Unlock()

	if path == "" {
		masterConfig = defaultMasterConfig()
		return nil
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := saveMasterConfig(path, defaultMasterConfig()); err != nil {
			return err
		}
		masterConfig = defaultMasterConfig()
		return nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		masterConfig = defaultMasterConfig()
		return nil
	}

	cfg := defaultMasterConfig()
	if err := json.Unmarshal(data, cfg); err != nil {
		return err
	}

	masterConfig = cfg
	return nil
}

func saveMasterConfig(path string, cfg *MasterConfig) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

func masterConfigEnabled() bool {
	masterConfigMu.RLock()
	defer masterConfigMu.RUnlock()
	return masterConfig != nil && masterConfig.Enforce
}

func authorizeRequest(r *http.Request, action, location, relPath string) (*User, error) {
	if !masterConfigEnabled() {
		return nil, nil
	}

	user, err := getUserFromRequest(r)
	if err != nil {
		return nil, err
	}

	if !masterConfigAllows(user, action, location, relPath) {
		return nil, errors.New("forbidden")
	}

	return user, nil
}

func getUserFromRequest(r *http.Request) (*User, error) {
	token := r.Header.Get("Authorization")
	if token != "" {
		return userStore.ValidateSession(token)
	}

	username, password, ok := r.BasicAuth()
	if ok {
		session, err := userStore.Login(username, password, r.RemoteAddr)
		if err != nil {
			return nil, err
		}
		return userStore.GetUser(session.UserID)
	}

	return nil, errors.New("unauthorized")
}

func masterConfigAllows(user *User, action, location, relPath string) bool {
	masterConfigMu.RLock()
	cfg := masterConfig
	masterConfigMu.RUnlock()

	if cfg == nil {
		return true
	}

	roleName := cfg.DefaultRole
	userRule := UserRule{}
	if user != nil {
		if override, ok := cfg.Users[user.Username]; ok {
			userRule = override
			if override.Role != "" {
				roleName = override.Role
			}
		}
	}

	roleRule := cfg.Roles[roleName]
	allowRules := append([]string{}, roleRule.Allow...)
	denyRules := append([]string{}, roleRule.Deny...)
	allowRules = append(allowRules, userRule.Allow...)
	denyRules = append(denyRules, userRule.Deny...)

	target := formatPermissionTarget(location, relPath)
	if matchesAny(denyRules, target) {
		return false
	}
	if !matchesAny(allowRules, target) {
		return false
	}

	perms := append([]string{}, roleRule.Permissions...)
	perms = append(perms, userRule.Permissions...)
	return hasPermission(perms, action)
}

func formatPermissionTarget(location, relPath string) string {
	clean := normalizeRelativePath(relPath)
	if clean == "" {
		clean = "/"
	}
	return fmt.Sprintf("%s:%s", location, clean)
}

func matchesAny(rules []string, target string) bool {
	if len(rules) == 0 {
		return false
	}
	for _, rule := range rules {
		if rule == "" {
			continue
		}
		if rule == "*" {
			return true
		}
		if strings.HasSuffix(rule, "*") {
			prefix := strings.TrimSuffix(rule, "*")
			if strings.HasPrefix(target, prefix) {
				return true
			}
			continue
		}
		if rule == target {
			return true
		}
		if strings.HasSuffix(rule, "/") && strings.HasPrefix(target, rule) {
			return true
		}
	}
	return false
}

func hasPermission(perms []string, action string) bool {
	for _, perm := range perms {
		if perm == "admin" {
			return true
		}
		if perm == action {
			return true
		}
	}
	return false
}
