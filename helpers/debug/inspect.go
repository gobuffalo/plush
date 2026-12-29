package debug

import (
	"fmt"
)

// Inspect the interface using the `%+v` formatter
func Inspect(v any) string {
	return fmt.Sprintf("%+v", v)
}
