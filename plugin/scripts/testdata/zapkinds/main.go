// Command zapkinds logs one key per Go type and field constructor through
// zap's production JSON encoder. logclash's tests compare its predicted
// JSON kind for each key with the kind in this real output.
package main

import (
	"encoding/json"
	"errors"
	"os"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Code uint32

func (c Code) String() string { return "Unavailable" }

type ID int

type Level int

func (l Level) MarshalText() ([]byte, error) { return []byte("high"), nil }

type Point struct{ X, Y int }

type obj struct{}

func (obj) MarshalLogObject(enc zapcore.ObjectEncoder) error { enc.AddInt("n", 1); return nil }

type myErr struct{}

func (myErr) Error() string { return "e" }

func main() {
	cfg := zap.NewProductionEncoderConfig()
	cfg.TimeKey = ""
	log := zap.New(zapcore.NewCore(zapcore.NewJSONEncoder(cfg), zapcore.AddSync(os.Stdout), zap.DebugLevel))
	var err error = errors.New("boom")
	n := 3
	log.Info("fields",
		zap.String("f_str", "s"),
		zap.Strings("f_strs", []string{"a"}),
		zap.Int("f_int", 1),
		zap.Int64s("f_int64s", []int64{1}),
		zap.Uint32("f_uint32", 1),
		zap.Float64("f_float", 1.5),
		zap.Bool("f_bool", true),
		zap.Intp("f_intp", &n),
		zap.Duration("f_dur", time.Second),
		zap.Time("f_time", time.Unix(1, 0)),
		zap.Stringer("f_stringer", Code(1)),
		zap.NamedError("f_err", err),
		zap.Errors("f_errs", []error{err}),
		zap.Object("f_obj", obj{}),
		zap.Binary("f_bin", []byte("x")),
		zap.ByteString("f_bytestr", []byte("x")),
		zap.Complex128("f_complex", 1+2i),
		zap.Reflect("f_reflect", Point{}),
		zap.Reflect("f_reflect_text", Level(1)),
		zap.Dict("f_dict", zap.Int("inner", 1)),
		zap.Any("any_code", Code(3)),
		zap.Any("any_id", ID(3)),
		zap.Any("any_level", Level(1)),
		zap.Any("any_point", Point{}),
		zap.Any("any_err", err),
		zap.Any("any_myerr", myErr{}),
		zap.Any("any_bytes", []byte("hi")),
		zap.Any("any_dur", time.Second),
		zap.Any("any_jsonnum", json.Number("12")),
		zap.Any("any_map", map[string]int{"a": 1}),
		zap.Any("any_obj", obj{}),
		zap.Any("any_ints", []int{1}),
		zap.Any("any_intp", &n),
		zap.Any("any_iface", any("s")),
	)
	log.Sugar().Infow("sugar",
		"s_code", Code(1),
		"s_id", ID(2),
		"s_err", err,
		"s_point", Point{},
		"s_str", "x",
		zap.Int("s_field", 1),
	)
	log.Error("default error key", zap.Error(err))
}
