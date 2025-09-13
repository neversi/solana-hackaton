// Package clickhouse implements a ClickHouse client.
package clickhouse

import (
	"context"
	"fmt"

	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

// Config is the configuration for the ClickHouse client.
type Config struct {
	Host     string
	Port     int
	Database string
	Username string
	Password string
	Protocol int
}

// Client is a ClickHouse client.
type Client struct {
	logger scratchLogger.Logger
	db     driver.Conn
}

// NewClient creates a new ClickHouse client.
//
// It takes a logger and a configuration.
// If the configuration is invalid or the connection to the ClickHouse server fails,
// it returns an error.
//
// Otherwise, it returns a new Client.
func NewClient(ctx context.Context, logger scratchLogger.Logger, config *Config) (*Client, error) {
	db, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{fmt.Sprintf("%s:%d", config.Host, config.Port)},
		Auth: clickhouse.Auth{
			Database: config.Database,
			Username: config.Username,
			Password: config.Password,
		},
		Protocol: clickhouse.Protocol(config.Protocol),
	})

	if err != nil {
		return nil, err
	}

	if err = db.Ping(ctx); err != nil {
		return nil, err
	}

	return &Client{
		logger: logger,
		db:     db,
	}, nil
}

// Close closes the database connection.
//
// It returns an error if closing the connection fails.
func (c *Client) Close() error {
	return c.db.Close()
}

// Exec executes a query on the database.
func (c *Client) Exec(ctx context.Context, query string, args ...any) error {
	return c.db.Exec(ctx, query, args...)
}

// QueryRow executes a queryRow on the database.
func (c *Client) QueryRow(ctx context.Context, query string, args ...any) driver.Row {
	return c.db.QueryRow(ctx, query, args...)
}

// PrepareBatch prepare batch
func (c *Client) PrepareBatch(ctx context.Context, query string, opts ...driver.PrepareBatchOption) (driver.Batch, error) {
	return c.db.PrepareBatch(ctx, query, opts...)
}

// Query executes a query on the database.
func (c *Client) Query(ctx context.Context, query string, args ...any) (driver.Rows, error) {
	return c.db.Query(ctx, query, args...)
}
