package commands

import (
	"os"
	"os/exec"

	"github.com/jktr3/diary/internal/diaryentry"
	"github.com/jktr3/diary/internal/utils"
	log "github.com/sirupsen/logrus"
)

const (
	DiaryDir   = "/Users/jack/git/diary/entries"
	ProjectDir = "/Users/jack/git/diary"
)

// openEditor opens the specified file in nano editor
func openEditor(fileName string) error {
	cmd := exec.Command("nano", fileName)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// openCode opens the diary directory in VS Code
func openCode() error {
	cmd := exec.Command("code", ProjectDir)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// New creates a new diary entry and opens it in the editor
func New() {
	fName := utils.GenerateFileName(DiaryDir)

	// Check if file already exists
	if _, err := os.Stat(fName); err == nil {
		log.Errorf("Diary entry already exists for today: %s", fName)
		os.Exit(1)
	}

	entry := diaryentry.NewDiaryEntry("Sample diary entry text.")
	err := utils.WriteFile(fName, entry)
	if err != nil {
		log.Fatalf("Error creating new diary entry: %v", err)
	}
	log.Infof("Creating new diary entry for %s", fName)

	if err := openEditor(fName); err != nil {
		log.Errorf("Failed to open editor: %v", err)
	}
}

func OpenCode() {
	if err := openCode(); err != nil {
		log.Errorf("Failed to open editor: %v", err)
	}
}

// Open opens an existing diary entry for the specified date
func Open(date string) {
	fName := utils.GenerateFileNameFromDate(DiaryDir, date)

	// Check if file exists
	if _, err := os.Stat(fName); os.IsNotExist(err) {
		log.Errorf("No diary entry exists for date: %s", date)
		os.Exit(1)
	}

	if err := openEditor(fName); err != nil {
		log.Errorf("Failed to open editor: %v", err)
	}
}

// Search searches diary entries for the given search strings
func Search(searchStrings []string) {
	entries, err := diaryentry.GetAllDiaryEntries(DiaryDir)
	if err != nil {
		log.Fatalf("Error retrieving diary entries: %v", err)
	}

	log.Infof("Searching for entries matching ALL of: %v", searchStrings)

	matchingEntries := diaryentry.SearchDiaryEntries(entries, searchStrings)
	if len(matchingEntries) == 0 {
		log.Infof("No entries found matching ALL of: %v", searchStrings)
		return
	}

	log.Infof("Found %d entries matching ALL of: %v", len(matchingEntries), searchStrings)
	for _, entry := range matchingEntries {
		log.Infof("Entry Date: %s\nContent:\n%s\n", entry.Date, entry.Text)
	}
}
