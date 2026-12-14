package postgres_test

import (
	"context"
	"flag"
	"fmt"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/rrudakov/lessons-planner/internal/db"
	"github.com/rrudakov/lessons-planner/internal/space"
	"github.com/rrudakov/lessons-planner/internal/student"

	"github.com/pressly/goose/v3"

	"github.com/testcontainers/testcontainers-go"
	pg "github.com/testcontainers/testcontainers-go/modules/postgres"
)

const defaultTimeZone = "Europe/Amsterdam"

var dbPool *pgxpool.Pool

func run(m *testing.M) int {
	flag.Parse()

	if testing.Short() {
		return m.Run()
	}

	ctx := context.Background()

	ctr, err := pg.Run(
		ctx,
		"postgres:18",
		pg.BasicWaitStrategies(),
	)

	defer func() {
		if terminateErr := testcontainers.TerminateContainer(ctr); terminateErr != nil {
			fmt.Fprintf(os.Stderr, "failed to terminate container: %s\n", terminateErr)
		}
	}()

	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to start container: %s\n", err)
		return 1
	}

	// Get connection string
	connStr, err := ctr.ConnectionString(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "unable to retrieve DB connection string from container: %s\n", err)
		return 1
	}

	// Create and store connection pool globally
	dbPool, err = pgxpool.New(ctx, connStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "unable to create DB connection pool: %s\n", err)
		return 1
	}
	defer dbPool.Close()

	// Run migrations.
	migrationsFS := os.DirFS("../../migrations")
	sqlDB := stdlib.OpenDBFromPool(dbPool)
	defer func() {
		if dbCloseErr := sqlDB.Close(); dbCloseErr != nil {
			fmt.Fprintf(os.Stderr, "failed to close SQL DB wrapper: %s\n", dbCloseErr)
		}
	}()

	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrationsFS)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create goose provider: %s\n", err)
		return 1
	}

	if _, err := provider.Up(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "failed to run goose migrations: %s\n", err)
		return 1
	}

	// Run tests
	return m.Run()
}

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func rollbackOnlyTx(t *testing.T) db.DBTX {
	t.Helper()

	if testing.Short() {
		t.Skip("short mode, container is not started, skip the test")
	}

	ctx := t.Context()
	tx, err := dbPool.Begin(ctx)
	if err != nil {
		t.Fatalf("unable to start db transaction: %v", err)
	}

	t.Cleanup(func() {
		if err := tx.Rollback(context.WithoutCancel(ctx)); err != nil {
			t.Errorf("error rolling back test transaction: %v", err)
		}
	})

	return tx
}

func addSpace(t *testing.T, tx db.DBTX, name string) space.Space {
	t.Helper()

	q := db.New(tx)
	spc, err := q.CreateSpace(t.Context(), db.CreateSpaceParams{
		DisplayName: name,
		TimeZone:    defaultTimeZone,
	})
	if err != nil {
		t.Fatalf("error creating a test space: %v", err)
	}
	return space.Space{
		ID:          spc.ID,
		DisplayName: spc.DisplayName,
	}
}

func addStudent(
	t *testing.T,
	tx db.DBTX,
	spaceID int64,
	firstName string,
	lastName string,
) student.Student {
	t.Helper()

	q := db.New(tx)
	s, err := q.CreateStudent(t.Context(), db.CreateStudentParams{
		SpaceID:   spaceID,
		FirstName: firstName,
		LastName:  lastName,
	})
	if err != nil {
		t.Fatalf("error creating a test student: %v", err)
	}
	return student.Student{
		ID:        s.ID,
		FirstName: s.FirstName,
		LastName:  s.LastName,
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
	}
}
