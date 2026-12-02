package helper

import (
	"strings"
	"unicode"
)

const defaultFileName = "untitled"

// SanitizeFileName turns a Google Drive title into a safe file name: spaces
// (and other whitespace) become "_", path separators, characters reserved on
// common file systems and control characters are removed, and leading dots
// are dropped so that the file is not hidden.
func SanitizeFileName(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case unicode.IsSpace(r):
			b.WriteRune('_')
		case unicode.IsControl(r):
		case strings.ContainsRune(`/\:*?"<>|`, r):
		default:
			b.WriteRune(r)
		}
	}

	sanitized := strings.TrimLeft(b.String(), ".")
	if sanitized == "" {
		return defaultFileName
	}
	return sanitized
}
