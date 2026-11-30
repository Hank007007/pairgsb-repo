package policy

// Effect is the outcome declared by a policy statement.
type Effect string

const (
	Allow Effect = "Allow"
	Deny  Effect = "Deny"
)

// Policy is one loaded policy document.
type Policy struct {
	ID         string
	Version    string
	Statements []Statement
}

// Statement is a single statement inside a policy.
type Statement struct {
	Index        int
	ID           string
	Effect       Effect
	Actions      []string
	NotActions   []string
	Resources    []string
	NotResources []string
	Condition    ConditionBlock
}

// ConditionBlock maps an operator name to condition keys and their policy
// values.
type ConditionBlock map[string]map[string][]string

// Context is the request context: condition key to one or more values.
type Context map[string][]string

// Values returns the values recorded for key and whether the key was
// present at all.
func (c Context) Values(key string) ([]string, bool) {
	v, ok := c[key]
	return v, ok
}
