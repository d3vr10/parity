package logscan

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// SensitiveLogKeys must not appear as structured log attribute keys in pilot services.
var SensitiveLogKeys = []string{
	"username", "display_name", "bio", "body", "user_low", "user_high", "message",
}

var logLine = regexp.MustCompile(`\b(slog\.(Info|Error|Warn|Debug|Log)|\.Log\.(Info|Error|Warn|Debug))\(`)

var keyPattern = regexp.MustCompile(`"([a-z_]+)"\s*[,:]`)

// ScanGoFile returns violations in structured log calls.
func ScanGoFile(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var violations []string
	sc := bufio.NewScanner(f)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := sc.Text()
		if !logLine.MatchString(line) {
			continue
		}
		for _, m := range keyPattern.FindAllStringSubmatch(line, -1) {
			key := m[1]
			for _, bad := range SensitiveLogKeys {
				if key == bad {
					violations = append(violations, path+":"+strconv.Itoa(lineNo)+": key "+key)
				}
			}
		}
	}
	return violations, sc.Err()
}

// ScanTree walks root for .go files and returns all violations.
func ScanTree(root string) ([]string, error) {
	var all []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || filepath.Ext(path) != ".go" {
			return nil
		}
		if strings.Contains(path, "/gen/") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		v, err := ScanGoFile(path)
		if err != nil {
			return err
		}
		all = append(all, v...)
		return nil
	})
	return all, err
}
