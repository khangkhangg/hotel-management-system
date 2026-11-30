package db

import (
	"context"
	"io/fs"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" driver for goose
	"github.com/pressly/goose/v3"

	"hotelpms/api/migrations"
)

// Migrate applies every pending migration. url must connect as the role that owns the tables.
func Migrate(ctx context.Context, url string) error {
	return MigrateFS(ctx, url, migrations.FS)
}

// MigrateFS is Migrate with the migration files given by the caller.
func MigrateFS(ctx context.Context, url string, fsys fs.FS) error {
	sqlDB, err := goose.OpenDBWithDriver("pgx", url)
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	goose.SetBaseFS(fsys)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	// Two builds number their files apart (long stay 03xx, meals 04xx), so a lower number can arrive later.
	return goose.UpContext(ctx, sqlDB, ".", goose.WithAllowMissing())
}
