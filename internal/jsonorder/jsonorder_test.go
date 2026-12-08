package jsonorder_test

import (
	"strings"
	"testing"

	"github.com/Salman-js/skrub-export/internal/jsonorder"
)

func TestJSIntegerIndexKeyOrder(t *testing.T) {
	o := jsonorder.NewObject()
	o.Set("0_75", 1)
	o.Set("1_5", 2)
	o.Set("2", 3)
	o.Set("16", 4)
	raw, err := jsonorder.MarshalIndent(o, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got := string(raw)
	// JS JSON.stringify: integer-index keys first (2, 16), then insertion order for the rest.
	wantOrder := []string{`"2"`, `"16"`, `"0_75"`, `"1_5"`}
	pos := 0
	for _, key := range wantOrder {
		i := strings.Index(got[pos:], key)
		if i < 0 {
			t.Fatalf("missing key %s in %s", key, got)
		}
		pos += i + len(key)
	}
}
