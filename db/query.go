package db

import (
	"context"

	"github.com/davesaah/pggo/routines"
	"github.com/jackc/pgx/v5"
)

const getFunctionsMetaDataSQL = `
SELECT
    n.nspname AS schema,
    p.proname AS function,
    pg_get_function_arguments(p.oid) AS args,
    pg_get_function_result(p.oid) AS returns
FROM pg_proc p
JOIN pg_namespace n ON n.oid = p.pronamespace
WHERE p.proname = ANY($1);
`

func GetFunctionsMetaData(
	ctx context.Context,
	db *pgx.Conn,
	functions []string,
) ([]routines.FunctionSignature, error) {

	rows, err := db.Query(ctx, getFunctionsMetaDataSQL, functions)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []routines.FunctionSignature

	for rows.Next() {
		var f routines.FunctionSignature

		err := rows.Scan(
			&f.Schema,
			&f.Name,
			&f.Args,
			&f.Returns,
		)
		if err != nil {
			return nil, err
		}

		out = append(out, f)
	}

	return out, rows.Err()
}
