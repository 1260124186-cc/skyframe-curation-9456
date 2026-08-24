package domain

import (
	"fmt"
	"sort"
	"strings"
)

var canonicalFilters = map[string]string{
	"B":    "blue",
	"G":    "green",
	"R":    "red",
	"HA":   "hydrogen-alpha",
	"OIII": "oxygen-iii",
}

func NormalizeFilter(value string) (string, error) {
	key := strings.ToUpper(strings.TrimSpace(value))
	if _, ok := canonicalFilters[key]; !ok {
		return "", fmt.Errorf("filter %q: %w", value, ErrInvalidInput)
	}
	return key, nil
}

func FilterDisplayName(value string) string {
	key := strings.ToUpper(strings.TrimSpace(value))
	if name, ok := canonicalFilters[key]; ok {
		return name
	}
	return "unknown"
}

func KnownFilters() []string {
	result := make([]string, 0, len(canonicalFilters))
	for filter := range canonicalFilters {
		result = append(result, filter)
	}
	sort.Strings(result)
	return result
}

func IsKnownFilter(value string) bool {
	_, err := NormalizeFilter(value)
	return err == nil
}
