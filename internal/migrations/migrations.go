package migrations

import (
	"embed"
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"

	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed *.up.sql
var upMigrations embed.FS

func Up(dsn string) error {
	source, err := iofs.New(upMigrations, ".")
	if err != nil {
		return fmt.Errorf("open embedded migrations: %w", err)
	}

	mig, err := migrate.NewWithSourceInstance("iofs", source, dsn)
	if err != nil {
		_ = source.Close()
		return fmt.Errorf("create migrator: %w", err)
	}
	defer mig.Close()

	if err := mig.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}

func Down(dsn string,
	path string,
	steps int) error {
	mig, err := migrate.New(
		path,
		dsn,
	)

	if err != nil {
		return fmt.Errorf("create migrator %w", err)
	}

	defer mig.Close()

	for i := 0; i < steps; i++ {
		err = mig.Down()
		if err != nil && !errors.Is(err, migrate.ErrNoChange) {
			return fmt.Errorf("apply migrations: %w", err)
		}
	}

	return nil
}

func Version(
	dsn string,
	path string,
) (version uint, dirty bool, err error) {
	mig, err := migrate.New(
		path,
		dsn,
	)

	if err != nil {
		return 0, false, fmt.Errorf("create migrator %w", err)
	}

	defer mig.Close()

	version, dirty, err = mig.Version()
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return 0, false, fmt.Errorf("apply migrations: %w", err)
	}

	return version, dirty, nil
}
