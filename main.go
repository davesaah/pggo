package main

import (
	"context"
	"fmt"
	"os"
)

func main() {
	ctx := context.Background()
	conn, err := NewDBConnection(ctx)
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
	defer conn.Close(ctx)
}
