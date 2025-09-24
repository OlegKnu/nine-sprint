package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	if got := generateRandomElements(0); got != nil && len(got) != 0 {
		t.Errorf("generateRandomElements(0) = %v, ожидается пустой слайс", got)
	}

	size := 5
	got := generateRandomElements(size)
	if len(got) != size {
		t.Errorf("generateRandomElements(%d) = длина %d, ожидается %d", size, len(got), size)
	}

	for i, v := range got {
		if v <= 0 {
			t.Errorf("Элемент %d = %d, ожидается > 0", i, v)
		}
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{"пустой слайс", []int{}, 0},
		{"один элемент", []int{42}, 42},
		{"несколько положительных", []int{1, 3, 2, 5, 4}, 5},
		{"отрицательные числа", []int{-5, -2, -9, -1}, -1},
		{"смешанные числа", []int{-10, 0, 10, 7}, 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.input)
			if got != tt.expected {
				t.Errorf("maximum() = %v, ожидается %v", got, tt.expected)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	nums := []int{1, 5, 2, 9, 7, 3, 8, 4}
	got := maxChunks(nums)
	if got != 9 {
		t.Errorf("maxChunks() = %v, ожидается 9", got)
	}

	if got := maxChunks([]int{}); got != 0 {
		t.Errorf("maxChunks() = %v для пустого слайса, ожидается 0", got)
	}

	small := []int{3, 7, 2}
	if got := maxChunks(small); got != 7 {
		t.Errorf("maxChunks() = %v для маленького слайса, ожидается 7", got)
	}
}
