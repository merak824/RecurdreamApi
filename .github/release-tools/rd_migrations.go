// Only for the ephemeral PostgreSQL service in RD release CI. No production DSN is accepted.
// Compile from each revision's backend/cmd directory to use that revision's migration runner.
package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/repository"
	_ "github.com/lib/pq"
)

const columns = `SELECT table_name, column_name, udt_name, is_nullable, column_default IS NOT NULL AS has_default
FROM information_schema.columns WHERE table_schema = 'public'`

// In addition to re-running the previous migrator, catch dropped or retyped columns,
// tightened nullability and new required columns that would break previous writers.
const incompatible = `WITH now_cols AS (` + columns + `)
SELECT count(*) FROM rd_check.old_cols o FULL JOIN now_cols n USING (table_name, column_name)
WHERE (o.column_name IS NOT NULL AND
    (n.column_name IS NULL OR o.udt_name <> n.udt_name OR
      (o.is_nullable = 'YES' AND n.is_nullable = 'NO') OR
      (o.has_default AND NOT n.has_default AND n.is_nullable = 'NO')))
OR (o.column_name IS NULL AND n.is_nullable = 'NO' AND NOT n.has_default AND
    EXISTS (SELECT 1 FROM rd_check.old_cols t WHERE t.table_name = n.table_name))`

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func connect(name string) *sql.DB {
	db, err := sql.Open("postgres", "postgres://rd:rd@127.0.0.1:5432/"+name+"?sslmode=disable")
	must(err)
	return db
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("expected a CI migration stage")
	}
	stage := os.Args[1]
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	db := connect("rd_test")
	defer db.Close()
	if stage == "fresh" {
		_, err := db.ExecContext(ctx, "CREATE DATABASE rd_clean")
		must(err)
		fresh := connect("rd_clean")
		defer fresh.Close()
		must(repository.ApplyMigrations(ctx, fresh))
		return
	}
	must(repository.ApplyMigrations(ctx, db))
	switch stage {
	case "baseline":
		_, err := db.ExecContext(ctx, "CREATE SCHEMA rd_check; CREATE TABLE rd_check.old_cols AS "+columns)
		must(err)
	case "upgrade", "rollback":
		var diff int
		must(db.QueryRowContext(ctx, incompatible).Scan(&diff))
		if diff != 0 {
			// Only confirmed incompatibilities pause retries. Other errors remain retryable.
			log.Printf("%d potentially incompatible schema changes", diff)
			os.Exit(42)
		}
	default:
		log.Fatal("unknown migration stage")
	}
}
