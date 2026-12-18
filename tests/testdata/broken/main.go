// Command broken doesn't compile: logclash must refuse it instead of
// reporting no clashes.
package main

import "log/slog"

func main() {
	slog.Info("order placed", "order_id", orderID)
}
