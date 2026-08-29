package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	// ваш код здесь
	if size <= 0 {
		return nil
	}
	slice := make([]int, size)
	for i := 0; i < size; i++ {
		slice[i] = rand.Intn(size*10) + 1
	}
	return slice
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}
	if len(data) == 1 {
		return data[0]
	}
	var max int
	for _, i := range data {
		if i > max {
			max = i
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}
	if len(data) == 1 {
		return data[0]
	}
	if CHUNKS <= 0 {
		return 0
	}
	var wg sync.WaitGroup
	maxVal := make([]int, CHUNKS)
	chunkSliceLen := len(data) / CHUNKS

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSliceLen
		end := start + chunkSliceLen
		if i == CHUNKS-1 || end > len(data) {
			end = len(data)
		}
		wg.Add(1)
		go func(chunkSlice []int, i int) {
			defer wg.Done()
			if len(chunkSlice) == 0 {
				return
			}
			chunkMax := chunkSlice[0]
			for _, val := range chunkSlice {
				if val > chunkMax {
					chunkMax = val
				}
			}
			maxVal[i] = chunkMax
		}(data[start:end], i)
	}
	wg.Wait()
	max := maxVal[0]
	for _, val := range maxVal {
		if val > max {
			max = val
		}
	}
	return max // ваш код здесь
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	data := generateRandomElements(SIZE)
	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start)
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Microseconds())

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start)
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Microseconds())
}
