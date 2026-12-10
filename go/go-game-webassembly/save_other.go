//go:build !js

package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func bestFile() (string, error) {
	folder, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(folder, "slime-arena", "best.txt"), nil
}

func loadBest() int {
	name, err := bestFile()
	if err != nil {
		return 0
	}
	data, err := os.ReadFile(name)
	if err != nil {
		return 0 // the first game: there is no file yet
	}
	best, _ := strconv.Atoi(strings.TrimSpace(string(data)))
	return best
}

func saveBest(score int) {
	name, err := bestFile()
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return
	}
	os.WriteFile(name, []byte(strconv.Itoa(score)), 0o644)
}
