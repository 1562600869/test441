package filewalker

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

var supportedExts = map[string]bool{
	".go":   true,
	".py":   true,
	".js":   true,
	".jsx":  true,
	".ts":   true,
	".tsx":  true,
}

type FileInfo struct {
	Path string
	Ext  string
}

func WalkFiles(root string, ignorePatterns []string) ([]FileInfo, error) {
	var files []FileInfo

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			if isIgnored(path, ignorePatterns, root) {
				return filepath.SkipDir
			}
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if !supportedExts[ext] {
			return nil
		}

		if isIgnored(path, ignorePatterns, root) {
			return nil
		}

		files = append(files, FileInfo{Path: path, Ext: ext})
		return nil
	})

	return files, err
}

func LoadIgnorePatterns(ignoreFile string, srcDir string) ([]string, error) {
	var patterns []string

	pathsToTry := []string{
		ignoreFile,
		filepath.Join(srcDir, ignoreFile),
		filepath.Join(srcDir, ".dupignore"),
	}

	for _, p := range pathsToTry {
		file, err := os.Open(p)
		if err != nil {
			continue
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			patterns = append(patterns, line)
		}
		return patterns, scanner.Err()
	}

	return patterns, nil
}

func isIgnored(path string, patterns []string, root string) bool {
	relPath, err := filepath.Rel(root, path)
	if err != nil {
		relPath = path
	}
	relPath = filepath.ToSlash(relPath)

	base := filepath.Base(path)

	for _, pattern := range patterns {
		pattern = strings.TrimSpace(pattern)
		if pattern == "" {
			continue
		}

		matched, err := filepath.Match(pattern, relPath)
		if err == nil && matched {
			return true
		}

		matched, err = filepath.Match(pattern, base)
		if err == nil && matched {
			return true
		}

		if strings.Contains(relPath, pattern) {
			return true
		}
	}

	return false
}
