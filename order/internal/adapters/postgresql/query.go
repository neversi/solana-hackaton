package postgresql

import (
	"context"
	"database/sql"

	pgclient "github.com/neversi/solana-hackaton/order/internal/adapters/postgresql/pgx_conn"
	"github.com/neversi/solana-hackaton/order/internal/models"
)

// StartBuy saves a new buy action
func (s *Store) StartBuy(ctx context.Context, trader, token string) (int, error) {

	var actionID sql.NullInt64
	var orderID sql.NullInt64

	if err := s.Master.ExecTx(ctx, func(ctx context.Context, tx pgclient.DB) error {
		row := tx.QueryRow(ctx,
			`select order_id, action_id from start_buy($1,$2)`,
			trader, token,
		)
		if scanErr := row.Scan(&orderID, &actionID); scanErr != nil {
			err := mapPgError(scanErr)
			return err
		}

		return nil
	}); err != nil {
		return 0, err
	}

	return int(actionID.Int64), nil
}

// StartBuy saves a new buy action
func (s *Store) FailBuy(ctx context.Context, actionID int) error {

	if err := s.Master.ExecTx(ctx, func(ctx context.Context, tx pgclient.DB) error {
		_, err := tx.Exec(ctx,
			`select complete_buy_fail($1)`,
			actionID,
		)

		return err
	}); err != nil {
		return err
	}

	return nil
}

func (s *Store) ExecuteBuy(ctx context.Context, actionID int, amount int64, price float64) error {

	if err := s.Master.ExecTx(ctx, func(ctx context.Context, tx pgclient.DB) error {
		_, err := tx.Exec(ctx,
			`select complete_buy_success($1,$2, $3::numeric)`,
			actionID,
			amount,
			price,
		)

		return err
	}); err != nil {
		return err
	}

	return nil
}

func (s *Store) StartSell(ctx context.Context, trader, token string, amount int64) (int, error) {

	var actionID sql.NullInt64
	var orderID sql.NullInt64

	if err := s.Master.ExecTx(ctx, func(ctx context.Context, tx pgclient.DB) error {
		row := tx.QueryRow(ctx,
			`select order_id, action_id from start_sell($1,$2,$3)`,
			trader, token, amount,
		)
		if scanErr := row.Scan(&orderID, &actionID); scanErr != nil {
			err := mapPgError(scanErr)
			return err
		}

		return nil
	}); err != nil {
		return 0, err
	}

	return int(actionID.Int64), nil
}

func (s *Store) FailSell(ctx context.Context, actionID int) error {

	if err := s.Master.ExecTx(ctx, func(ctx context.Context, tx pgclient.DB) error {
		_, err := tx.Exec(ctx,
			`select complete_sell_fail($1)`,
			actionID,
		)

		return err
	}); err != nil {
		return err
	}

	return nil
}

func (s *Store) ExecuteSell(ctx context.Context, actionID int, price float64) error {
	if err := s.Master.ExecTx(ctx, func(ctx context.Context, tx pgclient.DB) error {
		_, err := tx.Exec(ctx,
			`select complete_sell_success($1,$2::numeric)`,
			actionID,
			price,
		)

		return err
	}); err != nil {
		return err
	}

	return nil
}

func (s *Store) GetOrders(ctx context.Context, trader string, status ...string) ([]models.Order, error) {
	rows, err := s.Master.Query(ctx,
		`select id, trader_account, token_address, status, buy_amount, buy_amount_in_usd::numeric, sell_amount, sell_amount_in_usd::numeric, created_at, updated_at
			from "orders" where trader_account=$1 order by created_at desc`,
		trader,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []models.Order
	for rows.Next() {
		var o models.Order
		if scanErr := rows.Scan(
			&o.ID,
			&o.TraderAccount,
			&o.TokenAddress,
			&o.Status,
			&o.BuyAmount,
			&o.BuyAmountInUSD,
			&o.SellAmount,
			&o.SellAmountInUSD,
			&o.CreatedAt,
			&o.UpdatedAt,
		); scanErr != nil {
			err := mapPgError(scanErr)
			return nil, err
		}
		if len(status) != 0 && o.Status != status[0] {
			continue
		}
		orders = append(orders, o)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return orders, nil
}

func (s *Store) GetTraders(ctx context.Context) ([]string, error) {
	rows, err := s.Master.Query(ctx,
		`select distinct trader_account from "orders" WHERE status='OPENED'`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var traders []string
	for rows.Next() {
		var trader string
		if scanErr := rows.Scan(&trader); scanErr != nil {
			err := mapPgError(scanErr)
			return nil, err
		}
		traders = append(traders, trader)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return traders, nil
}

func (s *Store) GetTokens(ctx context.Context) ([]string, error) {
	rows, err := s.Master.Query(ctx,
		`select distinct token_address from "orders" WHERE status='OPENED'`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tokens []string
	for rows.Next() {
		var token string
		if scanErr := rows.Scan(&token); scanErr != nil {
			err := mapPgError(scanErr)
			return nil, err
		}
		tokens = append(tokens, token)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tokens, nil
}
