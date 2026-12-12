package main

import "testing"

func TestPresets(t *testing.T) {
	if len(presets) < 2 {
		t.Fatal("short list")
	}
	for _, name := range presets {
		if name == "" {
			t.Fatal("empty name")
		}
	}
}
// 7nj4-9838
# 862t6a
