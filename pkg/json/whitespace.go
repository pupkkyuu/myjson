package json

import "strings"

const jsonWhitespace = " \t\r\n"

// IsBlank reports whether source contains only JSON whitespace or is empty.
// JSON whitespace consists of space, tab, carriage return, and line feed.
func IsBlank(source string) bool {
	return strings.Trim(source, jsonWhitespace) == ""
}
