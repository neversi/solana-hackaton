package postgresql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/model"

	"github.com/jackc/pgx/v5/pgconn"
)

// GetProxies get all proxies
func (s *Store) GetProxies(ctx context.Context, consumer, provider string) ([]*model.Proxy, error) {
	const fn = "GetProxies"

	const query = `
		SELECT id,
		       addr,
		       consumer,
		       max_connections_per_host,
		       default_ban_duration,
		       provider
		FROM proxy
		WHERE consumer = $1 AND provider = $2`

	rows, err := s.query(ctx, query, s.Master, consumer, provider)
	if err != nil {
		var pgErr *pgconn.PgError
		if ok := errors.As(err, &pgErr); ok {
			// Обработка специфических ошибок PostgreSQL
			if pgErr.Code == "42P01" { // Таблица не существует
				s.logger.Error(ctx, "specific psql error", "err", err.Error())

				return nil, nil
			}
		}
		return nil, fmt.Errorf("%s: %w", fn, err)
	}
	defer rows.Close()

	var proxies []*model.Proxy
	for rows.Next() {
		proxy := &model.Proxy{}
		proxyUrl := ""

		err = rows.Scan(
			&proxy.ID,
			&proxyUrl,
			&proxy.Consumer,
			&proxy.MaxConnsPerHost,
			&proxy.DefaultBanDuration,
			&proxy.Provider,
		)
		if err != nil {
			return nil, fmt.Errorf("%s : %w", fn, err)
		}

		u, err := url.Parse(proxyUrl)
		if err != nil {
			return nil, fmt.Errorf("%s : %w", fn, err)
		}
		proxy.Addr = u.Host
		proxy.Username = u.User.Username()
		proxy.Password, _ = u.User.Password()

		proxies = append(proxies, proxy)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s : %w", fn, err)
	}

	return proxies, nil
}

// GetHoldingsLAT gets the holdings last active timestamp for a wallet address
func (s *Store) GetHoldingsLAT(ctx context.Context, walletAddr string) (int64, error) {
	const fn = "GetHoldingsLAT"

	const query = `
		SELECT holdings_lat
		FROM last_active_timestamp
		WHERE wallet_addr = $1`

	var holdingsLat int64
	err := s.queryRow(ctx, query, s.Master, walletAddr).Scan(&holdingsLat)
	if err != nil {
		var pgErr *pgconn.PgError
		if ok := errors.As(err, &pgErr); ok {
			if pgErr.Code == "42P01" { // Table doesn't exist
				s.logger.Error(ctx, "LAT table doesn't exist", "err", err.Error())
				return 0, nil
			}
		}

		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("%s: %w", fn, err)
	}

	return holdingsLat, nil
}

// UpsertHoldingsLAT inserts or updates the holdings last active timestamp for a wallet address
func (s *Store) UpsertHoldingsLAT(ctx context.Context, walletAddr string, holdingsLat int64) error {
	const fn = "UpsertHoldingsLAT"

	const query = `
		INSERT INTO last_active_timestamp (wallet_addr, holdings_lat, activity_lat)
		VALUES ($1, $2, 0)
		ON CONFLICT (wallet_addr)
		DO UPDATE SET holdings_lat = EXCLUDED.holdings_lat`

	_, err := s.exec(ctx, query, s.Master, walletAddr, holdingsLat)
	if err != nil {
		return fmt.Errorf("%s: %w", fn, err)
	}

	return nil
}

// GetActivityLAT gets the activity last active timestamp for a wallet address
func (s *Store) GetActivityLAT(ctx context.Context, walletAddr string) (int64, error) {
	const fn = "GetActivityLAT"

	const query = `
		SELECT activity_lat
		FROM last_active_timestamp
		WHERE wallet_addr = $1`

	var activityLat int64
	err := s.queryRow(ctx, query, s.Master, walletAddr).Scan(&activityLat)
	if err != nil {
		var pgErr *pgconn.PgError
		if ok := errors.As(err, &pgErr); ok {
			if pgErr.Code == "42P01" { // Table doesn't exist
				s.logger.Error(ctx, "LAT table doesn't exist", "err", err.Error())
				return 0, nil
			}
		}

		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("%s: %w", fn, err)
	}

	return activityLat, nil
}

// UpsertActivityLAT inserts or updates the activity last active timestamp for a wallet address
func (s *Store) UpsertActivityLAT(ctx context.Context, walletAddr string, activityLat int64) error {
	const fn = "UpsertActivityLAT"

	const query = `
		INSERT INTO last_active_timestamp (wallet_addr, holdings_lat, activity_lat)
		VALUES ($1, 0, $2)
		ON CONFLICT (wallet_addr)
		DO UPDATE SET activity_lat = EXCLUDED.activity_lat`

	_, err := s.exec(ctx, query, s.Master, walletAddr, activityLat)
	if err != nil {
		return fmt.Errorf("%s: %w", fn, err)
	}

	return nil
}
