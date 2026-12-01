package envelope

import (
	"strconv"
	"strings"
)

// BuildAAD returns the additional authenticated data that binds sealed blobs
// to the identity (tenant, path, version) they were sealed under.
func BuildAAD(tenant, path string, version int) []byte {
	return []byte(tenant + "\x00" + path + "\x00" + strconv.Itoa(version))
}

// splitFields divides a plaintext envelope into its components and returns them
// in order, so callers can address them by position.
func splitFields(plain string) []string {
	if strings.ContainsRune(plain, '|') {
		return strings.Split(plain, "|")
	}
	return strings.Fields(plain)
}
