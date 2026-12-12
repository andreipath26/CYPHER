package engine

import (
	"fmt"
	"strconv"
	"strings"
)

const notebookPath = Home + "/Documents/Notes.txt"

func notebookCommand(s *State, a Action, args []string) (string, error) {
	if len(args) == 0 || len(args) == 1 && args[0] == "list" {
		_, ok := s.Files[notebookPath]
		if !ok {
			return "Notebook is empty. Add a note with: notebook add \"text\"", nil
		}
		read, err := Read(*s, notebookPath)
		if err != nil || read.Directory {
			return "", fmt.Errorf("notebook is inaccessible")
		}
		if strings.TrimSpace(read.Text) == "" {
			return "Notebook is empty. Add a note with: notebook add \"text\"", nil
		}
		lines := strings.Split(strings.TrimRight(read.Text, "\n"), "\n")
		for i, line := range lines {
			lines[i] = fmt.Sprintf("%d: %s", i+1, line)
		}
		return strings.Join(lines, "\n"), nil
	}

	if args[0] == "add" {
		if len(args) != 2 {
			return "", fmt.Errorf("usage: notebook add \"text\"")
		}
		text := notebookText(args[1])
		if text == "" || len(text) > 1024 {
			return "", fmt.Errorf("note must contain 1–1024 bytes of text")
		}
		return appendNotebookLine(s, a, "- "+text)
	}

	if args[0] == "link" {
		if len(args) != 3 || s.Investigation == nil {
			return "", fmt.Errorf("usage: notebook link <observed-source-id> \"text\" during an investigation")
		}
		source, ok := caseSource(s.Investigation, args[1], false)
		text := notebookText(args[2])
		if !ok || !s.Investigation.Reads[source.ID] || !checkArtifact(*s, source) {
			return "", fmt.Errorf("source link requires a record already read in the selected investigation")
		}
		if text == "" || len(text) > 1024 {
			return "", fmt.Errorf("note must contain 1–1024 bytes of text")
		}
		return appendNotebookLine(s, a, "- [source:"+source.ID+"] "+text)
	}

	if args[0] == "delete" {
		if len(args) != 3 || args[2] != "confirm" {
			return "", fmt.Errorf("usage: notebook delete <line-number> confirm")
		}
		index, err := strconv.Atoi(args[1])
		if err != nil || index < 1 {
			return "", fmt.Errorf("line number must be a positive integer")
		}
		lines, err := notebookLines(s)
		if err != nil {
			return "", err
		}
		if index > len(lines) {
			return "", fmt.Errorf("notebook line %d does not exist", index)
		}
		lines = append(lines[:index-1], lines[index:]...)
		if err := writeNotebook(s, a, strings.Join(lines, "\n")); err != nil {
			return "", err
		}
		return fmt.Sprintf("Deleted notebook line %d.", index), nil
	}

	if args[0] == "clear" {
		if len(args) != 2 || args[1] != "confirm" {
			return "", fmt.Errorf("usage: notebook clear confirm")
		}
		if err := writeNotebook(s, a, ""); err != nil {
			return "", err
		}
		return "Notebook cleared.", nil
	}

	return "", fmt.Errorf("invalid notebook command; type help")
}

func notebookText(text string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(text)), " ")
}

func notebookLines(s *State) ([]string, error) {
	_, ok := s.Files[notebookPath]
	if !ok {
		return nil, nil
	}
	read, err := Read(*s, notebookPath)
	if err != nil || read.Directory {
		return nil, fmt.Errorf("notebook is inaccessible")
	}
	lines := strings.Split(strings.TrimRight(read.Text, "\n"), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return nil, nil
	}
	return lines, nil
}

func appendNotebookLine(s *State, a Action, entry string) (string, error) {
	lines, err := notebookLines(s)
	if err != nil {
		return "", err
	}
	lines = append(lines, entry)
	contents := strings.Join(lines, "\n")
	if len(contents) > MaxFile {
		return "", fmt.Errorf("notebook reached its %d-byte limit", MaxFile)
	}
	if err := writeNotebook(s, a, contents); err != nil {
		return "", err
	}
	return "Notebook entry saved.", nil
}

func writeNotebook(s *State, a Action, contents string) error {
	kind := "file.write"
	if _, exists := s.Files[notebookPath]; !exists {
		kind = "file.create"
	}
	_, err := apply(s, Action{ID: a.ID, Expected: a.Expected, Kind: kind, Path: notebookPath, Text: contents})
	return err
}
