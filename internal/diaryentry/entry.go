package diaryentry

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type DiaryEntry struct {
	Date string   `yaml:"date"`
	Tags []string `yaml:"tags"`
	Text string   `yaml:"text"`
}

func GetAllDiaryEntries(dir string) ([]DiaryEntry, error) {
	var entries []DiaryEntry

	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		data, err := os.ReadFile(fmt.Sprintf("%s/%s", dir, file.Name()))
		if err != nil {
			log.Printf("Error reading file %s: %v", file.Name(), err)
			continue
		}

		var entry DiaryEntry
		err = yaml.Unmarshal(data, &entry)
		if err != nil {
			log.Printf("Error unmarshaling file %s: %v", file.Name(), err)
			continue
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

func NewDiaryEntry(tags []string, text string) DiaryEntry {
	return DiaryEntry{
		Date: time.Now().Format(time.DateOnly),
		Tags: tags,
		Text: text,
	}
}

func (d DiaryEntry) MarshalYAML() (any, error) {
	tagNodes := make([]*yaml.Node, len(d.Tags))
	for i, tag := range d.Tags {
		tagNodes[i] = &yaml.Node{
			Kind:  yaml.ScalarNode,
			Value: tag,
		}
	}
	return &yaml.Node{
		Kind: yaml.MappingNode,
		Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Value: "date"},
			{Kind: yaml.ScalarNode, Value: d.Date},
			{Kind: yaml.ScalarNode, Value: "tags"},
			{Kind: yaml.SequenceNode, Content: tagNodes},
			{Kind: yaml.ScalarNode, Value: "text"},
			{
				Kind:  yaml.ScalarNode,
				Style: yaml.FoldedStyle,
				Value: d.Text,
			},
		},
	}, nil
}
