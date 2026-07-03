package routines

import (
	"fmt"
	"os"

	"github.com/davesaah/pggo/errpkg"
	"gopkg.in/yaml.v3"
)

type Routines struct {
	Functions  []string `yaml:"functions"`
	Procedures []string `yaml:"procedures"`
}

func ParseContract(file string) (*Routines, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, errpkg.NewTraceError("unable to read pggo contract", err)
	}

	var routines Routines

	err = yaml.Unmarshal(data, &routines)
	if err != nil {
		return nil, errpkg.NewTraceError("unable to parse pggo contract", err)
	}

	// check if contract is empty
	if len(routines.Functions) == 0 && len(routines.Procedures) == 0 {
		return nil, errpkg.NewTraceError(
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
