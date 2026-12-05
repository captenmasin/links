package jobs

import (
	"context"
	"fmt"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/queue"
)

func Ticks() []laravel.Tick {
	ticks := make([]laravel.Tick, 4)
	for i := range ticks {
		ticks[i] = laravel.Tick{Name: fmt.Sprintf("preview-worker-%d", i+1), Every: time.Second, Immediately: true,
			When: func(host laravel.Host) bool { return host.IsServer() }, Run: processNext}
	}
	return append(ticks, laravel.Tick{Name: "cleanup-uploads", Every: time.Hour, Immediately: true, When: func(host laravel.Host) bool { return host.IsServer() }, Run: CleanupUploads})
}

func processNext(ctx context.Context) error {
	worker, err := queue.From(ctx).Worker("database")
	if err != nil {
		return err
	}
	job, err := worker.Reserve(ctx, []string{"default", "previews"})
	if err != nil || job == nil {
		return err
	}
	_, err = worker.Process(ctx, job)
	return err
}
