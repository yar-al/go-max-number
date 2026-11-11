package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	const size = 1_000

	values := generateRandomElements(size)
	if len(values) != size {
		t.Fatalf("generateRandomElements(%d) length = %d, want %d", size, len(values), size)
	}
	empty := generateRandomElements(0)
	if len(empty) != 0 {
		t.Fatalf("generateRandomElements(%d) length = %d, want %d", 0, len(empty), 0)
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  int
	}{
		{name: "empty", input: nil, want: 0},
		{name: "positive", input: []int{4, 8, 2, 9, 1}, want: 9},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.input); got != tt.want {
				t.Fatalf("maximum(%v) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name  string
		input []int
	}{
		{name: "below chunk count", input: generateRandomElements(2)},
		{name: "at chunk boundary", input: generateRandomElements(320)},
		{name: "not at chunk boundary", input: generateRandomElements(100)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := maximum(tt.input)
			if got := maxChunks(tt.input); got != want {
				t.Fatalf("maxChunks(%v) = %d, want %d", tt.input, got, want)
			}
		})
	}
}
