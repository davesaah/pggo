package main

import (
	"context"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Routines struct {
	Functions  []string `yaml:"functions"`
	Procedures []string `yaml:"procedures"`
}

func main() {
	ctx := context.Background()
	conn, err := NewDBConnection(ctx)
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
	defer conn.Close(ctx)

	storedRoutines, err := parseStoredRoutines()
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	fmt.Printf("%+v\n", storedRoutines)
}

func parseStoredRoutines() (*Routines, *TraceError) {
	data, err := os.ReadFile("pggo.yaml")
	if err != nil {
		return nil, NewTraceError("unable to read pggo contract", err)
	}

	var routines Routines

	err = yaml.Unmarshal(data, &routines)
	if err != nil {
		return nil, NewTraceError("unable to parse pggo contract", err)
	}

	// check if contract is empty
	if len(routines.Functions) == 0 && len(routines.Procedures) == 0 {
		return nil, NewTraceError(
			"pggo contract is empty",
			fmt.Errorf(
				"expected YAML format (at least one function or procedure):\n"+
					"functions:\n"+
					"  - get_user_by_id\n"+
					"  - get_all_currencies\n"+
					"  - create_user\n\n"+
					"procedures:\n"+
					"  - transfer_funds\n\n"+
					"received: functions: %+v, procedures: %+v",
				routines.Functions,
				routines.Procedures,
			),
		)
	}

	return &routines, nil
}
