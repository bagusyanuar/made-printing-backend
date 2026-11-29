package usecase

import (
	"context"
	"strings"
	"sync"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/rbac/domain"
)

// RBACCache provides thread-safe in-memory caching of user permission sets.
type RBACCache struct {
	repo  domain.RBACRepository
	mu    sync.RWMutex
	perms map[string]map[string]struct{}
}

// NewRBACCache constructs a new RBACCache backed by RBACRepository.
func NewRBACCache(repo domain.RBACRepository) *RBACCache {
	return &RBACCache{
		repo:  repo,
		perms: make(map[string]map[string]struct{}),
	}
}

// HasPermission reports whether userID holds the required permission code.
func (c *RBACCache) HasPermission(ctx context.Context, userID, permission string) (bool, error) {
	userID = strings.TrimSpace(userID)
	permission = strings.TrimSpace(permission)
	if userID == "" || permission == "" {
		return false, nil
	}

	c.mu.RLock()
	set, cached := c.perms[userID]
	c.mu.RUnlock()
	if cached {
		_, ok := set[permission]
		return ok, nil
	}

	codes, err := c.repo.GetUserPermissionCodes(ctx, userID)
	if err != nil {
		return false, err
	}

	fresh := make(map[string]struct{}, len(codes))
	for _, code := range codes {
		fresh[code] = struct{}{}
	}

	c.mu.Lock()
	c.perms[userID] = fresh
	c.mu.Unlock()

	_, ok := fresh[permission]
	return ok, nil
}

// InvalidateUser evicts cached permissions for a specific user.
func (c *RBACCache) InvalidateUser(userID string) {
	c.mu.Lock()
	delete(c.perms, strings.TrimSpace(userID))
	c.mu.Unlock()
}

// InvalidateAll clears all cached permission entries (e.g., after role/permission updates).
func (c *RBACCache) InvalidateAll() {
	c.mu.Lock()
	c.perms = make(map[string]map[string]struct{})
	c.mu.Unlock()
}
