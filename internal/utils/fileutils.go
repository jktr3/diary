package utils

import (
	"fmt"
	"os"
	"time"

	"github.com/jktr3/diary/internal/diaryentry"
)

func GenerateFileName(baseDir string) string {
	return fmt.Sprintf("%s/%s.txt", baseDir, time.Now().Format(time.DateOnly))
}

func GenerateFileNameFromDate(baseDir string, date string) string {
	return fmt.Sprintf("%s/%s.txt", baseDir, date)
}

func WriteFile(filePath string, content diaryentry.DiaryEntry) error {
	err := os.WriteFile(filePath, []byte(content.Text), 0644)
	if err != nil {
		return fmt.Errorf("error writing to file: %v", err)
	}
	return nil
}
