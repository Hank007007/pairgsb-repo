package upload

// Default quota values applied when a tenant has no override.
const (
	DefaultParts    = 32
	DefaultPartSize = int64(64 << 20)
	DefaultTotal    = int64(256 << 20)
)

// Override holds per-tenant quota values. A zero field inherits the
// corresponding default.
type Override struct {
	Parts    int
	PartSize int64
	Total    int64
}

// Limits is the quota configuration: service defaults plus per-tenant
// overrides keyed by tenant identifier.
type Limits struct {
	Tenants map[string]Override
}

// Resolved is the quota that applies to one request.
type Resolved struct {
	MaxParts    int
	MaxPartSize int64
	MaxTotal    int64
}

// For resolves the quota for tenant, inheriting defaults field by field.
func (l Limits) For(tenant string) Resolved {
	r := Resolved{
		MaxParts:    DefaultParts,
		MaxPartSize: DefaultPartSize,
		MaxTotal:    DefaultTotal,
	}
	if o, ok := l.Tenants[tenant]; ok {
		if o.Parts > 0 {
			r.MaxParts = o.Parts
		}
		if o.PartSize > 0 {
			r.MaxPartSize = o.PartSize
		}
		if o.Total > 0 {
			r.MaxTotal = o.Total
		}
	}
	return r
}
