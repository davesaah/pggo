package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
)

func NewDBConnection(ctx context.Context) (*pgx.Conn, *TraceError) {
	dburl := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?search_path=%s",
		os.Getenv("PG_USER"), os.Getenv("PG_PASSWORD"), os.Getenv("PG_HOST"),
		os.Getenv("PG_PORT"), os.Getenv("PG_DATABASE"), os.Getenv("PG_SCHEMA"),
	)

	conn, err := pgx.Connect(ctx, dburl)
	if err != nil {
		return nil, NewTraceError("unable to connect to database", err)
	}

	return conn, nil
}
