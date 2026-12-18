// Command clean is a made-up worker whose log keys keep one type each. It
// is the healthy case: logclash must report no clashes here.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"time"
)

type job struct {
	ID    int64
	Queue string
}

func logf(ctx context.Context, l *slog.Logger, msg string, args ...any) {
	l.InfoContext(ctx, msg, args...)
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "mailer")
	ctx := context.Background()
	j := job{ID: 42, Queue: "emails"}
	start := time.Now()

	logf(ctx, log, "job started", "job_id", j.ID, "queue", j.Queue)
	jobLog := log.WithGroup("job")
	jobLog.Info("picked", "id", j.ID, "queue", j.Queue)
	log.Warn("retry", slog.Int64("job_id", j.ID), slog.Int("attempt", 2))
	log.Error("send failed", "job_id", j.ID, "err", errors.New("smtp: timeout"))
	logf(ctx, log, "job done", "job_id", j.ID, "took_ms", time.Since(start).Milliseconds())
}
