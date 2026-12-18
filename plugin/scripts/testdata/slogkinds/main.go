// Command slogkinds logs one key per Go type through log/slog's JSON
// handler. logclash's tests compare its predicted JSON kind for each key
// with the kind in this real output.
package main

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/url"
	"os"
	"time"
)

type Status int

func (s Status) String() string { return "paid" }

type Level int

func (l Level) MarshalText() ([]byte, error) { return []byte("high"), nil }

type PtrText int

func (p *PtrText) MarshalText() ([]byte, error) { return []byte("ptr"), nil }

type Raw struct{}

func (Raw) MarshalJSON() ([]byte, error) { return []byte(`"raw"`), nil }

type Secret string

func (Secret) LogValue() slog.Value { return slog.StringValue("***") }

type Name string
type ID int64
type Point struct{ X, Y int }

type myErr struct{ Code int }

func (e myErr) Error() string { return "my error" }

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	var err error = errors.New("boom")
	var nilPtr *int
	n := 3
	u, _ := url.Parse("https://example.com/a")
	pt := PtrText(1)
	log.Info("kinds",
		"str", "s",
		"int", 1,
		"uint8", uint8(2),
		"float", 1.5,
		"bool", true,
		"dur", time.Second,
		"when", time.Unix(0, 0).UTC(),
		"err", err,
		"myerr", myErr{1},
		"status", Status(1),
		"lvl", Level(2),
		"ptrtext", &pt,
		"ptrtextval", pt,
		"raw", Raw{},
		"secret", Secret("x"),
		"name", Name("n"),
		"id", ID(4),
		"point", Point{1, 2},
		"pointp", &Point{1, 2},
		"map", map[string]int{"a": 1},
		"strs", []string{"a"},
		"ints", []int{1},
		"bytes", []byte("hi"),
		"arr", [2]int{1, 2},
		"intp", &n,
		"nilp", nilPtr,
		"jsonnum", json.Number("12"),
		"ip", net.ParseIP("10.0.0.1"),
		"url", u,
		"attrs", []slog.Attr{slog.Int("a", 1)},
		"strval", slog.StringValue("v"),
		"intval", slog.IntValue(3),
		"anyval", slog.AnyValue(Point{}),
		"anyiface", any(5),
	)
	log.Info("attrs",
		slog.String("a_str", "s"),
		slog.Int("a_int", 1),
		slog.Float64("a_float", 1),
		slog.Bool("a_bool", false),
		slog.Duration("a_dur", time.Second),
		slog.Time("a_time", time.Unix(0, 0).UTC()),
		slog.Any("a_any_point", Point{}),
		slog.Any("a_any_err", err),
		slog.Group("a_group", "inner", 1),
	)
}
