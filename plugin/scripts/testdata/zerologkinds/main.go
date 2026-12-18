// Command zerologkinds logs one key per Go type and field method through
// zerolog's default JSON encoder. logclash's tests compare its predicted
// JSON kind for each key with the kind in this real output.
package main

import (
	"encoding/json"
	"errors"
	"net"
	"os"
	"time"

	"github.com/rs/zerolog"
)

type Code uint32

func (c Code) String() string { return "Unavailable" }

type ID int

type Level int

func (l Level) MarshalText() ([]byte, error) { return []byte("high"), nil }

type Point struct{ X, Y int }

type obj struct{}

func (obj) MarshalZerologObject(e *zerolog.Event) { e.Int("n", 1) }

type myErr struct{}

func (myErr) Error() string { return "e" }

func main() {
	log := zerolog.New(os.Stdout)
	var err error = errors.New("boom")
	n := 3
	_, ipNet, _ := net.ParseCIDR("192.0.2.0/24")
	mac, _ := net.ParseMAC("00:00:5e:00:53:01")
	t0 := time.Unix(1, 0).UTC()
	t1 := time.Unix(2, 0).UTC()

	log.Info().
		Str("f_str", "s").
		Strs("f_strs", []string{"a"}).
		Stringer("f_stringer", Code(1)).
		Bytes("f_bytes", []byte("x")).
		Hex("f_hex", []byte{0xde, 0xad}).
		AnErr("f_anerr", err).
		Errs("f_errs", []error{err}).
		Bool("f_bool", true).
		Bools("f_bools", []bool{true}).
		Int("f_int", 1).
		Ints("f_ints", []int{1}).
		Int64("f_int64", 1).
		Uint32("f_uint32", 1).
		Float64("f_float", 1.5).
		Time("f_time", t0).
		Times("f_times", []time.Time{t0}).
		Dur("f_dur", time.Second).
		Durs("f_durs", []time.Duration{time.Second}).
		TimeDiff("f_timediff", t1, t0).
		Object("f_obj", obj{}).
		Dict("f_dict", zerolog.Dict().Int("inner", 1)).
		Type("f_type", 1).
		IPAddr("f_ip", net.ParseIP("192.0.2.1")).
		IPPrefix("f_ipprefix", *ipNet).
		MACAddr("f_mac", mac).
		Interface("if_code", Code(3)).
		Interface("if_id", ID(3)).
		Interface("if_level", Level(1)).
		Interface("if_point", Point{}).
		Interface("if_myerr", myErr{}).
		Interface("if_bytes", []byte("hi")).
		Interface("if_dur", time.Second).
		Interface("if_time", t0).
		Interface("if_jsonnum", json.Number("12")).
		Interface("if_map", map[string]int{"a": 1}).
		Interface("if_obj", obj{}).
		Interface("if_ints", []int{1}).
		Interface("if_intp", &n).
		Interface("if_iface", any("s")).
		Any("any_str", "s").
		Any("any_err_iface", err).
		Msg("fields")

	ctxLog := log.With().Str("c_str", "x").Int("c_int", 2).Logger()
	ctxLog.Error().Err(err).Msg("default error key")
}
