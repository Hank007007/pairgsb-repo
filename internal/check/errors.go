package check

import "fmt"

func errUnknownType(t string) error {
	return fmt.Errorf("check: unknown object type %q", t)
}

func errUnknownPermission(t, p string) error {
	return fmt.Errorf("check: type %q has no permission %q", t, p)
}
