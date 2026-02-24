package main

import (
	"testing"
)

func TestCalculate(t *testing.T) {
	tests := []struct {
		a, b     float64
		op       string
		want     float64
		wantErr  bool
	}{
		{2, 3, "+", 5, false},
		{10, 4, "-", 6, false},
		{3, 4, "*", 12, false},
		{10, 2, "/", 5, false},
		{1, 0, "/", 0, true},
		{1, 1, "%", 0, true},
	}

	for _, tc := range tests {
		got, err := calculate(tc.a, tc.op, tc.b)
		if tc.wantErr {
			if err == nil {
				t.Errorf("calculate(%v, %q, %v): expected error, got nil", tc.a, tc.op, tc.b)
			}
			continue
		}
		if err != nil {
			t.Errorf("calculate(%v, %q, %v): unexpected error: %v", tc.a, tc.op, tc.b, err)
			continue
		}
		if got != tc.want {
			t.Errorf("calculate(%v, %q, %v) = %v, want %v", tc.a, tc.op, tc.b, got, tc.want)
		}
	}
}
