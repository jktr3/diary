package diaryentry

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type DiaryEntry struct {
	Date string
	Text string
}

func GetAllDiaryEntries(dir string) ([]DiaryEntry, error) {
	var entries []DiaryEntry

	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".txt") {
			continue
		}

		data, err := os.ReadFile(fmt.Sprintf("%s/%s", dir, file.Name()))
		if err != nil {
			log.Printf("Error reading file %s: %v", file.Name(), err)
			continue
		}

		dateStr := strings.TrimSuffix(file.Name(), filepath.Ext(file.Name()))
		entry := DiaryEntry{
			Date: dateStr,
			Text: string(data),
		}

		entries = append(entries, entry)
	}

	return entries, nil
}

func SearchDiaryEntries(entries []DiaryEntry, searchStrings []string) []DiaryEntry {
	var matchingEntries []DiaryEntry
	for _, entry := range entries {
		entryTextLower := strings.ToLower(entry.Text)
		allMatch := true
		for _, searchString := range searchStrings {
			searchStringLower := strings.ToLower(searchString)
			if !strings.Contains(entryTextLower, searchStringLower) {
				allMatch = false
				break
			}
		}

		if allMatch {
			matchingEntries = append(matchingEntries, entry)
		}
	}
	return matchingEntries
}

func NewDiaryEntry(text string) DiaryEntry {
	return DiaryEntry{
		Date: time.Now().Format(time.DateOnly),
		Text: text,
	}
}
