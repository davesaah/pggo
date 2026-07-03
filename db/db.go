package db

import (
	"context"
	"fmt"
	"os"

	"github.com/davesaah/pggo/errpkg"
	"github.com/jackc/pgx/v5"
)

func NewDBConnection(ctx context.Context) (*pgx.Conn, error) {
	dburl := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s",
		os.Getenv("PG_USER"), os.Getenv("PG_PASSWORD"), os.Getenv("PG_HOST"),
		os.Getenv("PG_PORT"), os.Getenv("PG_DATABASE"),
	)

	conn, err := pgx.Connect(ctx, dburl)
	if err != nil {
		return nil, errpkg.NewTraceError("unable to connect to database", err)
	}

	return conn, nil
}
