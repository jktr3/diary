package utils

import (
	"bytes"
	"text/tabwriter"
)

// GetUsageMessage returns a formatted usage message that adapts to different screen sizes
func GetUsageMessage() string {
	var buf bytes.Buffer
	w := tabwriter.NewWriter(&buf, 0, 0, 2, ' ', 0)

	buf.WriteString("Usage: diary [command] [options]\n\n")
	buf.WriteString("Commands:\n")
	w.Write([]byte("  diary new\tCreate a new diary entry\n"))
	w.Write([]byte("  diary search <keyword1> [keyword2] [...]\tSearch for diary entries (case-insensitive)\n"))
	w.Write([]byte("  \tMultiple keywords will match entries containing ALL keywords (AND logic)\n"))
	w.Write([]byte("  diary open <YYYY-MM-DD>\tOpen an existing diary entry by date in nano\n"))
	w.Flush()

	return buf.String()
}
