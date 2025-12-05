package utils

const (
	UsageMessage = `Usage: diary [command] [options]

Commands:
  diary new                                    Create a new diary entry
  diary search <keyword1> [keyword2] [...]    Search for diary entries (case-insensitive)
                                               Multiple keywords will match entries containing ALL keywords (AND logic)
  diary open                                   Open the diary project in VSCode for editing`
)
