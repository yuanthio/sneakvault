package postgres

import (
	"context"
	"sync"
)

type commitHooksKey struct{}

type commitHooks struct {
	mu    sync.Mutex
	order []string
	byKey map[string]func()
}

func (h *commitHooks) run() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, key := range h.order {
		h.byKey[key]()
	}
}

// AfterCommit runs fn once the ambient transaction commits, at most once per key.
// Rolled-back transactions drop fn. Outside a transaction fn runs immediately.
func AfterCommit(ctx context.Context, key string, fn func()) {
	hooks, ok := ctx.Value(commitHooksKey{}).(*commitHooks)
	if !ok {
		fn()
		return
	}
	hooks.mu.Lock()
	defer hooks.mu.Unlock()
	if _, exists := hooks.byKey[key]; !exists {
		hooks.order = append(hooks.order, key)
	}
	hooks.byKey[key] = fn
}
