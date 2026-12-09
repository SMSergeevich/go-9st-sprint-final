package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name    string
		size    int
		wantLen int
	}{
		{"zero size", 0, 0},
		{"negative size", -5, 0},
		{"positive size", 10, 10},
		{"large size", 1000, 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			if len(got) != tt.wantLen {
				t.Errorf("generateRandomElements(%d) length = %d, want %d", tt.size, len(got), tt.wantLen)
			}
			for i, v := range got {
				if v <= 0 {
					t.Errorf("generateRandomElements(%d) element %d = %d, want > 0", tt.size, i, v)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"empty", []int{}, 0},                                       // ← можно оставить
		{"single element", []int{42}, 42},                           // ← "single_element"  это чисто стилистическая правка которую можно внести
		{"multiple elements max at start", []int{10, 5, 2, 1}, 10},  // ← "max_at_start"     для того что бы при выводе в логах надпись была короче
		{"multiple elements max at middle", []int{5, 10, 2, 1}, 10}, // ← "max_at_middle"    и выглядела аккуратнее
		{"multiple elements max at end", []int{5, 2, 1, 10}, 10},    // ← "max_at_end"
		{"all same", []int{7, 7, 7, 7}, 7},                          // ← "all_same"
		{"negative numbers", []int{-5, -2, -10}, -2},                // ← "negative_numbers"
		{"mixed positive and negative", []int{-5, 0, 3, -1}, 3},     // ← "mixed_positive_negative"
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"empty", []int{}, 0},
		{"single_element", []int{42}, 42},
		{"less_than_chunks", []int{1, 2, 3, 4, 5}, 5},
		{"exactly_chunks", []int{1, 2, 3, 4, 5, 6, 7, 8}, 8},
		{"more_than_chunks_divisible", []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}, 16},
		{"more_than_chunks_not_divisible", []int{5, 1, 8, 3, 9, 2, 7, 4, 6, 10}, 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxChunks(tt.data); got != tt.want {
				t.Errorf("maxChunks(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}
func TestMaxChunksConsistency(t *testing.T) {
	// Проверим, что maxChunks и maximum дают одинаковый результат на больших случайных данных.
	data := generateRandomElements(10000)
	want := maximum(data)
	got := maxChunks(data)
	if got != want {
		t.Errorf("maxChunks() = %d, maximum() = %d, want equal", got, want)
	}
}
