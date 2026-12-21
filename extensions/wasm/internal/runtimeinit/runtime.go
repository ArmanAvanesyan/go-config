// Package runtimeinit coordinates wazero construction across parsers and validators.
package runtimeinit

import (
	"context"
	"sync"

	"github.com/tetratelabs/wazero"
)

// wazero lazily writes a process-wide version cache during runtime construction.
// Both constructors must share this lock. Compilation and execution stay parallel.
//
//nolint:gochecknoglobals // The lock must have the same lifetime as the process-wide cache.
var create sync.Mutex

// New creates a runtime while serializing access to wazero’s version cache.
func New(ctx context.Context) wazero.Runtime {
	create.Lock()
	defer create.Unlock()
	return wazero.NewRuntime(ctx)
}
