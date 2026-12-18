// Package orders is a made-up order service used to show logclash.
package orders

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"example.com/shop/internal/applog"
)

// Status is an order's state. It has a String method, which log/slog's
// JSON handler doesn't use.
type Status int

const (
	Pending Status = iota
	Paid
)

func (s Status) String() string { return [...]string{"pending", "paid"}[s] }

// User is who placed an order.
type User struct {
	ID    int    `json:"id"`
	Email string `json:"email"`
}

// Order is an order.
type Order struct {
	ID     string
	User   User
	Status Status
}

// Service handles orders.
type Service struct {
	Log *applog.Logger
	Raw *slog.Logger
}

// Place stores a new order.
func (s *Service) Place(ctx context.Context, o Order, took time.Duration) {
	s.Log.Info(ctx, "order placed",
		"order_id", o.ID,
		"user", o.User,
		"status", o.Status,
		"took", took,
	)
}

// Pay marks an order paid.
func (s *Service) Pay(ctx context.Context, o Order, resp *http.Response) {
	s.Raw.InfoContext(ctx, "payment done",
		slog.String("order_id", o.ID),
		slog.String("user", o.User.Email),
		slog.Int("status", resp.StatusCode),
	)
}

// Ship hands an order to the carrier.
func (s *Service) Ship(ctx context.Context, o Order, took time.Duration) {
	log := s.Raw.WithGroup("order")
	log.InfoContext(ctx, "shipped", "id", o.ID, "carrier", "ups")
	s.Log.Warn(ctx, "slow shipping",
		"order.id", o.ID,
		"took", took.String(),
	)
}

// Cancel cancels an order.
func (s *Service) Cancel(ctx context.Context, o Order, reason string) {
	s.Raw.InfoContext(ctx, "cancelled", "order", o.ID, "msg", reason)
}
