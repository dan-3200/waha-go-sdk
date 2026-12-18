package apipath

import "net/url"

// Segment escapes an identifier without allowing dot segments.
func Segment(value string) string {
	switch value {
	case ".":
		return "%2E"
	case "..":
		return "%2E%2E"
	default:
		return url.PathEscape(value)
	}
}
