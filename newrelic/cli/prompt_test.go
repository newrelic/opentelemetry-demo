package main

import "testing"

func TestMaskValue(t *testing.T) {
	cases := []struct {
		name  string
		value string
		want  string
	}{
		{"empty", "", colorDim + "not set" + colorReset},
		{"short values are fully hidden", "abcdefgh", "****"},
		{"long values keep the last four", "NRAK-ABCDEFGHIJKL", "****IJKL"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := maskValue(tc.value); got != tc.want {
				t.Errorf("maskValue(%q) = %q, want %q", tc.value, got, tc.want)
			}
		})
	}
}
