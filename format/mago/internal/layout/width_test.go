package layout

import (
	"encoding/json"
	"os"
	"testing"
)

const (
	widthCases = "testdata/width.json"
	errWidth   = "%q has the width %d and not %v"
)

// TestWidth has texts with the width that the crate unicode-width gives.
func TestWidth(t *testing.T) {
	data, err := os.ReadFile(widthCases)
	if err != nil {
		t.Fatal(err)
	}
	var cases [][2]any
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		text := c[0].(string)
		if got := Width(text); float64(got) != c[1] {
			t.Errorf(errWidth, text, got, c[1])
		}
	}
}
