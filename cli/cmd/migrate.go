package cmd

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5" // PostgreSQL
	"github.com/golang-migrate/migrate/v4/source"
	_ "github.com/golang-migrate/migrate/v4/source/file" // migrations on disk
	"github.com/spf13/cobra"
)

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Run PostgreSQL migrations",
	Long: `Run the migrations of a directory with files such as

  000001_create_users.up.sql
  000001_create_users.down.sql

The database remembers the version in the table schema_migrations. Two runs at
the same time wait for each other. The address of the database comes from
DATABASE_URL, so that the password is not visible in the list of processes.`,
}

func init() {
	migrateCmd.PersistentFlags().String("dir", "migrations", "directory with the migrations")

	up := &cobra.Command{Use: "up", Short: "Apply pending migrations", Args: cobra.NoArgs, RunE: runMigrateUp}
	up.Flags().Int("steps", 0, "how many to apply (0 = all)")
	up.Flags().Bool("dry-run", false, "only list what is pending")

	down := &cobra.Command{Use: "down", Short: "Undo the latest migrations", Args: cobra.NoArgs, RunE: runMigrateDown}
	down.Flags().Int("steps", 1, "how many to undo")

	status := &cobra.Command{Use: "status", Short: "Show version and pending migrations", Args: cobra.NoArgs, RunE: runMigrateStatus}

	migrateCmd.AddCommand(up, down, status)
	rootCmd.AddCommand(migrateCmd)
}

func withMigrator(cmd *cobra.Command, use func(m *migrate.Migrate, dir string) error) error {
	dir, _ := cmd.Flags().GetString("dir")
	database := os.Getenv("DATABASE_URL")
	rest, ok := strings.CutPrefix(database, "postgres://")
	if !ok {
		rest, ok = strings.CutPrefix(database, "postgresql://")
	}
	if !ok {
		return errors.New("set DATABASE_URL to postgres://user:password@host:5432/database")
	}

	m, err := migrate.New("file://"+dir, "pgx5://"+rest)
	if err != nil {
		return err
	}
	defer func() { _, _ = m.Close() }()
	return use(m, dir)
}

// version returns 0 for a database without migrations.
func version(m *migrate.Migrate) (uint, error) {
	v, dirty, err := m.Version()
	if errors.Is(err, migrate.ErrNilVersion) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if dirty {
		return v, fmt.Errorf("migration %d stopped half way: repair the database by hand, "+
			"then set the version and dirty = false in schema_migrations", v)
	}
	return v, nil
}

// pending lists the migrations after the current version.
func pending(dir string, current uint) ([]string, error) {
	src, err := source.Open("file://" + dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = src.Close() }()

	var names []string
	for v, err := src.First(); ; v, err = src.Next(v) {
		if errors.Is(err, fs.ErrNotExist) {
			return names, nil
		}
		if err != nil {
			return nil, err
		}
		if v <= current {
			continue
		}
		body, name, err := src.ReadUp(v)
		if err != nil {
			return nil, err
		}
		_ = body.Close()
		names = append(names, fmt.Sprintf("%06d_%s", v, name))
	}
}

func printPending(out io.Writer, dir string, current uint, limit int) error {
	names, err := pending(dir, current)
	if err != nil {
		return err
	}
	if limit > 0 && limit < len(names) {
		names = names[:limit]
	}
	_, _ = fmt.Fprintf(out, "Version %d, %d pending\n", current, len(names))
	for _, name := range names {
		_, _ = fmt.Fprintln(out, "  "+name)
	}
	return nil
}

func runMigrateStatus(cmd *cobra.Command, _ []string) error {
	return withMigrator(cmd, func(m *migrate.Migrate, dir string) error {
		v, err := version(m)
		if err != nil {
			return err
		}
		return printPending(cmd.OutOrStdout(), dir, v, 0)
	})
}

func runMigrateUp(cmd *cobra.Command, _ []string) error {
	steps, _ := cmd.Flags().GetInt("steps")
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	if steps < 0 {
		return errors.New("--steps must not be negative")
	}
	return withMigrator(cmd, func(m *migrate.Migrate, dir string) error {
		v, err := version(m)
		if err != nil {
			return err
		}
		if err := printPending(cmd.OutOrStdout(), dir, v, steps); err != nil || dryRun {
			return err
		}
		if steps > 0 {
			err = m.Steps(steps)
		} else {
			err = m.Up()
		}
		return finish(cmd, m, err)
	})
}

func runMigrateDown(cmd *cobra.Command, _ []string) error {
	steps, _ := cmd.Flags().GetInt("steps")
	if steps < 1 {
		return errors.New("--steps must be at least 1")
	}
	return withMigrator(cmd, func(m *migrate.Migrate, _ string) error {
		if _, err := version(m); err != nil {
			return err
		}
		return finish(cmd, m, m.Steps(-steps))
	})
}

func finish(cmd *cobra.Command, m *migrate.Migrate, err error) error {
	var short migrate.ErrShortLimit
	if err != nil && !errors.Is(err, migrate.ErrNoChange) && !errors.Is(err, fs.ErrNotExist) && !errors.As(err, &short) {
		return err
	}
	v, err := version(m)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Database is at version %d\n", v)
	return nil
}
