package postgresql

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	// Domain errors for nicer handling at API layer.
	ErrPendingActionExists = errors.New("there is already a PENDING action for this order")
	ErrNoOpenedOrder       = errors.New("no OPENED order for this (trader, token)")
	ErrInsufficientAmount  = errors.New("insufficient remaining amount")
)

var ErrUserNotFound = errors.New("user not found")

func mapPgError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505": // unique_violation
			// Likely hit order_action_one_pending_per_order_uidx
			return ErrPendingActionExists
		case "P0001": // RAISE EXCEPTION from our functions
			// Check message to classify (simple but effective)
			msg := pgErr.Message
			switch {
			case strings.Contains(msg, "No OPENED order"):
				return ErrNoOpenedOrder
			case strings.Contains(msg, "Insufficient remaining amount"):
				return ErrInsufficientAmount
			default:
				return fmt.Errorf("db error: %s", msg)
			}
		default:
			return fmt.Errorf("postgres error [%s]: %s", pgErr.Code, pgErr.Message)
		}
	}
	return err
}
