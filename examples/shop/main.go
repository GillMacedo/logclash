// Command shop runs every log call in the orders package once, writing
// JSON lines to standard output. logclash's tests compare its findings with
// the types in these real lines.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"example.com/shop/internal/applog"
	"example.com/shop/internal/orders"
)

func main() {
	h := slog.NewJSONHandler(os.Stdout, nil)
	s := &orders.Service{Log: applog.New(h), Raw: slog.New(h)}
	ctx := context.Background()
	o := orders.Order{ID: "A-1001", User: orders.User{ID: 7, Email: "buyer@example.com"}, Status: orders.Paid}
	s.Place(ctx, o, 1500*time.Millisecond)
	s.Pay(ctx, o, &http.Response{StatusCode: 200})
	s.Ship(ctx, o, 3*time.Second)
	s.Cancel(ctx, o, "changed mind")
}
