package utils

const (
	UsageMessage = `Usage: diary [command] [options]

Commands:
  diary new                                    Create a new diary entry
  diary search <keyword1> [keyword2] [...]    Search for diary entries (case-insensitive)
                                               Multiple keywords will match entries containing ALL keywords (AND logic)
  diary open <YYYY-MM-DD>                      Open an existing diary entry by date in nano`
)
