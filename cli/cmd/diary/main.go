package main

import (
	"os"

	"github.com/jktr3/diary/internal/commands"
	"github.com/jktr3/diary/internal/utils"
	log "github.com/sirupsen/logrus"
)

const (
	MinRequiredArgs       = 2 // Program name + command
	MinRequiredOpenArgs   = 3 // Program name + "open" + date
	MinRequiredSearchArgs = 3 // Program name + "search" + search terms
)

func main() {
	log.SetLevel(log.InfoLevel)

	if len(os.Args) < MinRequiredArgs {
		log.Info(utils.GetUsageMessage())
		return
	}

	command := os.Args[1]

	switch command {
	case "new":
		commands.New()
	case "open":
		commands.OpenCode()
	case "edit":
		if len(os.Args) < MinRequiredOpenArgs {
			log.Error("Please provide a date in YYYY-MM-DD format.")
			return
		}
		commands.Open(os.Args[2])
	case "search":
		if len(os.Args) < MinRequiredSearchArgs {
			log.Error("Please provide at least one search string.")
			return
		}
		commands.Search(os.Args[2:])
	default:
		log.Error("Unknown command: ", command)
		log.Info(utils.GetUsageMessage())
	}
}
