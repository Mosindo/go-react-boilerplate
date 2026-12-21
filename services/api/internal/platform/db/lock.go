package db

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// LockUserPair takes a transaction-scoped advisory lock on an unordered pair
// of users. Everything that creates or ends a relation between two people
// (swipe, match, block, report) goes through it, so those never interleave.
func LockUserPair(ctx context.Context, tx pgx.Tx, x, y string) error {
	if y < x {
		x, y = y, x
	}
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, x+":"+y)
	return err
}
