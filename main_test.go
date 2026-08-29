package main

import (
	"testing"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	result := generateRandomElements(10)
	if len(result) != 10 {
		t.Errorf("длина = %d, ожидалось 10", len(result))
	}

	for i, val := range result {
		if val <= 0 {
			t.Errorf("generateRandomElements(10)[%d] = %d, ожидалось положительное число", i, val)
		}
	}

	result = generateRandomElements(0)
	if result != nil {
		t.Errorf("generateRandomElements(0) = %v, ожидался nil", result)
	}

	result = generateRandomElements(-5)
	if result != nil {
		t.Errorf("generateRandomElements(-5) = %v, ожидался nil", result)
	}
}
func TestMaximum(t *testing.T) {
	if max := maximum([]int{}); max != 0 {
		t.Errorf("maximum([]int{}) = %d, ожидалось 0", max)
	}

	if max := maximum([]int{42}); max != 42 {
		t.Errorf("maximum([]int{42}) = %d, ожидалось 42", max)
	}

	if max := maximum([]int{1, 5, 3, 9, 2}); max != 9 {
		t.Errorf("maximum([]int{1,5,3,9,2}) = %d, ожидалось 9", max)
	}
}
func TestMaxChuncks(t *testing.T) {
	if max := maxChunks([]int{}); max != 0 {
		t.Errorf("maxChunks([]int{}) = %d, ожидалось 0", max)
	}

	if max := maxChunks([]int{42}); max != 42 {
		t.Errorf("maxChunks([]int{42}) = %d, ожидалось 42", max)
	}

	data := []int{1, 5, 3, 9, 2, 7, 4, 8, 6, 10}
	if max1 := maximum(data); max1 != maxChunks(data) {
		t.Errorf("maximum(%v) = %d, maxChunks(%v) = %d, ожидалось равенство", data, max1, data, maxChunks(data))
	}
}
