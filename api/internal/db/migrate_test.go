package db_test

import (
	"context"
	"testing"
	"testing/fstest"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/db/testdb"
)

func TestMigrateAppliesALowerVersionAfterAHigherOne(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	url := testdb.MigratorURL(pool)
	table := func(name string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte("-- +goose Up\ncreate table " + name + " (id int);\n")}
	}
	later := fstest.MapFS{"9003_later.sql": table("late_a")}
	if err := db.MigrateFS(ctx, url, later); err != nil {
		t.Fatal(err)
	}
	later["9002_earlier.sql"] = table("late_b")
	if err := db.MigrateFS(ctx, url, later); err != nil {
		t.Fatal(err)
	}
	var found bool
	if err := pool.QueryRow(ctx, `select to_regclass('late_b') is not null`).Scan(&found); err != nil || !found {
		t.Fatalf("the 9002 table is missing: %v %v", found, err)
	}
}
