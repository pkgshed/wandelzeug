package jsnum

import (
	"math"
	"testing"
)

func TestFormatMatchesJavaScript(t *testing.T) {
	tests := []struct {
		number float64
		want   string
	}{
		{42, "42"},
		{-1, "-1"},
		{0, "0"},
		{math.Copysign(0, -1), "0"},
		{3.5, "3.5"},
		{0.30000000000000004, "0.30000000000000004"},
		{1e21, "1e+21"},
		{1.5e21, "1.5e+21"},
		{123456789012345680000, "123456789012345680000"},
		{1e-6, "0.000001"},
		{1e-7, "1e-7"},
		{1.25e-7, "1.25e-7"},
		{9007199254740993, "9007199254740992"},
		{1.2345678901234568e+29, "1.2345678901234568e+29"},
		{math.Inf(1), "Infinity"},
		{math.Inf(-1), "-Infinity"},
		{math.NaN(), "NaN"},
	}
	for _, test := range tests {
		if got := Format(test.number); got != test.want {
			t.Errorf("Format(%v) = %q, want %q", test.number, got, test.want)
		}
	}
}
