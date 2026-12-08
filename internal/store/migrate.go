package store

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
)

// Migrate() applies new files from the directory by name once
// pre-existing version in schema_migrations do not execute second time
func Migrate(db *DB, dir string) error {
	_context := context.Background()

	_, err := db.pool.Exec(_context, `
		create table if not exists schema_migrations (
			version text primary key,
			applied_at timestamptz not null default now()
		)`)
	if err != nil {
		return err
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("каталог миграций: %w", err)
	}

	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".sql" {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)

	appliedNow := 0

	for _, name := range names {
		var applied bool

		err := db.pool.QueryRow(
			_context,
			`select exists (select 1 from schema_migrations where version = $1)`,
			name,
		).Scan(&applied)

		if err != nil {
			return err
		}

		if applied {
			continue
		}

		body, err := os.ReadFile(filepath.Join(dir, name))

		if err != nil {
			return err
		}

		tx, err := db.pool.Begin(_context)
		if err != nil {
			return err
		}

		if _, err := tx.Exec(_context, string(body)); err != nil {
			_ = tx.Rollback(_context)
			return fmt.Errorf("миграция %s: %w", name, err)
		}

		if _, err := tx.Exec(
			_context,
			`insert into schema_migrations (version) values ($1)`,
			name,
		); err != nil {
			_ = tx.Rollback(_context)
			return fmt.Errorf("миграция %s: %w", name, err)
		}

		if err := tx.Commit(_context); err != nil {
			return fmt.Errorf("миграция %s: %w", name, err)
		}

		appliedNow++
		log.Printf("применена миграция %s", name)
	}

	if appliedNow == 0 {
		log.Printf("новые миграции не нужны")
	}

	return nil
}
