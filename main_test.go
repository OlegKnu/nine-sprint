package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	if _, err := generateRandomElements(0); err == nil {
		t.Error("expected error for size=0, got nil")
	}

	data, err := generateRandomElements(10)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if len(data) != 10 {
		t.Errorf("expected slice length 10, got %d", len(data))
	}
}

func TestMaximum(t *testing.T) {
	if _, err := maximum([]int{}); err == nil {
		t.Error("expected error for empty slice, got nil")
	}

	if _, err := maximum([]int{-1, -5, -10}); err == nil {
		t.Error("expected error for negative slice, got nil")
	}

	val, err := maximum([]int{42})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if val != 42 {
		t.Errorf("expected 42, got %d", val)
	}

	val, err = maximum([]int{1, 5, 9, 3, 7})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if val != 9 {
		t.Errorf("expected 9, got %d", val)
	}
}

func TestMaxChunks(t *testing.T) {
	if _, err := maxChunks([]int{}); err == nil {
		t.Error("expected error for empty slice, got nil")
	}

	if _, err := maxChunks([]int{-3, -6, -1}); err == nil {
		t.Error("expected error for negative slice, got nil")
	}

	val, err := maxChunks([]int{77})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if val != 77 {
		t.Errorf("expected 77, got %d", val)
	}

	data := []int{4, 15, 2, 30, 18, 7, 25, 9}
	val1, err1 := maximum(data)
	val2, err2 := maxChunks(data)

	if err1 != nil || err2 != nil {
		t.Errorf("unexpected errors: %v, %v", err1, err2)
	}
	if val1 != val2 {
		t.Errorf("expected same max from both funcs, got %d and %d", val1, val2)
	}
}
