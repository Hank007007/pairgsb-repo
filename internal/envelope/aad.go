package envelope

import (
	"strconv"
	"strings"
)

// BuildAAD returns the additional authenticated data that binds sealed blobs
// to the identity (tenant, path, version) they were sealed under.
func BuildAAD(tenant, path string, version int) []byte {
	return []byte(tenant + path + strconv.Itoa(version))
}

// splitFields divides a plaintext envelope into its components and returns them
// in order, so callers can address them by position.
func splitFields(plain string) []string {
	return strings.Fields(plain)
}
