// SPDX-License-Identifier: Elastic-2.0

package db

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	ai "github.com/ostendorf-cloud/ai-go"
)

// Install runs the three migration histories as the owner and refreshes the
// grants even when no history changed. activateAccounts also moves the users
// of a version before the shared accounts.
func Install(ctx context.Context, url, role string, activateAccounts bool, logger *slog.Logger, opts ...Option) error {
	pool, err := Connect(ctx, url, opts...)
	if err != nil {
		return err
	}
	defer pool.Close()
	// Serialize the library's separate goose history across migration jobs.
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("acquire installation lock connection: %w", err)
	}
	// Closing the dedicated session releases the lock. A transaction spanning
	// goose would prevent concurrent index builds from finishing.
	lock := conn.Hijack()
	defer func() { _ = lock.Close(context.WithoutCancel(ctx)) }()

	if _, err := lock.Exec(ctx, "SELECT pg_advisory_lock(21887,1)"); err != nil {
		return fmt.Errorf("lock installation: %w", err)
	}
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return checkRole(ctx, tx, role) }); err != nil {
		return err
	}
	if err := Migrate(ctx, url, logger, opts...); err != nil {
		return err
	}
	if err := migrateModels(ctx, url); err != nil {
		return err
	}
	if err := migrateAccounts(ctx, url); err != nil {
		return err
	}
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := checkRole(ctx, tx, role); err != nil {
			return err
		}
		return grantRuntime(ctx, tx, role)
	}); err != nil {
		return err
	}
	return activate(ctx, pool, role, activateAccounts, logger)
}

func migrateModels(ctx context.Context, url string) error {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return fmt.Errorf("open migration pool: %w", err)
	}
	defer pool.Close()
	if err := ai.Migrate(ctx, pool); err != nil {
		return fmt.Errorf("migrate model storage: %w", err)
	}
	return nil
}

// CheckRuntime also rejects an owner URL supplied to serve by mistake.
func CheckRuntime(ctx context.Context, pool *pgxpool.Pool) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return checkRole(ctx, tx, nil) })
}

func checkRole(ctx context.Context, tx pgx.Tx, role any) error {
	var ok bool
	err := tx.QueryRow(ctx, checkLogin, role).Scan(&ok)
	if err != nil {
		return fmt.Errorf("check runtime login: %w", err)
	}
	if !ok {
		if role == nil {
			return errors.New("serve requires a restricted database login")
		}
		return errors.New("API_DATABASE_RUNTIME_ROLE must name a separate restricted login")
	}
	return nil
}

func grantRuntime(ctx context.Context, tx pgx.Tx, role string) error {
	if _, err := tx.Exec(ctx, "SELECT set_config('alert_board.runtime_role',$1,true)", role); err != nil {
		return fmt.Errorf("set runtime login: %w", err)
	}
	if _, err := tx.Exec(ctx, grants); err != nil {
		return fmt.Errorf("grant runtime access: %w", err)
	}
	return nil
}

//go:embed check_login.sql
var checkLogin string

//go:embed connections.sql
var connections string

//go:embed grants.sql
var grants string
