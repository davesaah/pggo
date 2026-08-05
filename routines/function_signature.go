package routines

type FunctionSignature struct {
	Schema  string
	Name    string
	Args    string
	Returns string
}

type Field struct {
	Name    string
	RawType string // "citext", "uuid", etc
	GoType  string // resolved later
}

type Return struct {
	Kind    string  // "void", "scalar", "table", "setof"
	RawType string  // "fatch.currencies", "citext", etc
	Fields  []Field // only for TABLE / composite
}

type Function struct {
	Schema  string
	Name    string
	Args    []Field
	Returns Return
}

func NewFunction(sig FunctionSignature) (*Function, error) {}
