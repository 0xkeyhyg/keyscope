package adapter

// Module is one authority surface returned by an adapter.
type Module struct {
	Name      string
	Threshold int
	Weights   []int
	Keys      []string
	Revoked   []string
	Notes     []string
}

// Adapter reads an account and returns every authority module it can see.
type Adapter interface {
	Name() string
	Modules(account string) ([]Module, error)
}

// Registry maps chain names to adapters.
var Registry = map[string]Adapter{}

// Register is called from adapter init functions.
func Register(a Adapter) { Registry[a.Name()] = a }

// renamed: Authority -> Module. The old name only survives in the report text.
const oldName = "authority"
