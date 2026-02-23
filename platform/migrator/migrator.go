package migrator

import (
	"database/sql"

	"github.com/HeyReyHR/app/platform/migrator/ch"
	"github.com/HeyReyHR/app/platform/migrator/pg"
)

func NewPgMigrator(db *sql.DB, migrationsDir string) *pg.Migrator {
	return pg.NewMigrator(db, migrationsDir)
}

func NewChMigrator(db *sql.DB, migrationsDir string) *ch.Migrator {
	return ch.NewMigrator(db, migrationsDir)
}
