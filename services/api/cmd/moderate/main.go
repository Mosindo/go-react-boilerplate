// Command moderate is a minimal moderation tool for operators.
//
//	go run ./cmd/moderate reports [-status open] [-limit 50]
//	go run ./cmd/moderate messages <reportId>   # latest messages between the two people of a report
//	go run ./cmd/moderate resolve <reportId> <reviewed|actioned|dismissed>
//	go run ./cmd/moderate restore <userId>      # make a hidden profile visible again, dismiss its open reports
//	go run ./cmd/moderate ban <userId>          # delete the account and refuse its email from now on
//	go run ./cmd/moderate unban <email>
//	go run ./cmd/moderate delete-user <userId>  # delete an account and its photos, without banning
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

	"example.com/api/internal/features/auth"
	"example.com/api/internal/features/safety"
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
	case "messages":
		requireArgs(args, 1)
		err = listMessages(ctx, pool, id(args[0]))
	case "resolve":
		requireArgs(args, 2)
		err = resolve(ctx, pool, args[0], args[1])
	case "restore":
		requireArgs(args, 1)
		err = safety.NewPGRepository(pool).Restore(ctx, id(args[0]))
	case "unban":
		requireArgs(args, 1)
		err = unban(ctx, pool, args[0])
	case "ban", "delete-user":
		requireArgs(args, 1)
		store, serr := storage.NewLocal(cfg.UploadDir)
		if serr != nil {
			log.Fatal(serr)
		}
		err = deleteUser(ctx, pool, store, id(args[0]), os.Args[1] == "ban")
	default:
		usage()
	}
	if err != nil {
		log.Fatal(err)
	}
}

func usage() {
	log.Fatal("usage: moderate reports [-status open] [-limit 50] | messages <reportId> | resolve <reportId> <reviewed|actioned|dismissed> | restore <userId> | ban <userId> | unban <email> | delete-user <userId>")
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

func listMessages(ctx context.Context, pool *pgxpool.Pool, reportID string) error {
	messages, err := safety.NewPGRepository(pool).ReportedMessages(ctx, reportID, 200)
	if err != nil {
		return err
	}
	if len(messages) == 0 {
		log.Print("no messages between these two people (or one of the accounts was deleted)")
	}
	for _, m := range messages {
		author := "reporter"
		if m.FromReported {
			author = "REPORTED"
		}
		fmt.Printf("%s  %s  %q\n", m.CreatedAt.Format(time.RFC3339), author, m.Body)
	}
	return nil
}

func unban(ctx context.Context, pool *pgxpool.Pool, rawEmail string) error {
	email, err := auth.NormalizeEmail(rawEmail)
	if err != nil {
		return err
	}
	found, err := auth.NewPGRepository(pool).UnbanEmail(ctx, email)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("this email is not banned")
	}
	log.Print("ok (email can sign up again)")
	return nil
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

func deleteUser(ctx context.Context, pool *pgxpool.Pool, store storage.Storage, userID string, ban bool) error {
	remove := auth.NewPGRepository(pool).DeleteUser
	if ban {
		remove = auth.NewPGRepository(pool).BanUser
	}
	deleted, err := remove(ctx, userID)
	if err != nil {
		return err
	}
	log.Print("ok (account deleted)")
	for _, k := range deleted.StorageKeys {
		if err := store.Delete(ctx, k); err != nil {
			log.Printf("could not delete file %s: %v", k, err)
		}
	}
	return nil
}
