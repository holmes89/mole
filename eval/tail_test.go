package eval

import (
	"testing"
	"time"
)

func TestTailCall(t *testing.T) {
	tests := []struct{ src, want string }{
		{"fun loop n acc = if n = 0 then acc else loop (n - 1) (acc + 1); loop 1000000 0;", "1000000"},
		{"fun count n = if n = 0 then 0 else count (n - 1); count 1000000;", "0"},
		{"fun f n = n = 0 orelse f (n - 1); f 1000000;", "true"},
		{"fun g n = let val m = n - 1 in if m < 0 then 0 else g m end; g 1000000;", "0"},
		{"fun h n = (n; if n = 0 then 0 else h (n - 1)); h 1000000;", "0"},
	}
	for _, tc := range tests {
		start := time.Now()
		got, err := program(tc.src)
		if err != nil {
			t.Errorf("%s: %v", tc.src, err)
			continue
		}
		if got != tc.want {
			t.Errorf("%s = %s, want %s", tc.src, got, tc.want)
		}
		if d := time.Since(start); d > 5*time.Second {
			t.Errorf("%s took %v, want under 5s", tc.src, d)
		}
	}
}
