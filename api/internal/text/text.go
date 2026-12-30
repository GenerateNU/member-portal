package text

import "strings"

// Humanize turns a snake_case name into words, for example "edit_roles" into "Edit roles".
func Humanize(name string) string {
	if name == "" {
		return ""
	}
	words := strings.ReplaceAll(name, "_", " ")
	return strings.ToUpper(words[:1]) + words[1:]
}
