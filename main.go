package main

import (
	"context"
	"fmt"
	"os"

	"github.com/davesaah/pggo/db"
	"github.com/davesaah/pggo/routines"
)

func main() {
	ctx := context.Background()
	conn, err := db.NewDBConnection(ctx)
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
	defer conn.Close(ctx)

	cwd, cwdErr := os.Getwd()
	if cwdErr != nil {
		fmt.Println(cwdErr.Error())
		os.Exit(1)
	}

	filePath := cwd + "/" + "pggo.yaml"

	storedRoutines, err := routines.ParseContract(filePath)
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	functions, err := db.GetFunctionsMetaData(ctx, conn, storedRoutines.Functions)
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	// display function metadata
	for _, f := range functions {
		fmt.Printf("%s.%s(%s) -> %s\n",
			f.Schema, f.Name, f.Args, f.Returns,
		)
	}
}
