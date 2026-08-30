package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	result := generateRandomElements(10)
	assert.Equal(t, 10, len(result), "длина должна быть 10")

	for _, val := range result {
		assert.Greater(t, val, 0, "число должно быть положительным")
	}

	result = generateRandomElements(0)
	assert.Nil(t, result, "должен быть nil")

	result = generateRandomElements(-5)
	assert.Nil(t, result, "должен быть nil")
}
func TestMaximum(t *testing.T) {
	assert.Equal(t, 0, maximum([]int{}), "пустой слайс должен вернуть 0")

	assert.Equal(t, 42, maximum([]int{42}), "один элемент должен вернуть его значение")

	assert.Equal(t, 9, maximum([]int{1, 5, 3, 9, 2}), "максимум должен быть 9")

	assert.Equal(t, -1, maximum([]int{-5, -10, -1, -9, -2}), "максимум должен быть -1")
}
func TestMaxChuncks(t *testing.T) {
	assert.Equal(t, 0, maxChunks([]int{}), "пустой слайс должен вернуть 0")

	assert.Equal(t, 42, maxChunks([]int{42}), "один элемент должен вернуть его значение")

	assert.Equal(t, 9, maxChunks([]int{1, 5, 3, 9, 2}), "максимум должен быть 9")

	assert.Equal(t, 7, maxChunks([]int{1, 2, 3, 4, 5, 6, 7}), "максимум должен быть 7")
}
