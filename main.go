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

func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	src := rand.NewSource(time.Now().UnixNano())
	r := rand.New(src)

	slice := make([]int, size)
	for i := range slice {
		slice[i] = r.Intn(1_000_000) + 1
	}
	return slice
}

func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	max := data[0]
	for _, v := range data[1:] {
		if v > max {
			max = v
		}
	}
	return max
}

func maxChunks(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	if len(nums) < CHUNKS {
		return maximum(nums)
	}

	chunkSize := len(nums) / CHUNKS
	maxValues := make([]int, CHUNKS)

	var wg sync.WaitGroup
	wg.Add(CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if i == CHUNKS-1 {
			end = len(nums) // последняя часть до конца
		}

		go func(idx int, part []int) {
			defer wg.Done()
			maxValues[idx] = maximum(part)
		}(i, nums[start:end])
	}

	wg.Wait()
	return maximum(maxValues)
}

func main() {
	// Генерация данных
	data := generateRandomElements(SIZE)

	// Однопоточный поиск
	start := time.Now()
	seqMax := maximum(data)
	elapsedSeq := time.Since(start).Microseconds()

	// Многопоточный поиск
	start = time.Now()
	parMax := maxChunks(data)
	elapsedPar := time.Since(start).Microseconds()

	fmt.Printf("Максимум (один поток): %d, время: %d мкс\n", seqMax, elapsedSeq)
	fmt.Printf("Максимум (8 потоков):  %d, время: %d мкс\n", parMax, elapsedPar)
}
