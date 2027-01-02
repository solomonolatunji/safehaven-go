// Package util provides pure helper utilities for phone normalization, transfers, and strings.
package util

import "strings"

func NormalizeNGPhone(phone string) string {
	raw := strings.TrimSpace(phone)
	if raw == "" {
		return ""
	}
	var b strings.Builder
	for i, r := range raw {
		if (r == '+' && i == 0) || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	cleaned := b.String()
	switch {
	case cleaned == "":
		return ""
	case strings.HasPrefix(cleaned, "+234"):
		return cleaned
	case strings.HasPrefix(cleaned, "234") && len(cleaned) >= 13:
		return "+" + cleaned
	case strings.HasPrefix(cleaned, "0") && len(cleaned) == 11:
		return "+234" + cleaned[1:]
	case len(cleaned) == 10:
		return "+234" + cleaned
	case strings.HasPrefix(cleaned, "+"):
		return cleaned
	default:
		return raw
	}
}
