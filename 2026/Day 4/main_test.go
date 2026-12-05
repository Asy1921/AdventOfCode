package main

import "testing"

func TestMinimumInstructions(t *testing.T) {
	tests := map[string]int{
		"rgbrgbrgbr": 3,
		"?rv":        2,
		"o??v???y":   5,
		"??bg?v??":   4,
		"??b?????":   1,
		"???":        1,
	}

	for barcode, want := range tests {
		if got := minimumInstructions(barcode); got != want {
			t.Errorf("minimumInstructions(%q) = %d, want %d", barcode, got, want)
		}
	}
}

func TestPartTwoExample(t *testing.T) {
	lines := []string{
		"rro??",
		"?g",
		"?g???",
		"??r?????",
		"??g?",
		"??",
		"yy?v?o",
		"???v",
		"b?g??",
		"?y??v?or",
		"????r?o",
		"??",
		"?????",
		"?r??v?r",
	}

	barcode := joinBarcodes(lines)
	if got, want := minimumInstructions(barcode), 16; got != want {
		t.Errorf("minimumInstructions(concatenated barcode) = %d, want %d", got, want)
	}
}
