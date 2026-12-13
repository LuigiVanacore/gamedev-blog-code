// Command build makes the folder dist, ready to be uploaded.
//
//	go run ./build
package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const dist = "dist"

func main() {
	if err := build(); err != nil {
		log.Fatal(err)
	}
}

func build() error {
	if err := os.MkdirAll(dist, 0o755); err != nil {
		return err
	}
	wasm := filepath.Join(dist, "game.wasm")
	compile := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", wasm, ".")
	compile.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	compile.Stderr = os.Stderr
	if err := compile.Run(); err != nil {
		return err
	}

	// wasm_exec.js must come from the same Go that compiled the game.
	root, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return err
	}
	support := filepath.Join(strings.TrimSpace(string(root)), "lib", "wasm", "wasm_exec.js")
	for from, to := range map[string]string{support: "wasm_exec.js", "web/index.html": "index.html"} {
		data, err := os.ReadFile(from)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dist, to), data, 0o644); err != nil {
			return err
		}
	}

	info, err := os.Stat(wasm)
	if err != nil {
		return err
	}
	fmt.Printf("%s: %.1f MB\n", wasm, float64(info.Size())/1e6)
	return nil
}
