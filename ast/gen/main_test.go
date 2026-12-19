package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stubbedev/php-parser-go/token"
)

func TestNodesAreGeneratedFromTheSchema(t *testing.T) {
	want, err := Generate(schemaFile)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(token.TextParentDir, outputPath))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Error(errOutOfDate)
	}
}
