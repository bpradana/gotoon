package gotoon

import (
	"math"
	"math/big"
	"strings"
	"testing"
	"time"
)

func TestMarshalPrimitiveRoot(t *testing.T) {
	doc, err := MarshalString("hello")
	if err != nil {
		t.Fatalf("MarshalString: %v", err)
	}
	if doc != "hello" {
		t.Fatalf("unexpected output %q", doc)
	}
}

func TestMarshalNormalization(t *testing.T) {
	payload := struct {
		Timestamp time.Time `toon:"timestamp"`
		NotANum   float64   `toon:"nan"`
		Big       *big.Int  `toon:"big"`
	}{
		Timestamp: time.Date(2025, 10, 31, 12, 0, 0, 0, time.UTC),
		NotANum:   math.NaN(),
		Big:       big.NewInt(0).Exp(big.NewInt(10), big.NewInt(6), nil),
	}

	doc, err := MarshalString(payload)
	if err != nil {
		t.Fatalf("MarshalString: %v", err)
	}

	lines := strings.Split(doc, "\n")
	if !containsLine(lines, "timestamp: \"2025-10-31T12:00:00Z\"") {
		t.Fatalf("timestamp line missing: %v", lines)
	}
	if !containsLine(lines, "nan: null") {
		t.Fatalf("NaN normalization missing: %v", lines)
	}
	if !containsLine(lines, "big: 1000000") {
		t.Fatalf("big int normalization missing: %v", lines)
	}
}

func TestMarshalLargeIntegerPrecision(t *testing.T) {
	payload := map[string]any{
		"safe":  int64(9007199254740991),
		"large": int64(9007199254740993),
		"huge":  big.NewInt(0).Exp(big.NewInt(10), big.NewInt(18), nil),
	}

	doc, err := MarshalString(payload)
	if err != nil {
		t.Fatalf("MarshalString: %v", err)
	}

	lines := strings.Split(doc, "\n")
	if !containsLine(lines, "safe: 9007199254740991") {
		t.Fatalf("safe integer should remain numeric: %v", lines)
	}
	if !containsLine(lines, "large: \"9007199254740993\"") {
		t.Fatalf("large integer should be quoted: %v", lines)
	}
	if !containsLine(lines, "huge: \"1000000000000000000\"") {
		t.Fatalf("huge integer should be quoted: %v", lines)
	}

	value, err := DecodeString(doc)
	if err != nil {
		t.Fatalf("DecodeString: %v", err)
	}
	root := value.(map[string]any)
	if root["large"] != "9007199254740993" {
		t.Fatalf("large integer decode mismatch: %#v", root["large"])
	}
	if root["huge"] != "1000000000000000000" {
		t.Fatalf("huge integer decode mismatch: %#v", root["huge"])
	}
}

func TestDecodeRootForms(t *testing.T) {
	value, err := DecodeString("42")
	if err != nil {
		t.Fatalf("DecodeString: %v", err)
	}
	if value.(float64) != 42 {
		t.Fatalf("expected 42, got %v", value)
	}

	arr, err := DecodeString("[2]: 1,2")
	if err != nil {
		t.Fatalf("DecodeString: %v", err)
	}
	slice := arr.([]any)
	if len(slice) != 2 || slice[0].(float64) != 1 || slice[1].(float64) != 2 {
		t.Fatalf("unexpected root array: %#v", slice)
	}
}

func TestDecodeStrictErrors(t *testing.T) {
	cases := []string{
		"items[2]: 1",                     // length mismatch
		"key:\n  child:\n   grand: value", // indentation not multiple of indentSize
		"items[1]:\n  - ready\n\n  - set", // blank line inside list
	}

	for _, doc := range cases {
		if _, err := DecodeString(doc); err == nil {
			t.Fatalf("expected strict error for %q", doc)
		}
	}
}

func TestDecodePermissive(t *testing.T) {
	doc := "items[2]: 1,2,3"
	if _, err := DecodeString(doc, WithStrictMode(false)); err != nil {
		t.Fatalf("permissive decode failed: %v", err)
	}
}
