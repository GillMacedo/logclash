// Command zapsvc is a made-up gRPC-style worker that logs with zap's
// production logger. It runs every log call once so tests can compare
// logclash's findings with the real JSON lines.
package main

import (
	"errors"
	"os"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Code is a status code, like grpc's codes.Code: a named uint32 with a
// String method.
type Code uint32

func (c Code) String() string { return [...]string{"OK", "Canceled", "Unknown", "Unavailable"}[c] }

type job struct {
	ID    int64
	Queue string
}

func (j job) MarshalLogObject(enc zapcore.ObjectEncoder) error {
	enc.AddInt64("id", j.ID)
	enc.AddString("queue", j.Queue)
	return nil
}

func newLogger() *zap.Logger {
	cfg := zap.NewProductionEncoderConfig()
	cfg.TimeKey = "" // keep test output stable
	core := zapcore.NewCore(zapcore.NewJSONEncoder(cfg), zapcore.AddSync(os.Stdout), zap.DebugLevel)
	return zap.New(core)
}

func main() {
	log := newLogger()
	j := job{ID: 42, Queue: "emails"}
	code := Code(3)

	// Same key, number and string: zap.Any uses Code's String method.
	log.Info("call failed", zap.Uint32("code", uint32(code)))
	log.Warn("retrying", zap.Any("code", code))

	// Object in one place, string in another.
	log.Info("job started", zap.Object("job", j))
	log.Sugar().Infow("job queued", "job", j.Queue, "attempt", 1)

	// Namespaces nest the fields after them.
	log.With(zap.Namespace("http")).Info("request", zap.Int("status", 503))
	log.Info("request", zap.String("http.status", "unavailable"))

	// Durations are numbers with the production encoder.
	took := 1500 * time.Millisecond
	log.Info("done", zap.Duration("took", took))
	log.Sugar().Infow("done", "took", took.String())

	// Consistent keys stay quiet.
	log.Error("send failed", zap.Error(errors.New("smtp: timeout")), zap.Int64("job_id", j.ID))
	log.Sugar().Errorw("send failed", "error", errors.New("dns"), "job_id", j.ID)

	// A key the encoder writes itself.
	log.Info("level change", zap.String("level", "debug"))
}
