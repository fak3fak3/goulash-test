package collector

import (
	"context"
	"testing"
	"time"
)

func TestScheduleRunsImmediatelyAndRepeats(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	calls := 0
	Schedule(ctx, time.Millisecond, func(context.Context) {
		calls++
		if calls == 2 {
			cancel()
		}
	})
	if calls != 2 {
		t.Fatalf("calls=%d", calls)
	}
}
