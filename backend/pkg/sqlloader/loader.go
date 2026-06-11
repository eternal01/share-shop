package sqlloader

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// LoadSQLDir parses all .sql files under dir and returns a map[name]sql
// The SQL file format supports named queries using the marker: -- name: key
func LoadSQLDir(dir string) (map[string]string, error) {
	queries := make(map[string]string)

	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil {
		return nil, err
	}

	for _, f := range files {
		if err := loadSQLFile(f, queries); err != nil {
			return nil, err
		}
	}

	return queries, nil
}

func loadSQLFile(path string, queries map[string]string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	reader := bufio.NewReader(f)
	var curName string
	var curLines []string

	for {
		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			return err
		}

		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "-- name:") {
			// flush previous
			if curName != "" {
				queries[curName] = strings.TrimSpace(strings.Join(curLines, ""))
			}
			// start new
			curName = strings.TrimSpace(strings.TrimPrefix(trimmed, "-- name:"))
			curLines = curLines[:0]
		} else {
			if curName != "" {
				curLines = append(curLines, line)
			}
		}

		if err == io.EOF {
			break
		}
	}

	if curName != "" {
		queries[curName] = strings.TrimSpace(strings.Join(curLines, ""))
	}

	return nil
}
