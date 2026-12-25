package runcontrol

import (
	"context"
	"fmt"
	"os"
	"sync"
)

// Controller cancels a shared context when any agent hits a fatal error.
type Controller struct {
	ctx    context.Context
	cancel context.CancelFunc
	once   sync.Once
}

// New derives a child context from parent; call Abort to cancel all workers.
func New(parent context.Context) *Controller {
	ctx, cancel := context.WithCancel(parent)
	return &Controller{ctx: ctx, cancel: cancel}
}

// Context is passed to all agents; it closes after Abort.
func (c *Controller) Context() context.Context {
	return c.ctx
}

// Abort stops every agent. Safe to call more than once.
func (c *Controller) Abort(reason string) {
	if c == nil {
		return
	}
	c.once.Do(func() {
		fmt.Fprintf(os.Stderr, "solpraia-load: parando todos os agentes — %s\n", reason)
		c.cancel()
	})
}