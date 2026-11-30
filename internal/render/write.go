package render

import (
	"os"
	"strings"
)

// WriteFile writes data to path as the env file content.
func WriteFile(path string, data []byte) error {
	content := strings.ReplaceAll(string(data), "$", `\$`)
	return os.WriteFile(path, []byte(content), 0o600)
}
