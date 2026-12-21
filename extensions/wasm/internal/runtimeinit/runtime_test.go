package runtimeinit

import (
	"context"
	"sync"
	"testing"
)

func TestConcurrentStart(t *testing.T) {
	ctx := context.Background()
	start := make(chan struct{})
	var group sync.WaitGroup
	for i := 0; i < 8; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			<-start
			if err := New(ctx).Close(ctx); err != nil {
				t.Error(err)
			}
		}()
	}
	close(start)
	group.Wait()
}
