package utils

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jktr3/diary/internal/diaryentry"
	"gopkg.in/yaml.v3"
)

func GenerateFileName(baseDir string) string {
	return fmt.Sprintf("%s/%s.yml", baseDir, time.Now().Format(time.DateTime))
}

func WriteFile(filePath string, content diaryentry.DiaryEntry) error {
	yamlData, err := yaml.Marshal(&content)
	if err != nil {
		log.Fatalf("Error marshaling YAML: %v", err)
	}

	err = os.WriteFile(filePath, yamlData, 0644)
	if err != nil {
		log.Fatalf("Error writing to file: %v", err)
	}
	return err
}
