package catalog

import "fmt"

func formatID(value uint64) string { return fmt.Sprintf("%06d", value) }
