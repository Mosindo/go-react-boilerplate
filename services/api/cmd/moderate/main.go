// Command moderate is a minimal moderation tool for operators.
//
//	go run ./cmd/moderate reports [-status open] [-limit 50]
//	go run ./cmd/moderate resolve <reportId> <reviewed|actioned|dismissed>
//	go run ./cmd/moderate restore <userId>      # make a hidden profile visible again
//	go run ./cmd/moderate delete-user <userId>  # delete an account and its photos
//
// Profiles reported by 3 distinct members are hidden automatically; use
// "restore" after review if the reports were unfounded.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"example.com/api/internal/platform/config"
	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/storage"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 {
		usage()
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	pool, err := db.ConnectWithRetry(ctx, cfg.DatabaseURL, 10*time.Second, time.Second)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	args := os.Args[2:]
	switch os.Args[1] {
	case "reports":
		fs := flag.NewFlagSet("reports", flag.ExitOnError)
		status := fs.String("status", "open", "open|reviewed|actioned|dismissed|all")
		limit := fs.Int("limit", 50, "maximum rows")
		_ = fs.Parse(args)
		err = listReports(ctx, pool, *status, *limit)
	case "resolve":
		requireArgs(args, 2)
		err = resolve(ctx, pool, args[0], args[1])
	case "restore":
		requireArgs(args, 1)
		err = exec(ctx, pool, `UPDATE profiles SET moderation_hidden_at = NULL, updated_at = NOW() WHERE user_id = $1`, id(args[0]))
	case "delete-user":
		requireArgs(args, 1)
		store, serr := storage.NewLocal(cfg.UploadDir)
		if serr != nil {
			log.Fatal(serr)
		}
		err = deleteUser(ctx, pool, store, id(args[0]))
	default:
		usage()
	}
	if err != nil {
		log.Fatal(err)
	}
}

func usage() {
	log.Fatal("usage: moderate reports [-status open] [-limit 50] | resolve <reportId> <reviewed|actioned|dismissed> | restore <userId> | delete-user <userId>")
}

func requireArgs(args []string, n int) {
	if len(args) != n {
		usage()
	}
}

func id(raw string) string {
	v := strings.ToLower(strings.TrimSpace(raw))
	if !httpx.IsUUID(v) {
		log.Fatalf("invalid id %q", raw)
	}
	return v
}

func listReports(ctx context.Context, pool *pgxpool.Pool, status string, limit int) error {
	rows, err := pool.Query(ctx, `
		SELECT r.id, r.created_at, r.status, r.reason, r.details,
		       COALESCE(ru.email, '(deleted)'), COALESCE(tu.email, '(deleted)'), COALESCE(tp.first_name, ''),
		       COALESCE(r.reported_id::text, ''),
		       (SELECT count(*) FROM reports o WHERE o.reported_id = r.reported_id AND o.status = 'open'),
		       COALESCE(tp.moderation_hidden_at IS NOT NULL, FALSE)
		FROM reports r
		LEFT JOIN users ru ON ru.id = r.reporter_id
		LEFT JOIN users tu ON tu.id = r.reported_id
		LEFT JOIN profiles tp ON tp.user_id = r.reported_id
		WHERE $1 = 'all' OR r.status = $1
		ORDER BY r.created_at DESC
		LIMIT $2
	`, status, limit)
	if err != nil {
		return err
	}
	defer rows.Close()
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "REPORT\tDATE\tSTATUS\tREASON\tREPORTED (ID / EMAIL / NAME)\tOPEN\tHELD\tREPORTER\tDETAILS")
	for rows.Next() {
		var (
			reportID, st, reason, details, reporter, reported, name, reportedID string
			at                                                                  time.Time
			open                                                                int
			held                                                                bool
		)
		if err := rows.Scan(&reportID, &at, &st, &reason, &details, &reporter, &reported, &name, &reportedID, &open, &held); err != nil {
			return err
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s %s %s\t%d\t%t\t%s\t%q\n", reportID, at.Format(time.RFC3339), st, reason, reportedID, reported, name, open, held, reporter, details)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return w.Flush()
}

func resolve(ctx context.Context, pool *pgxpool.Pool, reportID, status string) error {
	switch status {
	case "reviewed", "actioned", "dismissed":
	default:
		return fmt.Errorf("invalid status %q", status)
	}
	return exec(ctx, pool, `UPDATE reports SET status = $2, reviewed_at = NOW() WHERE id = $1`, id(reportID), status)
}

func exec(ctx context.Context, pool *pgxpool.Pool, sql string, args ...any) error {
	tag, err := pool.Exec(ctx, sql, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("nothing updated: check the id")
	}
	log.Printf("ok (%d row)", tag.RowsAffected())
	return nil
}

func deleteUser(ctx context.Context, pool *pgxpool.Pool, store storage.Storage, userID string) error {
	rows, err := pool.Query(ctx, `SELECT storage_key FROM photos WHERE user_id = $1`, userID)
	if err != nil {
		return err
	}
	var keys []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			rows.Close()
			return err
		}
		keys = append(keys, k)
	}
	rows.Close()
	if err := exec(ctx, pool, `DELETE FROM users WHERE id = $1`, userID); err != nil {
		return err
	}
	for _, k := range keys {
		if err := store.Delete(ctx, k); err != nil {
			log.Printf("could not delete file %s: %v", k, err)
		}
	}
	return nil
}
