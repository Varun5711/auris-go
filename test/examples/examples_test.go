// Package examples_test runs every example, and keeps the README's the same as the file it names.
package examples_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestExamples(t *testing.T) {
	all, err := filepath.Glob("../../examples/*")
	if err != nil || len(all) == 0 {
		t.Fatalf("%d examples, %v", len(all), err)
	}
	for _, dir := range all {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			t.Parallel()
			want, err := os.ReadFile(filepath.Join("testdata", filepath.Base(dir)+".txt"))
			if err != nil {
				t.Fatal(err)
			}
			got, err := exec.CommandContext(t.Context(), "go", "run", dir).Output()
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != string(want) {
				t.Errorf("it says\n%s\nwant\n%s", got, want)
			}
		})
	}
}

// What the README shows is the example that runs, word for word.
func TestReadmeExample(t *testing.T) {
	code, err := os.ReadFile("../../examples/quickstart/main.go")
	if err != nil {
		t.Fatal(err)
	}
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, body, _ := strings.Cut(string(code), "package main")
	if body == "" || !strings.Contains(string(readme), "```go\npackage main"+body+"```") {
		t.Error("the README's example isn't examples/quickstart/main.go any more: copy it over")
	}
}
